package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/antoniosarro/ludoplex/internal/capturer"
	"github.com/antoniosarro/ludoplex/internal/domain"
	"github.com/antoniosarro/ludoplex/internal/ocr"
	"github.com/antoniosarro/ludoplex/internal/scanner"
)

func main() {
	// Flags
	imagePath := flag.String("image", "", "Path to image file (optional, captures screen if not provided)")
	regionName := flag.String("region", "reward_screen", "Region to scan")
	outputJSON := flag.Bool("json", false, "Output as JSON")
	listRegions := flag.Bool("list-regions", false, "List available regions")
	noPrices := flag.Bool("no-prices", false, "Disable price enrichment")
	timeout := flag.Duration("timeout", 30*time.Second, "Scan timeout")

	// Debug output flags
	debugDir := flag.String("debug-dir", "", "Directory to save debug images (captured region, preprocessed)")
	showRegion := flag.Bool("show-region", false, "Show region coordinates")

	// Preprocessing flags
	preprocessMode := flag.String("preprocess", "auto", "Preprocessing mode: auto, none, grayscale, threshold, contrast, invert, reward, drop")
	threshold := flag.Int("threshold", 128, "Threshold value for 'threshold' mode (0-255)")
	scale := flag.Float64("scale", 2.0, "Scale factor for preprocessing")
	theme := flag.String("theme", "auto", "Warframe UI theme: auto, vitruvian, stalker, corpus, orokin, default")

	// OCR flags
	ocrPSM := flag.Int("psm", 6, "Tesseract page segmentation mode (3=auto, 6=block, 7=line, 11=sparse, 12=sparse+OSD)")

	flag.Parse()

	// Create scanner config
	cfg := scanner.DefaultConfig()
	cfg.EnablePreprocessing = false // We'll handle it manually
	cfg.EnablePriceEnrich = !*noPrices
	cfg.OCRPageMode = *ocrPSM

	// Create capturer
	var cap domain.ScreenCapturer
	var err error

	if *imagePath != "" {
		cap, err = capturer.NewFromFile(*imagePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to load image: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Loaded image: %s\n", *imagePath)
	} else {
		cap, err = capturer.New(capturer.Config{})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to create screen capturer: %v\n", err)
			os.Exit(1)
		}
	}

	// Create scanner
	scan, err := scanner.New(cfg, cap)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create scanner: %v\n", err)
		os.Exit(1)
	}
	defer scan.Close()

	// Handle list regions
	if *listRegions {
		provider := scan.GetRegionProvider()
		fmt.Println("Available regions:")
		for _, r := range provider.ListRegions() {
			fmt.Printf("  - %s\n", r)
		}
		fmt.Println()
		fmt.Println("Preprocessing modes:")
		fmt.Println("  - auto      : Automatic based on region type")
		fmt.Println("  - none      : No preprocessing")
		fmt.Println("  - grayscale : Convert to grayscale + scale")
		fmt.Println("  - threshold : Grayscale + binary threshold")
		fmt.Println("  - contrast  : Grayscale + contrast stretch")
		fmt.Println("  - invert    : Grayscale + invert colors")
		fmt.Println("  - reward    : Warframe reward screen (color extraction)")
		fmt.Println("  - drop      : Fissure drop notification")
		fmt.Println()
		fmt.Println("Themes (for 'reward' mode):")
		fmt.Println("  - auto      : Auto-detect theme")
		fmt.Println("  - vitruvian : Gold/tan text")
		fmt.Println("  - stalker   : Red text")
		fmt.Println("  - corpus    : Blue/cyan text")
		fmt.Println("  - orokin    : Gold text")
		fmt.Println("  - default   : Generic light text")
		os.Exit(0)
	}

	// Get monitor info
	monitor, err := cap.GetMonitor()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get monitor: %v\n", err)
		os.Exit(1)
	}

	provider := scan.GetRegionProvider()
	aspectRatio := provider.GetAspectRatio(monitor.Width, monitor.Height)

	fmt.Printf("Monitor: %s (%dx%d)\n", monitor.Name, monitor.Width, monitor.Height)
	fmt.Printf("Aspect ratio: %s\n", aspectRatio)
	fmt.Printf("Region: %s\n", *regionName)
	fmt.Printf("Preprocess: %s (scale=%.1f, threshold=%d, theme=%s)\n", *preprocessMode, *scale, *threshold, *theme)
	fmt.Printf("OCR PSM: %d\n", *ocrPSM)
	fmt.Printf("Price enrichment: %v\n", cfg.EnablePriceEnrich)

	// Show region coordinates if requested
	if *showRegion {
		relRegion, ok := provider.GetRegion(*regionName, monitor.Width, monitor.Height)
		if ok {
			absRegion := relRegion.ToAbsolute(monitor.Width, monitor.Height)
			fmt.Println()
			fmt.Println("=== Region Coordinates ===")
			fmt.Printf("Relative: X=%.3f Y=%.3f W=%.3f H=%.3f\n",
				relRegion.X, relRegion.Y, relRegion.Width, relRegion.Height)
			fmt.Printf("Absolute: X=%d Y=%d W=%d H=%d\n",
				absRegion.X, absRegion.Y, absRegion.Width, absRegion.Height)
		}
	}
	fmt.Println()

	// Create debug directory if specified
	if *debugDir != "" {
		if err := os.MkdirAll(*debugDir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to create debug directory: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Debug output: %s\n", *debugDir)
	}

	// Build preprocess options
	prepOpts := preprocessOptions{
		mode:      *preprocessMode,
		threshold: uint8(*threshold),
		scale:     *scale,
		theme:     *theme,
	}

	// Perform scan with debug output
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	fmt.Println("Scanning...")
	startTime := time.Now()

	result, err := scanWithDebug(ctx, cap, scan, *regionName, *debugDir, prepOpts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
		os.Exit(1)
	}

	totalTime := time.Since(startTime)

	// Output results
	if *outputJSON {
		outputJSONResult(result)
	} else {
		outputTextResult(result, totalTime)
	}
}

type preprocessOptions struct {
	mode      string
	threshold uint8
	scale     float64
	theme     string
}

func scanWithDebug(ctx context.Context, cap domain.ScreenCapturer, scan *scanner.Scanner, regionName, debugDir string, prepOpts preprocessOptions) (*domain.ScanResult, error) {
	startTime := time.Now()

	// Get monitor info
	monitor, err := cap.GetMonitor()
	if err != nil {
		return nil, fmt.Errorf("failed to get monitor: %w", err)
	}

	// Get region coordinates
	provider := scan.GetRegionProvider()
	region, ok := provider.GetRegion(regionName, monitor.Width, monitor.Height)
	if !ok {
		return nil, fmt.Errorf("region not found: %s", regionName)
	}

	// Capture the region
	capturedImg, err := cap.CaptureRegion(ctx, region)
	if err != nil {
		return nil, fmt.Errorf("failed to capture region: %w", err)
	}

	// Save debug images if directory specified
	if debugDir != "" {
		// Save fullscreen
		fullImg, err := cap.CaptureFullscreen(ctx)
		if err == nil {
			fullPath := filepath.Join(debugDir, "00_fullscreen.png")
			if err := saveImage(fullImg, fullPath); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to save fullscreen image: %v\n", err)
			} else {
				fmt.Printf("Saved fullscreen: %s (%dx%d)\n", fullPath,
					fullImg.Bounds().Dx(), fullImg.Bounds().Dy())
			}
		}

		// Save captured region
		capturedPath := filepath.Join(debugDir, "01_captured.png")
		if err := saveImage(capturedImg, capturedPath); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to save captured image: %v\n", err)
		} else {
			fmt.Printf("Saved captured region: %s (%dx%d)\n", capturedPath,
				capturedImg.Bounds().Dx(), capturedImg.Bounds().Dy())
		}

		// Save region info
		absRegion := region.ToAbsolute(monitor.Width, monitor.Height)
		infoPath := filepath.Join(debugDir, "region_info.txt")
		infoContent := fmt.Sprintf(`Region: %s
Monitor: %s (%dx%d)
Aspect Ratio: %s

Relative Coordinates:
  X: %.4f
  Y: %.4f
  Width: %.4f
  Height: %.4f

Absolute Coordinates:
  X: %d
  Y: %d
  Width: %d
  Height: %d

Preprocessing:
  Mode: %s
  Scale: %.1f
  Threshold: %d
  Theme: %s

To visualize in an image editor:
  Top-Left: (%d, %d)
  Bottom-Right: (%d, %d)
`,
			regionName,
			monitor.Name, monitor.Width, monitor.Height,
			provider.GetAspectRatio(monitor.Width, monitor.Height),
			region.X, region.Y, region.Width, region.Height,
			absRegion.X, absRegion.Y, absRegion.Width, absRegion.Height,
			prepOpts.mode, prepOpts.scale, prepOpts.threshold, prepOpts.theme,
			absRegion.X, absRegion.Y,
			absRegion.X+absRegion.Width, absRegion.Y+absRegion.Height,
		)
		os.WriteFile(infoPath, []byte(infoContent), 0644)
		fmt.Printf("Saved region info: %s\n", infoPath)
	}

	// Preprocess the image
	processedImg := preprocessImage(capturedImg, regionName, prepOpts)

	// Save preprocessed image
	if debugDir != "" {
		preprocessedPath := filepath.Join(debugDir, "02_preprocessed.png")
		if err := saveImage(processedImg, preprocessedPath); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to save preprocessed image: %v\n", err)
		} else {
			fmt.Printf("Saved preprocessed image: %s (%dx%d)\n", preprocessedPath,
				processedImg.Bounds().Dx(), processedImg.Bounds().Dy())
		}

		// For reward mode, also save theme detection info
		if prepOpts.mode == "auto" || prepOpts.mode == "reward" {
			detectedTheme := ocr.DetectTheme(capturedImg)
			themePath := filepath.Join(debugDir, "03_theme_info.txt")
			themeContent := fmt.Sprintf(`Detected Theme: %s

Theme Color Ranges:
  Vitruvian: R(180-255) G(160-240) B(90-180)  - Gold/tan
  Stalker:   R(140-255) G(20-70)   B(20-60)   - Red
  Corpus:    R(30-120)  G(180-240) B(230-255) - Blue/cyan
  Orokin:    R(220-255) G(180-230) B(90-170)  - Gold
  Default:   R(150-255) G(150-255) B(100-220) - Light text

If text is not visible in preprocessed image:
  1. Try --preprocess=grayscale for generic text
  2. Try --preprocess=contrast for low contrast
  3. Try --preprocess=threshold --threshold=100 (or adjust 50-200)
  4. Try --preprocess=invert if text is light on dark
  5. Try --theme=<name> to force a specific theme
`, detectedTheme.Name)
			os.WriteFile(themePath, []byte(themeContent), 0644)
			fmt.Printf("Saved theme info: %s\n", themePath)
		}
	}

	fmt.Println()

	// Now use the scanner to process the preprocessed image
	result, err := scan.ScanImage(ctx, processedImg, regionName)
	if err != nil {
		return nil, err
	}

	result.ProcessedIn = time.Since(startTime)
	return result, nil
}

func preprocessImage(img image.Image, regionName string, opts preprocessOptions) image.Image {
	mode := opts.mode

	// Auto mode selects based on region
	if mode == "auto" {
		switch regionName {
		case "reward_screen", "reward_item_1", "reward_item_2", "reward_item_3", "reward_item_4":
			mode = "reward"
		case "fissure_drop":
			mode = "drop"
		default:
			mode = "grayscale"
		}
	}

	switch mode {
	case "none":
		return img

	case "grayscale":
		return ocr.Preprocess(img, ocr.PreprocessOptions{
			Grayscale: true,
			Scale:     opts.scale,
		})

	case "threshold":
		return ocr.Preprocess(img, ocr.PreprocessOptions{
			Grayscale: true,
			Threshold: opts.threshold,
			Scale:     opts.scale,
		})

	case "contrast":
		scaled := ocr.Preprocess(img, ocr.PreprocessOptions{
			Scale: opts.scale,
		})
		return ocr.ContrastStretch(scaled)

	case "invert":
		return ocr.Preprocess(img, ocr.PreprocessOptions{
			Grayscale: true,
			Invert:    true,
			Scale:     opts.scale,
		})

	case "reward":
		// Use theme-based preprocessing
		var theme *ocr.WarframeTheme
		switch opts.theme {
		case "vitruvian":
			theme = &ocr.ThemeVitruvian
		case "stalker":
			theme = &ocr.ThemeStalker
		case "corpus":
			theme = &ocr.ThemeCorpus
		case "orokin":
			theme = &ocr.ThemeOrokin
		case "default":
			theme = &ocr.ThemeDefault
		default:
			// Auto-detect
			theme = ocr.DetectTheme(img)
		}
		extracted := ocr.PreprocessForWarframe(img, theme)
		return ocr.Preprocess(extracted, ocr.PreprocessOptions{
			Scale: opts.scale,
		})

	case "drop":
		return ocr.PreprocessDropNotification(img)

	default:
		fmt.Fprintf(os.Stderr, "Unknown preprocess mode: %s, using grayscale\n", mode)
		return ocr.Preprocess(img, ocr.PreprocessOptions{
			Grayscale: true,
			Scale:     opts.scale,
		})
	}
}

func saveImage(img image.Image, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func outputJSONResult(result *domain.ScanResult) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	encoder.Encode(result)
}

func outputTextResult(result *domain.ScanResult, totalTime time.Duration) {
	fmt.Println("=== Scan Results ===")
	fmt.Printf("Region: %s\n", result.Region)
	fmt.Printf("Captured at: %s\n", result.CapturedAt.Format(time.RFC3339))
	fmt.Printf("Processing time: %v\n", result.ProcessedIn)
	fmt.Printf("Total time: %v\n", totalTime)
	fmt.Println()

	fmt.Println("=== Raw OCR Text ===")
	if result.RawText == "" {
		fmt.Println("(no text detected)")
	} else {
		fmt.Println(result.RawText)
	}
	fmt.Println()

	fmt.Println("=== Detected Items ===")
	if len(result.Items) == 0 {
		fmt.Println("(no items detected)")
	} else {
		for i, item := range result.Items {
			fmt.Printf("%d. %s\n", i+1, item.Name)
			fmt.Printf("   Raw text: %q\n", item.RawText)
			fmt.Printf("   Confidence: %.1f%%\n", item.Confidence)

			if item.Price != nil {
				fmt.Printf("   Price: %.1f plat", item.Price.Platinum)
				if item.Price.Ducats > 0 {
					fmt.Printf(" (%d ducats)", item.Price.Ducats)
				}
				fmt.Printf("\n")
				fmt.Printf("   Volume: %d today, %d 48h\n", item.Price.VolumeToday, item.Price.Volume48h)
			}
			fmt.Println()
		}
	}
}
