package ocr

import (
	"image"
	"image/color"
)

// PreprocessOptions configures image preprocessing
type PreprocessOptions struct {
	// Grayscale converts the image to grayscale
	Grayscale bool

	// Invert inverts the image colors (useful for light text on dark bg)
	Invert bool

	// Threshold applies binary thresholding (0 = disabled)
	Threshold uint8

	// Scale factor for resizing (1.0 = no change, 2.0 = double size)
	Scale float64
}

// DefaultPreprocessOptions returns defaults for Warframe screenshots
func DefaultPreprocessOptions() PreprocessOptions {
	return PreprocessOptions{
		Grayscale: true,
		Invert:    false,
		Threshold: 0,
		Scale:     1.0,
	}
}

// Preprocess applies preprocessing steps to improve OCR accuracy
func Preprocess(img image.Image, opts PreprocessOptions) image.Image {
	result := img

	if opts.Scale != 0 && opts.Scale != 1.0 {
		result = scaleImage(result, opts.Scale)
	}

	if opts.Grayscale {
		result = toGrayscale(result)
	}

	if opts.Invert {
		result = invertImage(result)
	}

	if opts.Threshold > 0 {
		result = thresholdImage(result, opts.Threshold)
	}

	return result
}

// toGrayscale converts an image to grayscale
func toGrayscale(img image.Image) *image.Gray {
	bounds := img.Bounds()
	gray := image.NewGray(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			gray.Set(x, y, color.GrayModel.Convert(img.At(x, y)))
		}
	}

	return gray
}

// invertImage inverts the colors of an image
func invertImage(img image.Image) image.Image {
	bounds := img.Bounds()
	inverted := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			inverted.Set(x, y, color.RGBA{
				R: uint8(255 - r>>8),
				G: uint8(255 - g>>8),
				B: uint8(255 - b>>8),
				A: uint8(a >> 8),
			})
		}
	}

	return inverted
}

// thresholdImage applies binary thresholding
func thresholdImage(img image.Image, threshold uint8) *image.Gray {
	bounds := img.Bounds()
	result := image.NewGray(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			grayColor := color.GrayModel.Convert(img.At(x, y)).(color.Gray)
			if grayColor.Y > threshold {
				result.SetGray(x, y, color.Gray{Y: 255})
			} else {
				result.SetGray(x, y, color.Gray{Y: 0})
			}
		}
	}

	return result
}

// scaleImage resizes an image by a scale factor
func scaleImage(img image.Image, scale float64) image.Image {
	bounds := img.Bounds()
	newWidth := int(float64(bounds.Dx()) * scale)
	newHeight := int(float64(bounds.Dy()) * scale)

	scaled := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			srcX := int(float64(x) / scale)
			srcY := int(float64(y) / scale)

			if srcX >= bounds.Dx() {
				srcX = bounds.Dx() - 1
			}
			if srcY >= bounds.Dy() {
				srcY = bounds.Dy() - 1
			}

			scaled.Set(x, y, img.At(bounds.Min.X+srcX, bounds.Min.Y+srcY))
		}
	}

	return scaled
}

// ContrastStretch enhances contrast by stretching the histogram
func ContrastStretch(img image.Image) *image.Gray {
	bounds := img.Bounds()
	gray := toGrayscale(img)

	// Find min and max values
	var minVal, maxVal uint8 = 255, 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			v := gray.GrayAt(x, y).Y
			if v < minVal {
				minVal = v
			}
			if v > maxVal {
				maxVal = v
			}
		}
	}

	// Stretch contrast
	if maxVal == minVal {
		return gray
	}

	result := image.NewGray(bounds)
	spread := float64(maxVal - minVal)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			v := gray.GrayAt(x, y).Y
			stretched := uint8(float64(v-minVal) / spread * 255)
			result.SetGray(x, y, color.Gray{Y: stretched})
		}
	}

	return result
}

// ExtractColorChannel extracts a specific color region based on RGB ranges
// Useful for extracting Warframe's gold/yellow reward text
func ExtractColorChannel(img image.Image, rMin, rMax, gMin, gMax, bMin, bMax uint8) *image.Gray {
	bounds := img.Bounds()
	result := image.NewGray(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := uint8(r>>8), uint8(g>>8), uint8(b>>8)

			if r8 >= rMin && r8 <= rMax &&
				g8 >= gMin && g8 <= gMax &&
				b8 >= bMin && b8 <= bMax {
				result.SetGray(x, y, color.Gray{Y: 255})
			} else {
				result.SetGray(x, y, color.Gray{Y: 0})
			}
		}
	}

	return result
}
