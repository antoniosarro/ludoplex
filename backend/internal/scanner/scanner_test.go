package scanner

import (
	"context"
	"encoding/json"
	"image"
	"image/color"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/antoniosarro/ludoplex/internal/capturer"
	"github.com/antoniosarro/ludoplex/internal/market"
	"github.com/antoniosarro/ludoplex/internal/ocr"
	"github.com/antoniosarro/ludoplex/internal/parser"
	"github.com/antoniosarro/ludoplex/internal/regions"
)

// createTestImage creates a simple test image
func createTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.White)
		}
	}
	return img
}

// createTestImageWithText creates an image that might produce some OCR output
func createTestImageWithText(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// White background
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.White)
		}
	}
	// Black rectangle (simulates text area)
	for y := height / 4; y < height*3/4; y++ {
		for x := width / 4; x < width*3/4; x++ {
			img.Set(x, y, color.Black)
		}
	}
	return img
}

// Mock market server
func setupMockMarketServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/prices":
			prices := []market.PriceEntry{
				{Name: "Ash Prime Blueprint", YesterdayVol: "15", TodayVol: "20", CustomAvg: "45.5"},
				{Name: "Ash Prime Systems", YesterdayVol: "10", TodayVol: "12", CustomAvg: "25.0"},
				{Name: "Ember Prime Blueprint", YesterdayVol: "8", TodayVol: "10", CustomAvg: "30.0"},
				{Name: "Forma Blueprint", YesterdayVol: "100", TodayVol: "120", CustomAvg: "11.67"},
			}
			json.NewEncoder(w).Encode(prices)
		case "/filtered_items":
			items := market.FilteredItems{
				Eqmt: map[string]market.EquipmentItem{
					"Ash Prime": {
						ItemType: "Warframes",
						Parts: map[string]market.PartItem{
							"Ash Prime Blueprint": {Ducats: 45},
							"Ash Prime Systems":   {Ducats: 45},
						},
					},
				},
				IgnoredItems: map[string]interface{}{},
				Relics:       market.Relics{},
			}
			json.NewEncoder(w).Encode(items)
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestScanner_New(t *testing.T) {
	img := createTestImage(1920, 1080)
	cap, err := capturer.NewFromImage(img)
	if err != nil {
		t.Fatalf("Failed to create capturer: %v", err)
	}

	scanner, err := New(DefaultConfig(), cap)
	if err != nil {
		t.Fatalf("Failed to create scanner: %v", err)
	}
	defer scanner.Close()

	if scanner.ocrEngine == nil {
		t.Error("Expected OCR engine to be initialized")
	}

	if scanner.parser == nil {
		t.Error("Expected parser to be initialized")
	}

	if scanner.marketClient == nil {
		t.Error("Expected market client to be initialized")
	}

	if scanner.regionProvider == nil {
		t.Error("Expected region provider to be initialized")
	}
}

func TestScanner_ScanImage(t *testing.T) {
	// Create mock market server
	server := setupMockMarketServer(t)
	defer server.Close()

	// Create scanner with mocked dependencies
	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	ocrEngine, err := ocr.New(ocr.DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create OCR engine: %v", err)
	}
	defer ocrEngine.Close()

	itemParser := parser.New(parser.DefaultConfig())

	marketCfg := market.DefaultConfig()
	marketCfg.PricesURL = server.URL + "/prices"
	marketCfg.FilteredItemsURL = server.URL + "/filtered_items"
	marketClient := market.New(marketCfg)

	regionProvider := regions.NewProvider()

	cfg := DefaultConfig()
	cfg.EnablePreprocessing = false // Disable for faster test

	scanner := NewWithDependencies(cfg, cap, ocrEngine, itemParser, marketClient, regionProvider)
	defer scanner.Close()

	// Scan an image
	ctx := context.Background()
	testImg := createTestImageWithText(800, 600)

	result, err := scanner.ScanImage(ctx, testImg, "fullscreen")
	if err != nil {
		t.Fatalf("ScanImage failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected non-nil result")
	}

	if result.Region != "fullscreen" {
		t.Errorf("Expected region 'fullscreen', got %s", result.Region)
	}

	if result.CapturedAt.IsZero() {
		t.Error("Expected CapturedAt to be set")
	}

	if result.ProcessedIn == 0 {
		t.Error("Expected ProcessedIn to be non-zero")
	}

	t.Logf("Scan result: %d items, raw text length: %d, processed in: %v",
		len(result.Items), len(result.RawText), result.ProcessedIn)
}

func TestScanner_Scan(t *testing.T) {
	server := setupMockMarketServer(t)
	defer server.Close()

	// Create a test image capturer
	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	ocrEngine, err := ocr.New(ocr.DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create OCR engine: %v", err)
	}
	defer ocrEngine.Close()

	itemParser := parser.New(parser.DefaultConfig())

	marketCfg := market.DefaultConfig()
	marketCfg.PricesURL = server.URL + "/prices"
	marketCfg.FilteredItemsURL = server.URL + "/filtered_items"
	marketClient := market.New(marketCfg)

	regionProvider := regions.NewProvider()

	cfg := DefaultConfig()
	cfg.EnablePreprocessing = false

	scanner := NewWithDependencies(cfg, cap, ocrEngine, itemParser, marketClient, regionProvider)
	defer scanner.Close()

	ctx := context.Background()

	// Test scanning different regions
	regionNames := []string{
		"reward_screen",
		"reward_item_1",
		"fullscreen",
		"center",
	}

	for _, regionName := range regionNames {
		t.Run(regionName, func(t *testing.T) {
			result, err := scanner.Scan(ctx, regionName)
			if err != nil {
				t.Fatalf("Scan(%s) failed: %v", regionName, err)
			}

			if result.Region != regionName {
				t.Errorf("Expected region %s, got %s", regionName, result.Region)
			}
		})
	}
}

func TestScanner_Scan_InvalidRegion(t *testing.T) {
	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	scanner, err := New(DefaultConfig(), cap)
	if err != nil {
		t.Fatalf("Failed to create scanner: %v", err)
	}
	defer scanner.Close()

	ctx := context.Background()
	_, err = scanner.Scan(ctx, "nonexistent_region")

	if err == nil {
		t.Error("Expected error for invalid region")
	}
}

func TestScanner_ScanRewardScreen(t *testing.T) {
	server := setupMockMarketServer(t)
	defer server.Close()

	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	ocrEngine, err := ocr.New(ocr.DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create OCR engine: %v", err)
	}
	defer ocrEngine.Close()

	itemParser := parser.New(parser.DefaultConfig())

	marketCfg := market.DefaultConfig()
	marketCfg.PricesURL = server.URL + "/prices"
	marketCfg.FilteredItemsURL = server.URL + "/filtered_items"
	marketClient := market.New(marketCfg)

	regionProvider := regions.NewProvider()

	cfg := DefaultConfig()
	cfg.EnablePreprocessing = false

	scanner := NewWithDependencies(cfg, cap, ocrEngine, itemParser, marketClient, regionProvider)
	defer scanner.Close()

	ctx := context.Background()
	result, err := scanner.ScanRewardScreen(ctx)
	if err != nil {
		t.Fatalf("ScanRewardScreen failed: %v", err)
	}

	if result.Region != "reward_screen" {
		t.Errorf("Expected region 'reward_screen', got %s", result.Region)
	}
}

func TestScanner_ScanFullscreen(t *testing.T) {
	server := setupMockMarketServer(t)
	defer server.Close()

	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	ocrEngine, err := ocr.New(ocr.DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create OCR engine: %v", err)
	}
	defer ocrEngine.Close()

	itemParser := parser.New(parser.DefaultConfig())

	marketCfg := market.DefaultConfig()
	marketCfg.PricesURL = server.URL + "/prices"
	marketCfg.FilteredItemsURL = server.URL + "/filtered_items"
	marketClient := market.New(marketCfg)

	regionProvider := regions.NewProvider()

	cfg := DefaultConfig()
	cfg.EnablePreprocessing = false

	scanner := NewWithDependencies(cfg, cap, ocrEngine, itemParser, marketClient, regionProvider)
	defer scanner.Close()

	ctx := context.Background()
	result, err := scanner.ScanFullscreen(ctx)
	if err != nil {
		t.Fatalf("ScanFullscreen failed: %v", err)
	}

	if result.Region != "fullscreen" {
		t.Errorf("Expected region 'fullscreen', got %s", result.Region)
	}
}

func TestScanner_ContextCancellation(t *testing.T) {
	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	scanner, err := New(DefaultConfig(), cap)
	if err != nil {
		t.Fatalf("Failed to create scanner: %v", err)
	}
	defer scanner.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err = scanner.Scan(ctx, "fullscreen")
	if err == nil {
		t.Error("Expected error for cancelled context")
	}
}

func TestScanner_Close(t *testing.T) {
	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	scanner, err := New(DefaultConfig(), cap)
	if err != nil {
		t.Fatalf("Failed to create scanner: %v", err)
	}

	err = scanner.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}

	// Close again should be safe
	err = scanner.Close()
	if err != nil {
		t.Errorf("Second Close failed: %v", err)
	}
}

func TestScanner_GetRegionProvider(t *testing.T) {
	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	scanner, err := New(DefaultConfig(), cap)
	if err != nil {
		t.Fatalf("Failed to create scanner: %v", err)
	}
	defer scanner.Close()

	provider := scanner.GetRegionProvider()
	if provider == nil {
		t.Error("Expected non-nil region provider")
	}

	regions := provider.ListRegions()
	if len(regions) == 0 {
		t.Error("Expected non-empty region list")
	}
}

func TestScanner_GetMarketClient(t *testing.T) {
	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	scanner, err := New(DefaultConfig(), cap)
	if err != nil {
		t.Fatalf("Failed to create scanner: %v", err)
	}
	defer scanner.Close()

	client := scanner.GetMarketClient()
	if client == nil {
		t.Error("Expected non-nil market client")
	}
}

func TestScanner_RefreshMarketCache(t *testing.T) {
	server := setupMockMarketServer(t)
	defer server.Close()

	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	ocrEngine, _ := ocr.New(ocr.DefaultConfig())
	defer ocrEngine.Close()

	itemParser := parser.New(parser.DefaultConfig())

	marketCfg := market.DefaultConfig()
	marketCfg.PricesURL = server.URL + "/prices"
	marketCfg.FilteredItemsURL = server.URL + "/filtered_items"
	marketClient := market.New(marketCfg)

	regionProvider := regions.NewProvider()

	scanner := NewWithDependencies(DefaultConfig(), cap, ocrEngine, itemParser, marketClient, regionProvider)
	defer scanner.Close()

	ctx := context.Background()
	err := scanner.RefreshMarketCache(ctx)
	if err != nil {
		t.Fatalf("RefreshMarketCache failed: %v", err)
	}

	stats := scanner.GetMarketCacheStats()
	if stats.ItemCount == 0 {
		t.Error("Expected items in cache after refresh")
	}

	if !stats.IsValid {
		t.Error("Expected cache to be valid after refresh")
	}

	t.Logf("Cache stats: %d items, valid: %v, age: %ds",
		stats.ItemCount, stats.IsValid, stats.AgeSeconds)
}

func TestScanner_PreprocessingModes(t *testing.T) {
	server := setupMockMarketServer(t)
	defer server.Close()

	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	ocrEngine, _ := ocr.New(ocr.DefaultConfig())
	defer ocrEngine.Close()

	itemParser := parser.New(parser.DefaultConfig())

	marketCfg := market.DefaultConfig()
	marketCfg.PricesURL = server.URL + "/prices"
	marketCfg.FilteredItemsURL = server.URL + "/filtered_items"
	marketClient := market.New(marketCfg)

	regionProvider := regions.NewProvider()

	// Test with preprocessing enabled
	cfgWithPreprocess := DefaultConfig()
	cfgWithPreprocess.EnablePreprocessing = true

	scannerWithPreprocess := NewWithDependencies(cfgWithPreprocess, cap, ocrEngine, itemParser, marketClient, regionProvider)
	defer scannerWithPreprocess.Close()

	// Test with preprocessing disabled
	cfgNoPreprocess := DefaultConfig()
	cfgNoPreprocess.EnablePreprocessing = false

	scannerNoPreprocess := NewWithDependencies(cfgNoPreprocess, cap, ocrEngine, itemParser, marketClient, regionProvider)
	defer scannerNoPreprocess.Close()

	ctx := context.Background()
	testImg := createTestImageWithText(800, 600)

	// Both should work without error
	_, err := scannerWithPreprocess.ScanImage(ctx, testImg, "reward_screen")
	if err != nil {
		t.Errorf("Scan with preprocessing failed: %v", err)
	}

	_, err = scannerNoPreprocess.ScanImage(ctx, testImg, "reward_screen")
	if err != nil {
		t.Errorf("Scan without preprocessing failed: %v", err)
	}
}

func TestScanner_PriceEnrichment(t *testing.T) {
	server := setupMockMarketServer(t)
	defer server.Close()

	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	ocrEngine, _ := ocr.New(ocr.DefaultConfig())
	defer ocrEngine.Close()

	// Use a parser that will return known items
	parserCfg := parser.DefaultConfig()
	itemParser := parser.New(parserCfg)

	marketCfg := market.DefaultConfig()
	marketCfg.PricesURL = server.URL + "/prices"
	marketCfg.FilteredItemsURL = server.URL + "/filtered_items"
	marketClient := market.New(marketCfg)

	regionProvider := regions.NewProvider()

	// Pre-load market cache
	ctx := context.Background()
	marketClient.RefreshCache(ctx)

	cfg := DefaultConfig()
	cfg.EnablePreprocessing = false
	cfg.EnablePriceEnrich = true

	scanner := NewWithDependencies(cfg, cap, ocrEngine, itemParser, marketClient, regionProvider)
	defer scanner.Close()

	// The actual OCR won't find items in our test image,
	// but we can verify the scanner is set up correctly
	result, err := scanner.ScanImage(ctx, createTestImageWithText(800, 600), "fullscreen")
	if err != nil {
		t.Fatalf("ScanImage failed: %v", err)
	}

	// Even with no items detected, result should be valid
	if result == nil {
		t.Fatal("Expected non-nil result")
	}

	t.Logf("Detected %d items", len(result.Items))
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if len(cfg.OCRLanguages) == 0 {
		t.Error("Expected default OCR languages")
	}

	if cfg.OCRPageMode == 0 {
		t.Error("Expected non-zero OCR page mode")
	}

	if cfg.ParserMinSimilarity <= 0 || cfg.ParserMinSimilarity > 1 {
		t.Errorf("Invalid parser min similarity: %f", cfg.ParserMinSimilarity)
	}

	if cfg.MarketCacheTTL == 0 {
		t.Error("Expected non-zero market cache TTL")
	}

	if !cfg.EnablePreprocessing {
		t.Error("Expected preprocessing to be enabled by default")
	}

	if !cfg.EnablePriceEnrich {
		t.Error("Expected price enrichment to be enabled by default")
	}
}

func BenchmarkScanner_ScanImage(b *testing.B) {
	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	scanner, _ := New(DefaultConfig(), cap)
	defer scanner.Close()

	ctx := context.Background()
	testImg := createTestImageWithText(800, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = scanner.ScanImage(ctx, testImg, "fullscreen")
	}
}

func BenchmarkScanner_ScanImage_NoPreprocess(b *testing.B) {
	img := createTestImage(1920, 1080)
	cap, _ := capturer.NewFromImage(img)

	cfg := DefaultConfig()
	cfg.EnablePreprocessing = false
	cfg.EnablePriceEnrich = false

	ocrEngine, _ := ocr.New(ocr.DefaultConfig())
	defer ocrEngine.Close()
	itemParser := parser.New(parser.DefaultConfig())
	marketClient := market.New(market.DefaultConfig())
	regionProvider := regions.NewProvider()

	scanner := NewWithDependencies(cfg, cap, ocrEngine, itemParser, marketClient, regionProvider)
	defer scanner.Close()

	ctx := context.Background()
	testImg := createTestImageWithText(800, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = scanner.ScanImage(ctx, testImg, "fullscreen")
	}
}
