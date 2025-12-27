//go:build integration

package integration

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/antoniosarro/ludoplex/internal/capturer"
	"github.com/antoniosarro/ludoplex/internal/domain"
	"github.com/antoniosarro/ludoplex/internal/ipc"
	"github.com/antoniosarro/ludoplex/internal/market"
	"github.com/antoniosarro/ludoplex/internal/ocr"
	"github.com/antoniosarro/ludoplex/internal/parser"
	"github.com/antoniosarro/ludoplex/internal/regions"
	"github.com/antoniosarro/ludoplex/internal/scanner"
)

// createTestImageWithText creates a test image with simulated item text
func createTestImageWithText() image.Image {
	width, height := 1920, 1080
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Dark background (like Warframe UI)
	darkBg := color.RGBA{R: 20, G: 20, B: 30, A: 255}
	draw.Draw(img, img.Bounds(), &image.Uniform{darkBg}, image.Point{}, draw.Src)

	// Add some lighter regions to simulate UI elements
	lightColor := color.RGBA{R: 200, G: 180, B: 120, A: 255}

	// Simulate reward item areas
	itemWidth := 300
	itemHeight := 400
	startX := 200
	startY := 200
	gap := 350

	for i := 0; i < 4; i++ {
		x := startX + i*gap
		for dy := 0; dy < itemHeight; dy++ {
			for dx := 0; dx < itemWidth; dx++ {
				img.Set(x+dx, startY+dy, lightColor)
			}
		}
	}

	return img
}

// TestFullPipeline tests the complete scan pipeline
func TestFullPipeline(t *testing.T) {
	// Create test image
	img := createTestImageWithText()

	// Create capturer from image
	cap, err := capturer.NewFromImage(img)
	if err != nil {
		t.Fatalf("Failed to create capturer: %v", err)
	}

	// Create scanner
	cfg := scanner.DefaultConfig()
	cfg.EnablePreprocessing = true
	cfg.EnablePriceEnrich = false // Skip market calls in test

	scan, err := scanner.New(cfg, cap)
	if err != nil {
		t.Fatalf("Failed to create scanner: %v", err)
	}
	defer scan.Close()

	// Test scan
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := scan.Scan(ctx, "fullscreen")
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	// Verify result structure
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

	t.Logf("Full pipeline test: %d items detected, processed in %v",
		len(result.Items), result.ProcessedIn)
}

// TestIPCIntegration tests the full IPC server workflow
func TestIPCIntegration(t *testing.T) {
	// Create test image
	img := createTestImageWithText()
	cap, err := capturer.NewFromImage(img)
	if err != nil {
		t.Fatalf("Failed to create capturer: %v", err)
	}

	// Create scanner
	cfg := scanner.DefaultConfig()
	cfg.EnablePreprocessing = false
	cfg.EnablePriceEnrich = false

	scan, err := scanner.New(cfg, cap)
	if err != nil {
		t.Fatalf("Failed to create scanner: %v", err)
	}
	defer scan.Close()

	// Create IPC server
	socketPath := filepath.Join(os.TempDir(), "ludoplex-integration-test.sock")
	serverCfg := ipc.Config{
		SocketPath:     socketPath,
		RequestTimeout: 30 * time.Second,
	}

	server := ipc.New(serverCfg, scan)
	if err := server.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}
	defer server.Stop()

	// Connect client
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Test ping
	t.Run("Ping", func(t *testing.T) {
		resp := sendIPCRequest(t, conn, ipc.Request{
			ID:     "test-ping",
			Action: ipc.ActionPing,
		})

		if !resp.Success {
			t.Errorf("Ping failed: %v", resp.Error)
		}
	})

	// Test scan
	t.Run("Scan", func(t *testing.T) {
		resp := sendIPCRequest(t, conn, ipc.Request{
			ID:     "test-scan",
			Action: ipc.ActionScan,
			Params: map[string]interface{}{
				"region": "fullscreen",
			},
		})

		if !resp.Success {
			t.Errorf("Scan failed: %v", resp.Error)
		}
	})

	// Test get regions
	t.Run("GetRegions", func(t *testing.T) {
		resp := sendIPCRequest(t, conn, ipc.Request{
			ID:     "test-regions",
			Action: ipc.ActionGetRegions,
		})

		if !resp.Success {
			t.Errorf("GetRegions failed: %v", resp.Error)
		}

		data, ok := resp.Data.(map[string]interface{})
		if !ok {
			t.Fatalf("Expected map data")
		}

		regions, ok := data["regions"].([]interface{})
		if !ok || len(regions) == 0 {
			t.Error("Expected non-empty regions list")
		}
	})

	// Test cache stats
	t.Run("CacheStats", func(t *testing.T) {
		resp := sendIPCRequest(t, conn, ipc.Request{
			ID:     "test-cache",
			Action: ipc.ActionGetCacheStats,
		})

		if !resp.Success {
			t.Errorf("GetCacheStats failed: %v", resp.Error)
		}
	})
}

func sendIPCRequest(t *testing.T, conn net.Conn, req ipc.Request) ipc.Response {
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write(append(data, '\n')); err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	reader := bufio.NewReader(conn)
	line, err := reader.ReadBytes('\n')
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	var resp ipc.Response
	if err := json.Unmarshal(line, &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	return resp
}

// TestOCRWithSampleImages tests OCR with real sample images if available
func TestOCRWithSampleImages(t *testing.T) {
	sampleDir := "../../../sample"

	files, err := filepath.Glob(filepath.Join(sampleDir, "*.png"))
	if err != nil || len(files) == 0 {
		t.Skip("No sample images found, skipping OCR test")
	}

	engine, err := ocr.New(ocr.DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create OCR engine: %v", err)
	}
	defer engine.Close()

	itemParser := parser.New(parser.DefaultConfig())

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			// Load image
			f, err := os.Open(file)
			if err != nil {
				t.Fatalf("Failed to open image: %v", err)
			}
			defer f.Close()

			img, err := png.Decode(f)
			if err != nil {
				t.Fatalf("Failed to decode image: %v", err)
			}

			// Preprocess
			processed := ocr.PreprocessRewardScreen(img)

			// OCR
			ctx := context.Background()
			result, err := engine.Recognize(ctx, processed)
			if err != nil {
				t.Fatalf("OCR failed: %v", err)
			}

			t.Logf("OCR text length: %d", len(result.Text))

			// Parse
			items := itemParser.Parse(result.Text)
			t.Logf("Detected items: %d", len(items))

			for _, item := range items {
				t.Logf("  - %s (%.1f%% confidence)", item.Name, item.Confidence)
			}
		})
	}
}

// TestRegionCoordinates verifies region coordinates are valid
func TestRegionCoordinates(t *testing.T) {
	provider := regions.NewProvider()

	resolutions := []struct {
		name   string
		width  int
		height int
		aspect domain.AspectRatio
	}{
		{"1080p", 1920, 1080, domain.AspectRatio16x9},
		{"1440p", 2560, 1440, domain.AspectRatio16x9},
		{"4K", 3840, 2160, domain.AspectRatio16x9},
		{"ultrawide_1080", 2560, 1080, domain.AspectRatio21x9},
		{"ultrawide_1440", 3440, 1440, domain.AspectRatio21x9},
		{"16x10", 1920, 1200, domain.AspectRatio16x10},
		{"4x3", 1024, 768, domain.AspectRatio4x3},
	}

	for _, res := range resolutions {
		t.Run(res.name, func(t *testing.T) {
			detected := provider.GetAspectRatio(res.width, res.height)
			if detected != res.aspect {
				t.Errorf("Expected aspect ratio %s, got %s", res.aspect, detected)
			}

			// Verify all regions are valid
			for _, name := range provider.ListRegions() {
				region, ok := provider.GetRegion(name, res.width, res.height)
				if !ok {
					t.Errorf("Region %s not found", name)
					continue
				}

				// Check bounds
				if region.X < 0 || region.X > 1 {
					t.Errorf("Region %s has invalid X: %f", name, region.X)
				}
				if region.Y < 0 || region.Y > 1 {
					t.Errorf("Region %s has invalid Y: %f", name, region.Y)
				}
				if region.Width <= 0 || region.Width > 1 {
					t.Errorf("Region %s has invalid Width: %f", name, region.Width)
				}
				if region.Height <= 0 || region.Height > 1 {
					t.Errorf("Region %s has invalid Height: %f", name, region.Height)
				}

				// Check region fits on screen
				if region.X+region.Width > 1.01 {
					t.Errorf("Region %s exceeds right edge", name)
				}
				if region.Y+region.Height > 1.01 {
					t.Errorf("Region %s exceeds bottom edge", name)
				}

				// Verify absolute conversion
				abs := region.ToAbsolute(res.width, res.height)
				if abs.X < 0 || abs.X >= res.width {
					t.Errorf("Region %s absolute X out of bounds: %d", name, abs.X)
				}
				if abs.Y < 0 || abs.Y >= res.height {
					t.Errorf("Region %s absolute Y out of bounds: %d", name, abs.Y)
				}
			}
		})
	}
}

// TestMarketClientIntegration tests market client with real API (optional)
func TestMarketClientIntegration(t *testing.T) {
	if os.Getenv("TEST_MARKET_API") == "" {
		t.Skip("Set TEST_MARKET_API=1 to run market API tests")
	}

	client := market.New(market.DefaultConfig())

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Refresh cache
	err := client.RefreshCache(ctx)
	if err != nil {
		t.Fatalf("Failed to refresh cache: %v", err)
	}

	stats := client.GetCacheStats()
	t.Logf("Cache: %d items, valid: %v", stats.ItemCount, stats.IsValid)

	// Test price lookup
	testItems := []string{
		"Ash Prime Blueprint",
		"Forma Blueprint",
		"Nikana Prime Blade",
	}

	for _, itemName := range testItems {
		t.Run(itemName, func(t *testing.T) {
			price, err := client.GetPrice(ctx, itemName)
			if err != nil {
				t.Errorf("Failed to get price: %v", err)
				return
			}

			t.Logf("%s: %.1f plat, %d ducats, volume: %d",
				itemName, price.Platinum, price.Ducats, price.VolumeToday)
		})
	}

	// Test search
	results, err := client.SearchItems(ctx, "prime")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	t.Logf("Search 'prime': %d results", len(results))
}

// BenchmarkFullPipeline benchmarks the complete scan pipeline
func BenchmarkFullPipeline(b *testing.B) {
	img := createTestImageWithText()
	cap, _ := capturer.NewFromImage(img)

	cfg := scanner.DefaultConfig()
	cfg.EnablePreprocessing = true
	cfg.EnablePriceEnrich = false

	scan, _ := scanner.New(cfg, cap)
	defer scan.Close()

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = scan.Scan(ctx, "fullscreen")
	}
}

// BenchmarkOCROnly benchmarks just the OCR step
func BenchmarkOCROnly(b *testing.B) {
	img := createTestImageWithText()

	engine, _ := ocr.New(ocr.DefaultConfig())
	defer engine.Close()

	processed := ocr.PreprocessRewardScreen(img)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = engine.Recognize(ctx, processed)
	}
}

// BenchmarkParserOnly benchmarks just the parser
func BenchmarkParserOnly(b *testing.B) {
	testText := `
Select Your Reward
Ash Prime Blueprint
Ember Prime Systems
Nova Prime Chassis
Forma Blueprint
Timer: 10
`
	itemParser := parser.New(parser.DefaultConfig())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = itemParser.Parse(testText)
	}
}

// Ensure fmt is used
var _ = fmt.Sprintf
