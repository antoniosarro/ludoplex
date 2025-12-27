package ocr

import (
	"image"
	"image/color"
)

// WarframeTheme represents Warframe UI color themes
type WarframeTheme struct {
	Name string
	// Primary text color range (RGB min/max)
	TextColorMin color.RGBA
	TextColorMax color.RGBA
}

// Known Warframe UI themes
var (
	ThemeVitruvian = WarframeTheme{
		Name:         "Vitruvian",
		TextColorMin: color.RGBA{R: 180, G: 160, B: 90, A: 255},
		TextColorMax: color.RGBA{R: 255, G: 240, B: 180, A: 255},
	}

	ThemeStalker = WarframeTheme{
		Name:         "Stalker",
		TextColorMin: color.RGBA{R: 140, G: 20, B: 20, A: 255},
		TextColorMax: color.RGBA{R: 255, G: 70, B: 60, A: 255},
	}

	ThemeCorpus = WarframeTheme{
		Name:         "Corpus",
		TextColorMin: color.RGBA{R: 30, G: 180, B: 230, A: 255},
		TextColorMax: color.RGBA{R: 120, G: 240, B: 255, A: 255},
	}

	ThemeOrokin = WarframeTheme{
		Name:         "Orokin",
		TextColorMin: color.RGBA{R: 220, G: 180, B: 90, A: 255},
		TextColorMax: color.RGBA{R: 255, G: 230, B: 170, A: 255},
	}

	// Default/fallback - covers most bright text
	ThemeDefault = WarframeTheme{
		Name:         "Default",
		TextColorMin: color.RGBA{R: 150, G: 150, B: 100, A: 255},
		TextColorMax: color.RGBA{R: 255, G: 255, B: 220, A: 255},
	}
)

// AllThemes contains all known themes for auto-detection
var AllThemes = []WarframeTheme{
	ThemeVitruvian,
	ThemeStalker,
	ThemeCorpus,
	ThemeOrokin,
	ThemeDefault,
}

// PreprocessForWarframe applies Warframe-specific preprocessing
func PreprocessForWarframe(img image.Image, theme *WarframeTheme) image.Image {
	if theme == nil {
		theme = &ThemeDefault
	}

	// Extract pixels matching the theme's text color
	extracted := ExtractColorChannel(
		img,
		theme.TextColorMin.R, theme.TextColorMax.R,
		theme.TextColorMin.G, theme.TextColorMax.G,
		theme.TextColorMin.B, theme.TextColorMax.B,
	)

	return extracted
}

// DetectTheme attempts to detect the Warframe UI theme from an image
func DetectTheme(img image.Image) *WarframeTheme {
	bounds := img.Bounds()
	sampleSize := 1000
	step := (bounds.Dx() * bounds.Dy()) / sampleSize
	if step < 1 {
		step = 1
	}

	// Count pixels matching each theme
	themeCounts := make(map[string]int)

	i := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i++
			if i%step != 0 {
				continue
			}

			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := uint8(r>>8), uint8(g>>8), uint8(b>>8)

			for _, theme := range AllThemes[:len(AllThemes)-1] { // Exclude default
				if colorInRange(r8, g8, b8, theme) {
					themeCounts[theme.Name]++
				}
			}
		}
	}

	// Find theme with most matches
	var bestTheme *WarframeTheme
	bestCount := 0
	for _, theme := range AllThemes[:len(AllThemes)-1] {
		if count := themeCounts[theme.Name]; count > bestCount {
			bestCount = count
			t := theme // Create a copy
			bestTheme = &t
		}
	}

	if bestTheme == nil {
		return &ThemeDefault
	}

	return bestTheme
}

func colorInRange(r, g, b uint8, theme WarframeTheme) bool {
	return r >= theme.TextColorMin.R && r <= theme.TextColorMax.R &&
		g >= theme.TextColorMin.G && g <= theme.TextColorMax.G &&
		b >= theme.TextColorMin.B && b <= theme.TextColorMax.B
}

// PreprocessRewardScreen applies optimal preprocessing for reward selection screens
func PreprocessRewardScreen(img image.Image) image.Image {
	// Detect theme first
	theme := DetectTheme(img)

	// Extract text color
	extracted := PreprocessForWarframe(img, theme)

	// Apply additional processing for better OCR
	// Scale up for better recognition of small text
	scaled := scaleImage(extracted, 2.0)

	return scaled
}

// PreprocessDropNotification applies preprocessing for drop notifications
func PreprocessDropNotification(img image.Image) image.Image {
	// Drop notifications are typically bright text on dark background
	gray := toGrayscale(img)
	stretched := ContrastStretch(gray)

	// Scale up
	scaled := scaleImage(stretched, 2.0)

	return scaled
}
