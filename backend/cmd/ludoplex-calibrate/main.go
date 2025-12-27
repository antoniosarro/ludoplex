package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/antoniosarro/ludoplex/internal/capturer"
	"github.com/antoniosarro/ludoplex/internal/domain"
	"github.com/antoniosarro/ludoplex/internal/regions"
)

func main() {
	// Flags
	outputDir := flag.String("output", "/tmp/ludoplex-calibrate", "Output directory for calibration images")
	imagePath := flag.String("image", "", "Use image file instead of screen capture")
	regionName := flag.String("region", "", "Highlight specific region (empty = all regions)")
	listRegions := flag.Bool("list", false, "List all available regions")
	showCoords := flag.Bool("coords", false, "Show region coordinates")
	aspectRatio := flag.String("aspect", "", "Force aspect ratio: 16:9, 21:9, 16:10, 4:3")

	flag.Parse()

	// Create region provider
	provider := regions.NewProvider()

	// Handle list regions
	if *listRegions {
		fmt.Println("Available regions:")
		for _, r := range provider.ListRegions() {
			fmt.Printf("  - %s\n", r)
		}
		os.Exit(0)
	}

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

	// Get monitor info
	monitor, err := cap.GetMonitor()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get monitor: %v\n", err)
		os.Exit(1)
	}

	// Determine aspect ratio
	detectedAspect := provider.GetAspectRatio(monitor.Width, monitor.Height)
	if *aspectRatio != "" {
		switch *aspectRatio {
		case "16:9":
			detectedAspect = domain.AspectRatio16x9
		case "21:9":
			detectedAspect = domain.AspectRatio21x9
		case "16:10":
			detectedAspect = domain.AspectRatio16x10
		case "4:3":
			detectedAspect = domain.AspectRatio4x3
		default:
			fmt.Fprintf(os.Stderr, "Unknown aspect ratio: %s\n", *aspectRatio)
			os.Exit(1)
		}
		fmt.Printf("Forced aspect ratio: %s\n", detectedAspect)
	}

	fmt.Printf("Monitor: %s (%dx%d)\n", monitor.Name, monitor.Width, monitor.Height)
	fmt.Printf("Detected aspect ratio: %s\n", detectedAspect)

	// Show coordinates if requested
	if *showCoords {
		printRegionCoordinates(provider, monitor.Width, monitor.Height, *regionName)
		if *outputDir == "" {
			os.Exit(0)
		}
	}

	// Create output directory
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create output directory: %v\n", err)
		os.Exit(1)
	}

	// Capture fullscreen
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Println("Capturing screen...")
	fullscreen, err := cap.CaptureFullscreen(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to capture screen: %v\n", err)
		os.Exit(1)
	}

	// Save original
	originalPath := filepath.Join(*outputDir, "00_original.png")
	if err := saveImage(fullscreen, originalPath); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save original: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Saved original: %s\n", originalPath)

	// Create annotated image with all regions
	annotated := annotateRegions(fullscreen, provider, monitor.Width, monitor.Height, *regionName)
	annotatedPath := filepath.Join(*outputDir, "01_regions_overlay.png")
	if err := saveImage(annotated, annotatedPath); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save annotated image: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Saved regions overlay: %s\n", annotatedPath)

	// If specific region requested, also save cropped version
	if *regionName != "" {
		region, ok := provider.GetRegion(*regionName, monitor.Width, monitor.Height)
		if ok {
			cropped, err := cap.CaptureRegion(ctx, region)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to capture region: %v\n", err)
			} else {
				croppedPath := filepath.Join(*outputDir, fmt.Sprintf("02_region_%s.png", *regionName))
				if err := saveImage(cropped, croppedPath); err != nil {
					fmt.Fprintf(os.Stderr, "Failed to save cropped region: %v\n", err)
				} else {
					fmt.Printf("Saved region crop: %s\n", croppedPath)
				}
			}
		}
	}

	// Save region info text file
	infoPath := filepath.Join(*outputDir, "regions_info.txt")
	saveRegionInfo(infoPath, provider, monitor, detectedAspect)
	fmt.Printf("Saved region info: %s\n", infoPath)

	fmt.Println()
	fmt.Println("Calibration complete!")
	fmt.Printf("Open %s to review the region overlay.\n", annotatedPath)
	fmt.Println()
	fmt.Println("If regions don't match the Warframe UI:")
	fmt.Println("  1. Edit backend/internal/regions/profiles.go")
	fmt.Println("  2. Adjust the coordinates for your aspect ratio")
	fmt.Println("  3. Rebuild and run calibration again")
}

func printRegionCoordinates(provider *regions.Provider, width, height int, filterRegion string) {
	fmt.Println()
	fmt.Println("=== Region Coordinates ===")
	fmt.Printf("Screen: %dx%d\n", width, height)
	fmt.Println()

	for _, name := range provider.ListRegions() {
		if filterRegion != "" && name != filterRegion {
			continue
		}

		region, ok := provider.GetRegion(name, width, height)
		if !ok {
			continue
		}

		abs := region.ToAbsolute(width, height)
		fmt.Printf("%s:\n", name)
		fmt.Printf("  Relative: X=%.4f Y=%.4f W=%.4f H=%.4f\n",
			region.X, region.Y, region.Width, region.Height)
		fmt.Printf("  Absolute: X=%d Y=%d W=%d H=%d\n",
			abs.X, abs.Y, abs.Width, abs.Height)
		fmt.Printf("  Pixels:   (%d,%d) to (%d,%d)\n",
			abs.X, abs.Y, abs.X+abs.Width, abs.Y+abs.Height)
		fmt.Println()
	}
}

func annotateRegions(img image.Image, provider *regions.Provider, width, height int, highlightRegion string) image.Image {
	bounds := img.Bounds()
	annotated := image.NewRGBA(bounds)
	draw.Draw(annotated, bounds, img, bounds.Min, draw.Src)

	// Define colors for different region types
	colors := map[string]color.RGBA{
		"reward_screen":   {R: 255, G: 0, B: 0, A: 180},   // Red
		"reward_item_1":   {R: 0, G: 255, B: 0, A: 180},   // Green
		"reward_item_2":   {R: 0, G: 200, B: 0, A: 180},   // Green
		"reward_item_3":   {R: 0, G: 150, B: 0, A: 180},   // Green
		"reward_item_4":   {R: 0, G: 100, B: 0, A: 180},   // Green
		"reward_timer":    {R: 255, G: 255, B: 0, A: 180}, // Yellow
		"reward_players":  {R: 255, G: 128, B: 0, A: 180}, // Orange
		"fissure_drop":    {R: 0, G: 255, B: 255, A: 180}, // Cyan
		"relic_selection": {R: 255, G: 0, B: 255, A: 180}, // Magenta
		"relic_name":      {R: 128, G: 0, B: 255, A: 180}, // Purple
	}
	defaultColor := color.RGBA{R: 100, G: 100, B: 255, A: 180} // Blue

	regionsToDraw := provider.ListRegions()

	// Filter to specific region if requested
	if highlightRegion != "" {
		regionsToDraw = []string{highlightRegion}
	}

	for _, name := range regionsToDraw {
		// Skip generic regions in full view
		if highlightRegion == "" && (name == "fullscreen" || name == "center" || name == "top_half" || name == "bottom_half") {
			continue
		}

		region, ok := provider.GetRegion(name, width, height)
		if !ok {
			continue
		}

		abs := region.ToAbsolute(width, height)

		// Get color
		c, ok := colors[name]
		if !ok {
			c = defaultColor
		}

		// Draw rectangle border (3 pixels thick)
		drawRectBorder(annotated, abs, c, 3)
	}

	return annotated
}

func drawRectBorder(img *image.RGBA, region domain.AbsoluteRegion, c color.RGBA, thickness int) {
	bounds := img.Bounds()

	// Clamp region to image bounds
	x1 := clamp(region.X, 0, bounds.Dx()-1)
	y1 := clamp(region.Y, 0, bounds.Dy()-1)
	x2 := clamp(region.X+region.Width, 0, bounds.Dx()-1)
	y2 := clamp(region.Y+region.Height, 0, bounds.Dy()-1)

	// Draw top border
	for y := y1; y < y1+thickness && y < y2; y++ {
		for x := x1; x <= x2; x++ {
			img.Set(x, y, c)
		}
	}

	// Draw bottom border
	for y := y2 - thickness + 1; y <= y2 && y > y1; y++ {
		for x := x1; x <= x2; x++ {
			img.Set(x, y, c)
		}
	}

	// Draw left border
	for x := x1; x < x1+thickness && x < x2; x++ {
		for y := y1; y <= y2; y++ {
			img.Set(x, y, c)
		}
	}

	// Draw right border
	for x := x2 - thickness + 1; x <= x2 && x > x1; x++ {
		for y := y1; y <= y2; y++ {
			img.Set(x, y, c)
		}
	}
}

func clamp(val, min, max int) int {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}

func saveImage(img image.Image, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func saveRegionInfo(path string, provider *regions.Provider, monitor *domain.Monitor, aspectRatio domain.AspectRatio) {
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()

	fmt.Fprintf(f, "Ludoplex Region Calibration\n")
	fmt.Fprintf(f, "===========================\n\n")
	fmt.Fprintf(f, "Monitor: %s\n", monitor.Name)
	fmt.Fprintf(f, "Resolution: %dx%d\n", monitor.Width, monitor.Height)
	fmt.Fprintf(f, "Scale: %.1f\n", monitor.Scale)
	fmt.Fprintf(f, "Aspect Ratio: %s\n", aspectRatio)
	fmt.Fprintf(f, "\n")

	fmt.Fprintf(f, "Region Coordinates\n")
	fmt.Fprintf(f, "------------------\n\n")

	for _, name := range provider.ListRegions() {
		region, ok := provider.GetRegion(name, monitor.Width, monitor.Height)
		if !ok {
			continue
		}

		abs := region.ToAbsolute(monitor.Width, monitor.Height)
		fmt.Fprintf(f, "%s:\n", name)
		fmt.Fprintf(f, "  Relative: X=%.4f Y=%.4f W=%.4f H=%.4f\n",
			region.X, region.Y, region.Width, region.Height)
		fmt.Fprintf(f, "  Absolute: X=%d Y=%d W=%d H=%d\n",
			abs.X, abs.Y, abs.Width, abs.Height)
		fmt.Fprintf(f, "\n")
	}

	fmt.Fprintf(f, "\nColor Legend (in overlay image)\n")
	fmt.Fprintf(f, "--------------------------------\n")
	fmt.Fprintf(f, "Red:     reward_screen (full reward area)\n")
	fmt.Fprintf(f, "Green:   reward_item_1-4 (individual items)\n")
	fmt.Fprintf(f, "Yellow:  reward_timer\n")
	fmt.Fprintf(f, "Orange:  reward_players\n")
	fmt.Fprintf(f, "Cyan:    fissure_drop\n")
	fmt.Fprintf(f, "Magenta: relic_selection\n")
	fmt.Fprintf(f, "Purple:  relic_name\n")
	fmt.Fprintf(f, "Blue:    other regions\n")
}
