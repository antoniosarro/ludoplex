package capturer

import (
	"context"
	"image"
	"image/color"
	"testing"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

// createTestImage creates a simple test image with a known pattern
func createTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill with a gradient pattern
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r := uint8((x * 255) / width)
			g := uint8((y * 255) / height)
			b := uint8(128)
			img.Set(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}

	return img
}

func TestNewFromImage(t *testing.T) {
	img := createTestImage(1920, 1080)

	cap, err := NewFromImage(img)
	if err != nil {
		t.Fatalf("NewFromImage failed: %v", err)
	}

	monitor, err := cap.GetMonitor()
	if err != nil {
		t.Fatalf("GetMonitor failed: %v", err)
	}

	if monitor.Width != 1920 || monitor.Height != 1080 {
		t.Errorf("Expected 1920x1080, got %dx%d", monitor.Width, monitor.Height)
	}

	if monitor.Name != "memory" {
		t.Errorf("Expected name 'memory', got '%s'", monitor.Name)
	}
}

func TestNewFromImage_Nil(t *testing.T) {
	_, err := NewFromImage(nil)
	if err != domain.ErrInvalidImage {
		t.Errorf("Expected ErrInvalidImage, got %v", err)
	}
}

func TestCapturer_CaptureRegion(t *testing.T) {
	img := createTestImage(1920, 1080)

	cap, err := NewFromImage(img)
	if err != nil {
		t.Fatalf("NewFromImage failed: %v", err)
	}

	ctx := context.Background()

	tests := []struct {
		name           string
		region         domain.RelativeRegion
		expectedWidth  int
		expectedHeight int
	}{
		{
			name:           "center quarter",
			region:         domain.RelativeRegion{X: 0.25, Y: 0.25, Width: 0.5, Height: 0.5},
			expectedWidth:  960,
			expectedHeight: 540,
		},
		{
			name:           "top left corner",
			region:         domain.RelativeRegion{X: 0, Y: 0, Width: 0.25, Height: 0.25},
			expectedWidth:  480,
			expectedHeight: 270,
		},
		{
			name:           "full screen",
			region:         domain.RelativeRegion{X: 0, Y: 0, Width: 1.0, Height: 1.0},
			expectedWidth:  1920,
			expectedHeight: 1080,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := cap.CaptureRegion(ctx, tt.region)
			if err != nil {
				t.Fatalf("CaptureRegion failed: %v", err)
			}

			bounds := result.Bounds()
			if bounds.Dx() != tt.expectedWidth || bounds.Dy() != tt.expectedHeight {
				t.Errorf("Expected %dx%d, got %dx%d",
					tt.expectedWidth, tt.expectedHeight,
					bounds.Dx(), bounds.Dy())
			}
		})
	}
}

func TestCapturer_CaptureFullscreen(t *testing.T) {
	img := createTestImage(2560, 1440)

	cap, err := NewFromImage(img)
	if err != nil {
		t.Fatalf("NewFromImage failed: %v", err)
	}

	ctx := context.Background()

	result, err := cap.CaptureFullscreen(ctx)
	if err != nil {
		t.Fatalf("CaptureFullscreen failed: %v", err)
	}

	bounds := result.Bounds()
	if bounds.Dx() != 2560 || bounds.Dy() != 1440 {
		t.Errorf("Expected 2560x1440, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestCapturer_ContextCancellation(t *testing.T) {
	img := createTestImage(1920, 1080)

	cap, err := NewFromImage(img)
	if err != nil {
		t.Fatalf("NewFromImage failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	region := domain.RelativeRegion{X: 0, Y: 0, Width: 0.5, Height: 0.5}
	_, err = cap.CaptureRegion(ctx, region)

	if err == nil {
		t.Error("Expected error due to cancelled context")
	}
}

func TestCapturer_CaptureRegion_Clamping(t *testing.T) {
	img := createTestImage(1920, 1080)

	cap, err := NewFromImage(img)
	if err != nil {
		t.Fatalf("NewFromImage failed: %v", err)
	}

	ctx := context.Background()

	// Region that extends beyond screen bounds
	region := domain.RelativeRegion{X: 0.9, Y: 0.9, Width: 0.5, Height: 0.5}

	result, err := cap.CaptureRegion(ctx, region)
	if err != nil {
		t.Fatalf("CaptureRegion failed: %v", err)
	}

	bounds := result.Bounds()

	// Should be clamped to remaining screen space
	expectedWidth := 1920 - int(0.9*1920)  // ~192
	expectedHeight := 1080 - int(0.9*1080) // ~108

	if bounds.Dx() != expectedWidth || bounds.Dy() != expectedHeight {
		t.Errorf("Expected clamped size ~%dx%d, got %dx%d",
			expectedWidth, expectedHeight,
			bounds.Dx(), bounds.Dy())
	}
}

func TestClampRegion(t *testing.T) {
	tests := []struct {
		name     string
		region   domain.AbsoluteRegion
		maxW     int
		maxH     int
		expected domain.AbsoluteRegion
	}{
		{
			name:     "no clamping needed",
			region:   domain.AbsoluteRegion{X: 100, Y: 100, Width: 200, Height: 200},
			maxW:     1920,
			maxH:     1080,
			expected: domain.AbsoluteRegion{X: 100, Y: 100, Width: 200, Height: 200},
		},
		{
			name:     "negative X",
			region:   domain.AbsoluteRegion{X: -50, Y: 100, Width: 200, Height: 200},
			maxW:     1920,
			maxH:     1080,
			expected: domain.AbsoluteRegion{X: 0, Y: 100, Width: 200, Height: 200},
		},
		{
			name:     "exceeds width",
			region:   domain.AbsoluteRegion{X: 1800, Y: 100, Width: 200, Height: 200},
			maxW:     1920,
			maxH:     1080,
			expected: domain.AbsoluteRegion{X: 1800, Y: 100, Width: 120, Height: 200},
		},
		{
			name:     "exceeds height",
			region:   domain.AbsoluteRegion{X: 100, Y: 1000, Width: 200, Height: 200},
			maxW:     1920,
			maxH:     1080,
			expected: domain.AbsoluteRegion{X: 100, Y: 1000, Width: 200, Height: 80},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := clampRegion(tt.region, tt.maxW, tt.maxH)
			if result != tt.expected {
				t.Errorf("Expected %+v, got %+v", tt.expected, result)
			}
		})
	}
}

func TestAvailableBackends(t *testing.T) {
	backends := AvailableBackends()
	t.Logf("Available backends: %v", backends)

	// We should at least be able to call this without panic
	// Actual availability depends on system
}

func TestCropImage(t *testing.T) {
	img := createTestImage(100, 100)
	region := domain.AbsoluteRegion{X: 25, Y: 25, Width: 50, Height: 50}

	cropped, err := cropImage(img, region)
	if err != nil {
		t.Fatalf("cropImage failed: %v", err)
	}

	bounds := cropped.Bounds()
	if bounds.Dx() != 50 || bounds.Dy() != 50 {
		t.Errorf("Expected 50x50, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestCropImage_InvalidRegion(t *testing.T) {
	img := createTestImage(100, 100)
	// Region completely outside image
	region := domain.AbsoluteRegion{X: 200, Y: 200, Width: 50, Height: 50}

	_, err := cropImage(img, region)
	if err == nil {
		t.Error("Expected error for invalid region")
	}
}

// Benchmark tests
func BenchmarkCaptureRegion(b *testing.B) {
	img := createTestImage(1920, 1080)
	cap, _ := NewFromImage(img)
	ctx := context.Background()
	region := domain.RelativeRegion{X: 0.25, Y: 0.25, Width: 0.5, Height: 0.5}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = cap.CaptureRegion(ctx, region)
	}
}

func BenchmarkCropImage(b *testing.B) {
	img := createTestImage(1920, 1080)
	region := domain.AbsoluteRegion{X: 480, Y: 270, Width: 960, Height: 540}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = cropImage(img, region)
	}
}
