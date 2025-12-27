package capturer

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

// fileBackend implements ScreenshotBackend by loading from a file
// This is useful for testing with known images
type fileBackend struct {
	img image.Image
}

func newFileBackend(img image.Image) *fileBackend {
	return &fileBackend{img: img}
}

func (f *fileBackend) Name() string {
	return "file"
}

func (f *fileBackend) Capture(ctx context.Context, region domain.AbsoluteRegion) (image.Image, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	return cropImage(f.img, region)
}

func (f *fileBackend) CaptureOutput(ctx context.Context, outputName string) (image.Image, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	return f.img, nil
}

// NewFromFile creates a capturer that reads from a static image file
// Useful for testing and development
func NewFromFile(path string) (domain.ScreenCapturer, error) {
	img, err := loadPNG(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load image: %w", err)
	}

	bounds := img.Bounds()
	monitor := &domain.Monitor{
		Name:    "file",
		Width:   bounds.Dx(),
		Height:  bounds.Dy(),
		Scale:   1.0,
		Focused: true,
	}

	return &capturer{
		backend: newFileBackend(img),
		monitor: monitor,
	}, nil
}

// NewFromImage creates a capturer from an in-memory image
func NewFromImage(img image.Image) (domain.ScreenCapturer, error) {
	if img == nil {
		return nil, domain.ErrInvalidImage
	}

	bounds := img.Bounds()
	monitor := &domain.Monitor{
		Name:    "memory",
		Width:   bounds.Dx(),
		Height:  bounds.Dy(),
		Scale:   1.0,
		Focused: true,
	}

	return &capturer{
		backend: newFileBackend(img),
		monitor: monitor,
	}, nil
}

// loadPNG loads a PNG image from disk
func loadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}

	return img, nil
}

// cropImage extracts a region from an image
func cropImage(img image.Image, region domain.AbsoluteRegion) (image.Image, error) {
	bounds := img.Bounds()

	// Clamp region to image bounds
	if region.X < 0 {
		region.X = 0
	}
	if region.Y < 0 {
		region.Y = 0
	}
	if region.X+region.Width > bounds.Dx() {
		region.Width = bounds.Dx() - region.X
	}
	if region.Y+region.Height > bounds.Dy() {
		region.Height = bounds.Dy() - region.Y
	}

	// Check if region is valid
	if region.Width <= 0 || region.Height <= 0 {
		return nil, fmt.Errorf("invalid region after clamping: %+v", region)
	}

	// Try to use SubImage if available (more efficient)
	type subImager interface {
		SubImage(r image.Rectangle) image.Image
	}

	rect := image.Rect(region.X, region.Y, region.X+region.Width, region.Y+region.Height)

	if si, ok := img.(subImager); ok {
		return si.SubImage(rect), nil
	}

	// Fallback: manual crop
	cropped := image.NewRGBA(image.Rect(0, 0, region.Width, region.Height))
	for y := 0; y < region.Height; y++ {
		for x := 0; x < region.Width; x++ {
			cropped.Set(x, y, img.At(region.X+x, region.Y+y))
		}
	}

	return cropped, nil
}
