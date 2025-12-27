package ocr

import (
	"context"
	"fmt"
	"image"
	"strings"
	"sync"

	"github.com/antoniosarro/ludoplex/internal/domain"
	"github.com/otiai10/gosseract/v2"
)

// Config holds OCR engine configuration
type Config struct {
	Languages      []string
	PageSegMode    int
	Whitelist      string
	TessdataPrefix string
}

// DefaultConfig returns sensible defaults
func DefaultConfig() Config {
	return Config{
		Languages:   []string{"eng"},
		PageSegMode: 6,
		Whitelist:   "",
	}
}

// Engine wraps gosseract for OCR operations
type Engine struct {
	client *gosseract.Client
	config Config
	mu     sync.Mutex
	closed bool
}

// New creates a new OCR engine with the given configuration
func New(cfg Config) (*Engine, error) {
	client := gosseract.NewClient()

	langs := strings.Join(cfg.Languages, "+")
	if langs == "" {
		langs = "eng"
	}

	if err := client.SetLanguage(langs); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to set language '%s': %w", langs, err)
	}

	if cfg.PageSegMode > 0 {
		if err := client.SetPageSegMode(gosseract.PageSegMode(cfg.PageSegMode)); err != nil {
			client.Close()
			return nil, fmt.Errorf("failed to set page seg mode: %w", err)
		}
	}

	if cfg.Whitelist != "" {
		if err := client.SetWhitelist(cfg.Whitelist); err != nil {
			client.Close()
			return nil, fmt.Errorf("failed to set whitelist: %w", err)
		}
	}

	if cfg.TessdataPrefix != "" {
		if err := client.SetTessdataPrefix(cfg.TessdataPrefix); err != nil {
			client.Close()
			return nil, fmt.Errorf("failed to set tessdata prefix: %w", err)
		}
	}

	return &Engine{
		client: client,
		config: cfg,
		closed: false,
	}, nil
}

// Recognize performs OCR on an image and returns the text
func (e *Engine) Recognize(ctx context.Context, img image.Image) (*domain.OCRResult, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if img == nil {
		return nil, domain.ErrInvalidImage
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return nil, fmt.Errorf("%w: engine is closed", domain.ErrOCRFailed)
	}

	imgBytes, err := imageToBytes(img)
	if err != nil {
		return nil, fmt.Errorf("failed to encode image: %w", err)
	}

	if err := e.client.SetImageFromBytes(imgBytes); err != nil {
		return nil, fmt.Errorf("%w: failed to set image: %v", domain.ErrOCRFailed, err)
	}

	text, err := e.client.Text()
	if err != nil {
		return nil, fmt.Errorf("%w: recognition failed: %v", domain.ErrOCRFailed, err)
	}

	return &domain.OCRResult{
		Text:       strings.TrimSpace(text),
		Confidence: 0,
	}, nil
}

// RecognizeWithBoxes performs OCR and returns text with bounding boxes
func (e *Engine) RecognizeWithBoxes(ctx context.Context, img image.Image) ([]domain.DetectedText, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if img == nil {
		return nil, domain.ErrInvalidImage
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return nil, fmt.Errorf("%w: engine is closed", domain.ErrOCRFailed)
	}

	imgBytes, err := imageToBytes(img)
	if err != nil {
		return nil, fmt.Errorf("failed to encode image: %w", err)
	}

	if err := e.client.SetImageFromBytes(imgBytes); err != nil {
		return nil, fmt.Errorf("%w: failed to set image: %v", domain.ErrOCRFailed, err)
	}

	boxes, err := e.client.GetBoundingBoxes(gosseract.RIL_WORD)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to get bounding boxes: %v", domain.ErrOCRFailed, err)
	}

	results := make([]domain.DetectedText, 0, len(boxes))
	for _, box := range boxes {
		word := strings.TrimSpace(box.Word)
		if word == "" {
			continue
		}

		results = append(results, domain.DetectedText{
			Text:       word,
			Confidence: float64(box.Confidence),
			BoundingBox: domain.BoundingBox{
				X:      box.Box.Min.X,
				Y:      box.Box.Min.Y,
				Width:  box.Box.Max.X - box.Box.Min.X,
				Height: box.Box.Max.Y - box.Box.Min.Y,
			},
		})
	}

	return results, nil
}

// RecognizeLines performs OCR and returns text grouped by lines
func (e *Engine) RecognizeLines(ctx context.Context, img image.Image) ([]domain.DetectedText, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if img == nil {
		return nil, domain.ErrInvalidImage
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return nil, fmt.Errorf("%w: engine is closed", domain.ErrOCRFailed)
	}

	imgBytes, err := imageToBytes(img)
	if err != nil {
		return nil, fmt.Errorf("failed to encode image: %w", err)
	}

	if err := e.client.SetImageFromBytes(imgBytes); err != nil {
		return nil, fmt.Errorf("%w: failed to set image: %v", domain.ErrOCRFailed, err)
	}

	boxes, err := e.client.GetBoundingBoxes(gosseract.RIL_TEXTLINE)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to get line boxes: %v", domain.ErrOCRFailed, err)
	}

	results := make([]domain.DetectedText, 0, len(boxes))
	for _, box := range boxes {
		line := strings.TrimSpace(box.Word)
		if line == "" {
			continue
		}

		results = append(results, domain.DetectedText{
			Text:       line,
			Confidence: float64(box.Confidence),
			BoundingBox: domain.BoundingBox{
				X:      box.Box.Min.X,
				Y:      box.Box.Min.Y,
				Width:  box.Box.Max.X - box.Box.Min.X,
				Height: box.Box.Max.Y - box.Box.Min.Y,
			},
		})
	}

	return results, nil
}

// Close releases resources held by the engine
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return nil // Already closed, no-op
	}

	e.closed = true

	if e.client != nil {
		return e.client.Close()
	}
	return nil
}

// GetConfig returns the engine configuration
func (e *Engine) GetConfig() Config {
	return e.config
}
