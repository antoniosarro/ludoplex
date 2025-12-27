package domain

import (
	"context"
	"image"
)

// ScreenCapturer captures screenshots from the display
type ScreenCapturer interface {
	// CaptureRegion captures a specific region of the screen
	CaptureRegion(ctx context.Context, region RelativeRegion) (image.Image, error)

	// CaptureFullscreen captures the entire focused monitor
	CaptureFullscreen(ctx context.Context) (image.Image, error)

	// GetMonitor returns information about the current monitor
	GetMonitor() (*Monitor, error)
}

// TextRecognizer performs OCR on images
type TextRecognizer interface {
	// Recognize extracts text from an image
	Recognize(ctx context.Context, img image.Image) (*OCRResult, error)

	// RecognizeWithBoxes extracts text with bounding box information
	RecognizeWithBoxes(ctx context.Context, img image.Image) ([]DetectedText, error)

	// Close releases OCR resources
	Close() error
}

// OCRResult contains the output of text recognition
type OCRResult struct {
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence"`
}

// ItemParser extracts Warframe items from raw OCR text
type ItemParser interface {
	// Parse extracts item names from OCR text
	Parse(rawText string) []ParsedItem

	// ParseWithBoxes extracts items using positional information
	ParseWithBoxes(texts []DetectedText) []ParsedItem
}

// ParsedItem represents an item extracted by the parser (before market enrichment)
type ParsedItem struct {
	Name        string      `json:"name"`
	RawText     string      `json:"raw_text"`
	Confidence  float64     `json:"confidence"`
	BoundingBox BoundingBox `json:"bounding_box,omitempty"`
}

// PriceProvider fetches market prices for items
type PriceProvider interface {
	// GetPrice returns the price for a specific item
	GetPrice(ctx context.Context, itemName string) (*MarketPrice, error)

	// SearchItems finds items matching a query
	SearchItems(ctx context.Context, query string) ([]MarketItem, error)

	// RefreshCache forces a cache refresh
	RefreshCache(ctx context.Context) error

	// GetCacheStats returns cache statistics
	GetCacheStats() CacheStats
}

// MarketItem represents an item from the market API
type MarketItem struct {
	Name         string  `json:"name"`
	URLName      string  `json:"url_name"`
	AveragePrice float64 `json:"average_price"`
	VolumeToday  int     `json:"volume_today"`
	Volume48h    int     `json:"volume_48h"`
}

// CacheStats contains cache statistics
type CacheStats struct {
	ItemCount  int  `json:"item_count"`
	IsValid    bool `json:"is_valid"`
	AgeSeconds int  `json:"age_seconds"`
}

// Scanner orchestrates the full scanning pipeline
type Scanner interface {
	// Scan performs a complete scan of a screen region
	Scan(ctx context.Context, regionName string) (*ScanResult, error)

	// ScanImage scans a provided image instead of capturing
	ScanImage(ctx context.Context, img image.Image, regionName string) (*ScanResult, error)
}

// RegionProvider provides screen region definitions
type RegionProvider interface {
	// GetRegion returns a region by name for the given screen dimensions
	GetRegion(name string, screenWidth, screenHeight int) (RelativeRegion, bool)

	// ListRegions returns all available region names
	ListRegions() []string

	// GetAspectRatio returns the aspect ratio for given dimensions
	GetAspectRatio(width, height int) AspectRatio
}
