package capturer

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"os/exec"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

// grimBackend implements ScreenshotBackend using grim
type grimBackend struct{}

func newGrimBackend() *grimBackend {
	return &grimBackend{}
}

func (g *grimBackend) Name() string {
	return "grim"
}

func (g *grimBackend) Capture(ctx context.Context, region domain.AbsoluteRegion) (image.Image, error) {
	// grim geometry format: "X,Y WxH"
	geometry := fmt.Sprintf("%d,%d %dx%d", region.X, region.Y, region.Width, region.Height)

	cmd := exec.CommandContext(ctx, "grim", "-g", geometry, "-t", "png", "-")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("grim failed: %w (stderr: %s)", err, stderr.String())
	}

	img, err := png.Decode(&stdout)
	if err != nil {
		return nil, fmt.Errorf("failed to decode grim output: %w", err)
	}

	return img, nil
}

func (g *grimBackend) CaptureOutput(ctx context.Context, outputName string) (image.Image, error) {
	cmd := exec.CommandContext(ctx, "grim", "-o", outputName, "-t", "png", "-")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("grim output capture failed: %w (stderr: %s)", err, stderr.String())
	}

	img, err := png.Decode(&stdout)
	if err != nil {
		return nil, fmt.Errorf("failed to decode grim output: %w", err)
	}

	return img, nil
}

// grimAvailable checks if grim is installed
func grimAvailable() bool {
	_, err := exec.LookPath("grim")
	return err == nil
}
