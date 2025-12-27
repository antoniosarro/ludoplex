package ocr

import (
	"context"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func createTextImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// White background
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.White)
		}
	}
	// Black rectangle in center (simulates text)
	for y := height / 4; y < height*3/4; y++ {
		for x := width / 4; x < width*3/4; x++ {
			img.Set(x, y, color.Black)
		}
	}
	return img
}

func TestEngine_New(t *testing.T) {
	engine, err := New(DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	cfg := engine.GetConfig()
	if len(cfg.Languages) == 0 {
		t.Error("Expected languages to be set")
	}
}

func TestEngine_NewWithInvalidLanguage(t *testing.T) {
	cfg := Config{
		Languages: []string{"invalid_language_xyz_123_nonexistent"},
	}

	engine, err := New(cfg)
	if err == nil {
		// Some tesseract versions don't validate language at SetLanguage time
		// They only fail when trying to recognize
		// So we'll just close the engine and skip this test
		engine.Close()
		t.Skip("Tesseract did not validate invalid language at creation time")
	}
}

func TestEngine_Recognize(t *testing.T) {
	engine, err := New(DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	img := createTextImage(200, 100)

	result, err := engine.Recognize(ctx, img)
	if err != nil {
		t.Fatalf("Recognize failed: %v", err)
	}

	t.Logf("Recognized text: %q", result.Text)
	// Note: A solid rectangle won't produce meaningful text, but shouldn't error
}

func TestEngine_Recognize_NilImage(t *testing.T) {
	engine, err := New(DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	_, err = engine.Recognize(ctx, nil)
	if err == nil {
		t.Error("Expected error for nil image")
	}
}

func TestEngine_Recognize_ContextCanceled(t *testing.T) {
	engine, err := New(DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	img := createTextImage(200, 100)
	_, err = engine.Recognize(ctx, img)
	if err == nil {
		t.Error("Expected error for canceled context")
	}
}

func TestEngine_RecognizeWithBoxes(t *testing.T) {
	engine, err := New(DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	img := createTextImage(200, 100)

	boxes, err := engine.RecognizeWithBoxes(ctx, img)
	if err != nil {
		t.Fatalf("RecognizeWithBoxes failed: %v", err)
	}

	t.Logf("Found %d text boxes", len(boxes))
	for i, box := range boxes {
		t.Logf("  Box %d: %q at (%d,%d) size %dx%d conf=%.1f%%",
			i, box.Text, box.BoundingBox.X, box.BoundingBox.Y,
			box.BoundingBox.Width, box.BoundingBox.Height, box.Confidence)
	}
}

func TestEngine_Close(t *testing.T) {
	engine, err := New(DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}

	// First close should succeed
	err = engine.Close()
	if err != nil {
		t.Errorf("First Close failed: %v", err)
	}

	// Second close should be a no-op (not crash)
	err = engine.Close()
	if err != nil {
		t.Errorf("Second Close should not error: %v", err)
	}
}

func TestEngine_RecognizeAfterClose(t *testing.T) {
	engine, err := New(DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}

	engine.Close()

	ctx := context.Background()
	img := createTextImage(200, 100)

	_, err = engine.Recognize(ctx, img)
	if err == nil {
		t.Error("Expected error when recognizing after close")
	}
}

func TestEngine_WithSampleImages(t *testing.T) {
	sampleDir := "../../../sample"
	if _, err := os.Stat(sampleDir); os.IsNotExist(err) {
		t.Skip("Sample directory not found, skipping sample image tests")
	}

	engine, err := New(DefaultConfig())
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	files, err := filepath.Glob(filepath.Join(sampleDir, "*.png"))
	if err != nil {
		t.Fatalf("Failed to glob sample files: %v", err)
	}

	if len(files) == 0 {
		t.Skip("No sample PNG files found")
	}

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			img, err := loadTestImage(file)
			if err != nil {
				t.Fatalf("Failed to load image: %v", err)
			}

			result, err := engine.Recognize(ctx, img)
			if err != nil {
				t.Errorf("Recognize failed: %v", err)
				return
			}

			t.Logf("Raw text (%d chars): %s", len(result.Text), truncate(result.Text, 200))

			// Test with preprocessing
			preprocessed := PreprocessRewardScreen(img)
			resultPrep, err := engine.Recognize(ctx, preprocessed)
			if err != nil {
				t.Errorf("Recognize (preprocessed) failed: %v", err)
				return
			}

			t.Logf("Preprocessed text (%d chars): %s", len(resultPrep.Text), truncate(resultPrep.Text, 200))
		})
	}
}

func loadTestImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	return img, err
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func BenchmarkEngine_Recognize(b *testing.B) {
	engine, err := New(DefaultConfig())
	if err != nil {
		b.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	img := createTextImage(800, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = engine.Recognize(ctx, img)
	}
}

func BenchmarkPreprocess(b *testing.B) {
	img := createTextImage(1920, 1080)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = PreprocessRewardScreen(img)
	}
}
