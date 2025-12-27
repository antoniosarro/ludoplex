package main

import (
	"context"
	"flag"
	"fmt"
	"image/png"
	"os"
	"time"

	"github.com/antoniosarro/ludoplex/internal/capturer"
	"github.com/antoniosarro/ludoplex/internal/domain"
)

func main() {
	outputPath := flag.String("output", "/tmp/ludoplex-capture-test.png", "Output path for captured image")
	testImage := flag.String("image", "", "Test image to use instead of screen capture")
	regionX := flag.Float64("x", 0.0, "Region X (0.0-1.0)")
	regionY := flag.Float64("y", 0.0, "Region Y (0.0-1.0)")
	regionW := flag.Float64("w", 1.0, "Region width (0.0-1.0)")
	regionH := flag.Float64("h", 1.0, "Region height (0.0-1.0)")
	flag.Parse()

	var cap domain.ScreenCapturer
	var err error

	if *testImage != "" {
		fmt.Printf("Loading test image: %s\n", *testImage)
		cap, err = capturer.NewFromFile(*testImage)
	} else {
		fmt.Println("Initializing screen capturer...")
		cap, err = capturer.New(capturer.Config{})
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating capturer: %v\n", err)
		os.Exit(1)
	}

	monitor, err := cap.GetMonitor()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting monitor: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Monitor: %s (%dx%d, scale=%.1f)\n",
		monitor.Name, monitor.Width, monitor.Height, monitor.Scale)
	fmt.Printf("Compositor: %s\n", capturer.GetCompositor())
	fmt.Printf("Available backends: %v\n", capturer.AvailableBackends())

	region := domain.RelativeRegion{
		X:      *regionX,
		Y:      *regionY,
		Width:  *regionW,
		Height: *regionH,
	}

	fmt.Printf("\nCapturing region: X=%.2f Y=%.2f W=%.2f H=%.2f\n",
		region.X, region.Y, region.Width, region.Height)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	start := time.Now()
	img, err := cap.CaptureRegion(ctx, region)
	elapsed := time.Since(start)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Capture failed: %v\n", err)
		os.Exit(1)
	}

	bounds := img.Bounds()
	fmt.Printf("Captured: %dx%d in %v\n", bounds.Dx(), bounds.Dy(), elapsed)

	f, err := os.Create(*outputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding PNG: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Saved to: %s\n", *outputPath)
}
