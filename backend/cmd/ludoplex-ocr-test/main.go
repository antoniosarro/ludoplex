package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/antoniosarro/ludoplex/internal/ocr"
)

func main() {
	imagePath := flag.String("image", "", "Path to image file")
	outputDir := flag.String("output", "/tmp/ludoplex-ocr", "Output directory for preprocessed images")
	preprocess := flag.String("preprocess", "reward", "Preprocessing mode: none, reward, drop, grayscale")
	showBoxes := flag.Bool("boxes", false, "Show bounding boxes for each word")
	showLines := flag.Bool("lines", false, "Show text lines")
	psm := flag.Int("psm", 6, "Page segmentation mode (6=block, 7=line, 11=sparse)")
	flag.Parse()

	if *imagePath == "" {
		fmt.Println("Usage: ludoplex-ocr-test --image <path> [options]")
		fmt.Println()
		fmt.Println("Options:")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// Create output directory
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create output dir: %v\n", err)
		os.Exit(1)
	}

	// Load image
	img, err := loadImage(*imagePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load image: %v\n", err)
		os.Exit(1)
	}

	bounds := img.Bounds()
	fmt.Printf("Image: %s (%dx%d)\n", *imagePath, bounds.Dx(), bounds.Dy())

	// Create OCR engine
	cfg := ocr.DefaultConfig()
	cfg.PageSegMode = *psm

	engine, err := ocr.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create OCR engine: %v\n", err)
		os.Exit(1)
	}
	defer engine.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Apply preprocessing
	var processed image.Image
	switch *preprocess {
	case "none":
		processed = img
		fmt.Println("Preprocessing: none")
	case "reward":
		theme := ocr.DetectTheme(img)
		fmt.Printf("Detected theme: %s\n", theme.Name)
		processed = ocr.PreprocessRewardScreen(img)
		fmt.Println("Preprocessing: reward screen")
	case "drop":
		processed = ocr.PreprocessDropNotification(img)
		fmt.Println("Preprocessing: drop notification")
	case "grayscale":
		processed = ocr.Preprocess(img, ocr.PreprocessOptions{Grayscale: true, Scale: 2.0})
		fmt.Println("Preprocessing: grayscale + scale")
	default:
		fmt.Fprintf(os.Stderr, "Unknown preprocess mode: %s\n", *preprocess)
		os.Exit(1)
	}

	// Save preprocessed image
	preprocessedPath := filepath.Join(*outputDir, "preprocessed.png")
	if err := saveImage(processed, preprocessedPath); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save preprocessed image: %v\n", err)
	} else {
		fmt.Printf("Saved preprocessed: %s\n", preprocessedPath)
	}

	fmt.Println()

	// Run OCR
	start := time.Now()
	result, err := engine.Recognize(ctx, processed)
	elapsed := time.Since(start)

	if err != nil {
		fmt.Fprintf(os.Stderr, "OCR failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("OCR completed in %v\n", elapsed)
	fmt.Println()
	fmt.Println("=== Recognized Text ===")
	fmt.Println(result.Text)
	fmt.Println("=======================")

	// Show bounding boxes if requested
	if *showBoxes {
		fmt.Println()
		fmt.Println("=== Word Bounding Boxes ===")

		boxes, err := engine.RecognizeWithBoxes(ctx, processed)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to get boxes: %v\n", err)
		} else {
			for i, box := range boxes {
				fmt.Printf("%3d: %-20s at (%4d,%4d) size %4dx%3d conf=%.1f%%\n",
					i+1, truncate(box.Text, 20),
					box.BoundingBox.X, box.BoundingBox.Y,
					box.BoundingBox.Width, box.BoundingBox.Height,
					box.Confidence)
			}
		}
	}

	// Show lines if requested
	if *showLines {
		fmt.Println()
		fmt.Println("=== Text Lines ===")

		lines, err := engine.RecognizeLines(ctx, processed)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to get lines: %v\n", err)
		} else {
			for i, line := range lines {
				fmt.Printf("%3d: %s\n", i+1, line.Text)
			}
		}
	}
}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	return img, err
}

func saveImage(img image.Image, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return png.Encode(f, img)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
