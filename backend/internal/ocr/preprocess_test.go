package ocr

import (
	"image"
	"image/color"
	"testing"
)

func createColorTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Create a gradient with various colors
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

func TestToGrayscale(t *testing.T) {
	img := createColorTestImage(100, 100)

	gray := toGrayscale(img)

	bounds := gray.Bounds()
	if bounds.Dx() != 100 || bounds.Dy() != 100 {
		t.Errorf("Expected 100x100, got %dx%d", bounds.Dx(), bounds.Dy())
	}

	// Verify it's actually grayscale
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			c := gray.At(x, y)
			r, g, b, _ := c.RGBA()
			if r != g || g != b {
				t.Errorf("Pixel at (%d,%d) is not grayscale: R=%d G=%d B=%d", x, y, r>>8, g>>8, b>>8)
			}
		}
	}
}

func TestInvertImage(t *testing.T) {
	// Create a black and white image
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			if x < 5 {
				img.Set(x, y, color.Black)
			} else {
				img.Set(x, y, color.White)
			}
		}
	}

	inverted := invertImage(img)

	// Check that black became white
	r, g, b, _ := inverted.At(0, 0).RGBA()
	if r>>8 != 255 || g>>8 != 255 || b>>8 != 255 {
		t.Errorf("Expected white at (0,0), got R=%d G=%d B=%d", r>>8, g>>8, b>>8)
	}

	// Check that white became black
	r, g, b, _ = inverted.At(9, 0).RGBA()
	if r>>8 != 0 || g>>8 != 0 || b>>8 != 0 {
		t.Errorf("Expected black at (9,0), got R=%d G=%d B=%d", r>>8, g>>8, b>>8)
	}
}

func TestThresholdImage(t *testing.T) {
	// Create gradient image
	img := image.NewGray(image.Rect(0, 0, 256, 1))
	for x := 0; x < 256; x++ {
		img.SetGray(x, 0, color.Gray{Y: uint8(x)})
	}
	threshold := thresholdImage(img, 128)

	// Values <= 128 should be black, > 128 should be white
	for x := 0; x < 256; x++ {
		expected := uint8(0)
		if x > 128 {
			expected = 255
		}

		actual := threshold.GrayAt(x, 0).Y
		if actual != expected {
			t.Errorf("At x=%d: expected %d, got %d", x, expected, actual)
		}
	}
}

func TestScaleImage(t *testing.T) {
	img := createColorTestImage(100, 100)
	tests := []struct {
		name           string
		scale          float64
		expectedWidth  int
		expectedHeight int
	}{
		{"double", 2.0, 200, 200},
		{"half", 0.5, 50, 50},
		{"no change", 1.0, 100, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scaled := scaleImage(img, tt.scale)
			bounds := scaled.Bounds()

			if bounds.Dx() != tt.expectedWidth || bounds.Dy() != tt.expectedHeight {
				t.Errorf("Expected %dx%d, got %dx%d",
					tt.expectedWidth, tt.expectedHeight,
					bounds.Dx(), bounds.Dy())
			}
		})
	}
}

// func TestContrastStretch(t testing.T) {
// 	// Create low contrast image (values 100-150)
// 	img := image.NewGray(image.Rect(0, 0, 100, 100))
// 	for y := 0; y < 100; y++ {
// 		for x := 0; x < 100; x++ {
// 			v := uint8(100 + (x50)/100)
// 			img.SetGray(x, y, color.Gray{Y: v})
// 		}
// 		stretched := ContrastStretch(img)

// 		// Find new min/max
// 		var minVal, maxVal uint8 = 255, 0
// 		bounds := stretched.Bounds()
// 		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
// 			for x := bounds.Min.X; x < bounds.Max.X; x++ {
// 				v := stretched.GrayAt(x, y).Y
// 				if v < minVal {
// 					minVal = v
// 				}
// 				if v > maxVal {
// 					maxVal = v
// 				}
// 			}
// 		}

// 		// After stretching, range should be close to 0-255
// 		if minVal > 10 {
// 			t.Errorf("Min value should be close to 0, got %d", minVal)
// 		}
// 		if maxVal < 245 {
// 			t.Errorf("Max value should be close to 255, got %d", maxVal)
// 		}
// 	}
// }

func TestExtractColorChannel(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	// Top half: yellow (Warframe reward text color)
	for y := 0; y < 50; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.RGBA{R: 230, G: 200, B: 100, A: 255})
		}
	}

	// Bottom half: dark background
	for y := 50; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.RGBA{R: 20, G: 20, B: 30, A: 255})
		}
	}

	// Extract yellow-ish colors
	extracted := ExtractColorChannel(img, 200, 255, 150, 255, 50, 150)

	// Top half should be white (extracted)
	topPixel := extracted.GrayAt(50, 25).Y
	if topPixel != 255 {
		t.Errorf("Expected top pixel to be white (255), got %d", topPixel)
	}

	// Bottom half should be black (not extracted)
	bottomPixel := extracted.GrayAt(50, 75).Y
	if bottomPixel != 0 {
		t.Errorf("Expected bottom pixel to be black (0), got %d", bottomPixel)
	}
}

func TestPreprocess(t *testing.T) {
	img := createColorTestImage(100, 100)
	opts := PreprocessOptions{
		Grayscale: true,
		Scale:     2.0,
	}

	result := Preprocess(img, opts)
	bounds := result.Bounds()

	if bounds.Dx() != 200 || bounds.Dy() != 200 {
		t.Errorf("Expected 200x200, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func BenchmarkToGrayscale(b *testing.B) {
	img := createColorTestImage(1920, 1080)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = toGrayscale(img)
	}
}

func BenchmarkContrastStretch(b *testing.B) {
	img := createColorTestImage(1920, 1080)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ContrastStretch(img)
	}
}

func BenchmarkScaleImage(b *testing.B) {
	img := createColorTestImage(1920, 1080)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = scaleImage(img, 2.0)
	}
}
