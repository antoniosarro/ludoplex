package scanner

import (
	"context"
	"fmt"
	"image"
	"time"

	"github.com/antoniosarro/ludoplex/internal/domain"
	"github.com/antoniosarro/ludoplex/internal/market"
	"github.com/antoniosarro/ludoplex/internal/ocr"
	"github.com/antoniosarro/ludoplex/internal/parser"
	"github.com/antoniosarro/ludoplex/internal/regions"
)

type Config struct {
	OCRLanguages        []string
	OCRPageMode         int
	ParserMinSimilarity float64
	ParserStrictMode    bool
	MarketCacheTTL      time.Duration
	EnablePreprocessing bool
	EnablePriceEnrich   bool
}

func DefaultConfig() Config {
	return Config{
		OCRLanguages:        []string{"eng"},
		OCRPageMode:         6,
		ParserMinSimilarity: 0.75,
		ParserStrictMode:    false,
		MarketCacheTTL:      15 * time.Minute,
		EnablePreprocessing: true,
		EnablePriceEnrich:   true,
	}
}

type Scanner struct {
	config         Config
	capturer       domain.ScreenCapturer
	ocrEngine      *ocr.Engine
	parser         *parser.Parser
	marketClient   *market.Client
	regionProvider *regions.Provider
}

func New(cfg Config, capturer domain.ScreenCapturer) (*Scanner, error) {
	ocrCfg := ocr.Config{
		Languages:   cfg.OCRLanguages,
		PageSegMode: cfg.OCRPageMode,
	}
	ocrEngine, err := ocr.New(ocrCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create OCR engine: %w", err)
	}
	parserCfg := parser.Config{
		MinSimilarity: cfg.ParserMinSimilarity,
		StrictMode:    cfg.ParserStrictMode,
	}
	itemParser := parser.New(parserCfg)
	marketCfg := market.DefaultConfig()
	marketCfg.CacheTTL = cfg.MarketCacheTTL
	marketClient := market.New(marketCfg)
	regionProvider := regions.NewProvider()
	return &Scanner{
		config:         cfg,
		capturer:       capturer,
		ocrEngine:      ocrEngine,
		parser:         itemParser,
		marketClient:   marketClient,
		regionProvider: regionProvider,
	}, nil
}

func NewWithDependencies(
	cfg Config,
	capturer domain.ScreenCapturer,
	ocrEngine *ocr.Engine,
	itemParser *parser.Parser,
	marketClient *market.Client,
	regionProvider *regions.Provider,
) *Scanner {
	return &Scanner{
		config:         cfg,
		capturer:       capturer,
		ocrEngine:      ocrEngine,
		parser:         itemParser,
		marketClient:   marketClient,
		regionProvider: regionProvider,
	}
}

func (s *Scanner) Scan(ctx context.Context, regionName string) (*domain.ScanResult, error) {
	startTime := time.Now()
	monitor, err := s.capturer.GetMonitor()
	if err != nil {
		return nil, fmt.Errorf("failed to get monitor: %w", err)
	}
	region, ok := s.regionProvider.GetRegion(regionName, monitor.Width, monitor.Height)
	if !ok {
		return nil, fmt.Errorf("%w: %s", domain.ErrRegionNotFound, regionName)
	}
	img, err := s.capturer.CaptureRegion(ctx, region)
	if err != nil {
		return nil, fmt.Errorf("failed to capture region: %w", err)
	}
	result, err := s.processImage(ctx, img, regionName)
	if err != nil {
		return nil, err
	}
	result.ProcessedIn = time.Since(startTime)
	return result, nil
}

func (s *Scanner) ScanImage(ctx context.Context, img image.Image, regionName string) (*domain.ScanResult, error) {
	startTime := time.Now()
	result, err := s.processImage(ctx, img, regionName)
	if err != nil {
		return nil, err
	}
	result.ProcessedIn = time.Since(startTime)
	return result, nil
}

func (s *Scanner) ScanRewardScreen(ctx context.Context) (*domain.ScanResult, error) {
	startTime := time.Now()
	monitor, err := s.capturer.GetMonitor()
	if err != nil {
		return nil, fmt.Errorf("failed to get monitor: %w", err)
	}
	region, ok := s.regionProvider.GetRegion(string(regions.RegionRewardScreen), monitor.Width, monitor.Height)
	if !ok {
		return nil, fmt.Errorf("%w: reward_screen", domain.ErrRegionNotFound)
	}
	img, err := s.capturer.CaptureRegion(ctx, region)
	if err != nil {
		return nil, fmt.Errorf("failed to capture reward screen: %w", err)
	}
	result, err := s.processImage(ctx, img, string(regions.RegionRewardScreen))
	if err != nil {
		return nil, err
	}
	result.ProcessedIn = time.Since(startTime)
	return result, nil
}

func (s *Scanner) ScanFullscreen(ctx context.Context) (*domain.ScanResult, error) {
	startTime := time.Now()
	img, err := s.capturer.CaptureFullscreen(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to capture fullscreen: %w", err)
	}
	result, err := s.processImage(ctx, img, string(regions.RegionFullscreen))
	if err != nil {
		return nil, err
	}
	result.ProcessedIn = time.Since(startTime)
	return result, nil
}

func (s *Scanner) processImage(ctx context.Context, img image.Image, regionName string) (*domain.ScanResult, error) {
	var processedImg image.Image
	if s.config.EnablePreprocessing {
		processedImg = s.preprocessImage(img, regionName)
	} else {
		processedImg = img
	}
	ocrResult, err := s.ocrEngine.Recognize(ctx, processedImg)
	if err != nil {
		return nil, fmt.Errorf("OCR failed: %w", err)
	}
	parsedItems := s.parser.Parse(ocrResult.Text)
	detectedItems := make([]domain.DetectedItem, 0, len(parsedItems))
	for _, parsed := range parsedItems {
		item := domain.DetectedItem{
			Name:        parsed.Name,
			RawText:     parsed.RawText,
			Confidence:  parsed.Confidence,
			BoundingBox: parsed.BoundingBox,
		}
		if s.config.EnablePriceEnrich {
			price, err := s.marketClient.GetPrice(ctx, parsed.Name)
			if err == nil {
				item.Price = price
			}
		}
		detectedItems = append(detectedItems, item)
	}
	return &domain.ScanResult{
		Items:      detectedItems,
		RawText:    ocrResult.Text,
		Region:     regionName,
		CapturedAt: time.Now(),
	}, nil
}

func (s *Scanner) preprocessImage(img image.Image, regionName string) image.Image {
	switch regionName {
	case string(regions.RegionRewardScreen),
		string(regions.RegionRewardItem1),
		string(regions.RegionRewardItem2),
		string(regions.RegionRewardItem3),
		string(regions.RegionRewardItem4):
		return ocr.PreprocessRewardScreen(img)
	case string(regions.RegionFissureDrop):
		return ocr.PreprocessDropNotification(img)
	default:
		return ocr.Preprocess(img, ocr.PreprocessOptions{
			Grayscale: true,
			Scale:     2.0,
		})
	}
}

func (s *Scanner) Close() error {
	if s.ocrEngine != nil {
		return s.ocrEngine.Close()
	}
	return nil
}

func (s *Scanner) GetRegionProvider() *regions.Provider {
	return s.regionProvider
}

func (s *Scanner) GetMarketClient() *market.Client {
	return s.marketClient
}

func (s *Scanner) GetCapturer() domain.ScreenCapturer {
	return s.capturer
}

func (s *Scanner) RefreshMarketCache(ctx context.Context) error {
	return s.marketClient.RefreshCache(ctx)
}

func (s *Scanner) GetMarketCacheStats() domain.CacheStats {
	return s.marketClient.GetCacheStats()
}
