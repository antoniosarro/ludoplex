package capturer

import (
	"context"
	"fmt"
	"image"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

// Config holds configuration for the capturer
type Config struct {
	// PreferredTool specifies which screenshot tool to use (empty for auto-detect)
	PreferredTool string
}

// capturer implements domain.ScreenCapturer
type capturer struct {
	backend ScreenshotBackend
	monitor *domain.Monitor
}

// ScreenshotBackend is the internal interface for screenshot implementations
type ScreenshotBackend interface {
	// Capture takes a screenshot of the specified absolute region
	Capture(ctx context.Context, region domain.AbsoluteRegion) (image.Image, error)

	// CaptureOutput captures an entire output/monitor by name
	CaptureOutput(ctx context.Context, outputName string) (image.Image, error)

	// Name returns the backend name (e.g., "grim", "file")
	Name() string
}

// New creates a new screen capturer with auto-detected backend
func New(cfg Config) (domain.ScreenCapturer, error) {
	monitor, err := detectFocusedMonitor()
	if err != nil {
		return nil, fmt.Errorf("failed to detect monitor: %w", err)
	}

	backend, err := selectBackend(cfg.PreferredTool)
	if err != nil {
		return nil, fmt.Errorf("failed to select screenshot backend: %w", err)
	}

	return &capturer{
		backend: backend,
		monitor: monitor,
	}, nil
}

// NewWithMonitor creates a capturer with a specific monitor configuration
func NewWithMonitor(cfg Config, monitor *domain.Monitor) (domain.ScreenCapturer, error) {
	backend, err := selectBackend(cfg.PreferredTool)
	if err != nil {
		return nil, fmt.Errorf("failed to select screenshot backend: %w", err)
	}

	return &capturer{
		backend: backend,
		monitor: monitor,
	}, nil
}

func (c *capturer) CaptureRegion(ctx context.Context, region domain.RelativeRegion) (image.Image, error) {
	if c.monitor == nil {
		return nil, domain.ErrNoMonitor
	}

	absRegion := region.ToAbsolute(c.monitor.Width, c.monitor.Height)

	// Clamp region to monitor bounds
	absRegion = clampRegion(absRegion, c.monitor.Width, c.monitor.Height)

	img, err := c.backend.Capture(ctx, absRegion)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrCaptureFailed, err)
	}

	return img, nil
}

func (c *capturer) CaptureFullscreen(ctx context.Context) (image.Image, error) {
	if c.monitor == nil {
		return nil, domain.ErrNoMonitor
	}

	img, err := c.backend.CaptureOutput(ctx, c.monitor.Name)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrCaptureFailed, err)
	}

	return img, nil
}

func (c *capturer) GetMonitor() (*domain.Monitor, error) {
	if c.monitor == nil {
		return nil, domain.ErrNoMonitor
	}
	return c.monitor, nil
}

// RefreshMonitor updates the monitor information
func (c *capturer) RefreshMonitor() error {
	monitor, err := detectFocusedMonitor()
	if err != nil {
		return err
	}
	c.monitor = monitor
	return nil
}

// clampRegion ensures the region fits within screen bounds
func clampRegion(region domain.AbsoluteRegion, maxWidth, maxHeight int) domain.AbsoluteRegion {
	if region.X < 0 {
		region.X = 0
	}
	if region.Y < 0 {
		region.Y = 0
	}
	if region.X+region.Width > maxWidth {
		region.Width = maxWidth - region.X
	}
	if region.Y+region.Height > maxHeight {
		region.Height = maxHeight - region.Y
	}
	return region
}

// selectBackend chooses the appropriate screenshot backend
func selectBackend(preferred string) (ScreenshotBackend, error) {
	if preferred != "" {
		switch preferred {
		case "grim":
			if grimAvailable() {
				return newGrimBackend(), nil
			}
			return nil, fmt.Errorf("grim not available")
		case "file":
			return nil, fmt.Errorf("file backend requires NewFromFile constructor")
		default:
			return nil, fmt.Errorf("unknown backend: %s", preferred)
		}
	}

	// Auto-detect
	if grimAvailable() {
		return newGrimBackend(), nil
	}

	return nil, fmt.Errorf("no supported screenshot tool found")
}

// AvailableBackends returns a list of available screenshot backends
func AvailableBackends() []string {
	var backends []string

	if grimAvailable() {
		backends = append(backends, "grim")
	}

	return backends
}
