package capturer

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

// detectFocusedMonitor detects the currently focused monitor
func detectFocusedMonitor() (*domain.Monitor, error) {
	compositor := detectCompositor()

	var monitors []*domain.Monitor
	var err error

	switch compositor {
	case "hyprland":
		monitors, err = getMonitorsHyprland()
	case "sway":
		monitors, err = getMonitorsSway()
	case "niri":
		monitors, err = getMonitorsNiri()
	default:
		monitors, err = getMonitorsWlrRandr()
	}

	if err != nil {
		return nil, err
	}

	// Find focused monitor
	for _, m := range monitors {
		if m.Focused {
			return m, nil
		}
	}

	// Fallback to first monitor
	if len(monitors) > 0 {
		return monitors[0], nil
	}

	return nil, domain.ErrNoMonitor
}

// detectCompositor identifies the running Wayland compositor
func detectCompositor() string {
	// Check environment variables
	if desktop := os.Getenv("XDG_CURRENT_DESKTOP"); desktop != "" {
		switch strings.ToLower(desktop) {
		case "hyprland":
			return "hyprland"
		case "sway":
			return "sway"
		case "niri":
			return "niri"
		}
	}

	// Check compositor-specific env vars
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		return "hyprland"
	}
	if os.Getenv("SWAYSOCK") != "" {
		return "sway"
	}
	if os.Getenv("NIRI_SOCKET") != "" {
		return "niri"
	}

	return "unknown"
}

// getMonitorsHyprland gets monitor info from Hyprland
func getMonitorsHyprland() ([]*domain.Monitor, error) {
	cmd := exec.Command("hyprctl", "monitors", "-j")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("hyprctl failed: %w", err)
	}

	var hyprMonitors []struct {
		Name        string  `json:"name"`
		Width       int     `json:"width"`
		Height      int     `json:"height"`
		RefreshRate float64 `json:"refreshRate"`
		Scale       float64 `json:"scale"`
		X           int     `json:"x"`
		Y           int     `json:"y"`
		Focused     bool    `json:"focused"`
	}

	if err := json.Unmarshal(output, &hyprMonitors); err != nil {
		return nil, fmt.Errorf("failed to parse hyprctl output: %w", err)
	}

	monitors := make([]*domain.Monitor, len(hyprMonitors))
	for i, m := range hyprMonitors {
		monitors[i] = &domain.Monitor{
			Name:        m.Name,
			Width:       m.Width,
			Height:      m.Height,
			RefreshRate: m.RefreshRate,
			Scale:       m.Scale,
			X:           m.X,
			Y:           m.Y,
			Focused:     m.Focused,
		}
	}

	return monitors, nil
}

// getMonitorsSway gets monitor info from Sway
func getMonitorsSway() ([]*domain.Monitor, error) {
	cmd := exec.Command("swaymsg", "-t", "get_outputs", "-r")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("swaymsg failed: %w", err)
	}

	var swayOutputs []struct {
		Name string `json:"name"`
		Rect struct {
			X      int `json:"x"`
			Y      int `json:"y"`
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"rect"`
		Scale       float64 `json:"scale"`
		Focused     bool    `json:"focused"`
		CurrentMode struct {
			Width   int `json:"width"`
			Height  int `json:"height"`
			Refresh int `json:"refresh"`
		} `json:"current_mode"`
	}

	if err := json.Unmarshal(output, &swayOutputs); err != nil {
		return nil, fmt.Errorf("failed to parse swaymsg output: %w", err)
	}

	monitors := make([]*domain.Monitor, len(swayOutputs))
	for i, o := range swayOutputs {
		monitors[i] = &domain.Monitor{
			Name:        o.Name,
			Width:       o.CurrentMode.Width,
			Height:      o.CurrentMode.Height,
			RefreshRate: float64(o.CurrentMode.Refresh) / 1000.0,
			Scale:       o.Scale,
			X:           o.Rect.X,
			Y:           o.Rect.Y,
			Focused:     o.Focused,
		}
	}

	return monitors, nil
}

// getMonitorsNiri gets monitor info from Niri
func getMonitorsNiri() ([]*domain.Monitor, error) {
	cmd := exec.Command("niri", "msg", "-j", "outputs")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("niri msg failed: %w", err)
	}

	var niriOutputs map[string]struct {
		CurrentMode struct {
			Width       int `json:"width"`
			Height      int `json:"height"`
			RefreshRate int `json:"refresh_rate"`
		} `json:"current_mode"`
		Scale float64 `json:"scale"`
	}

	if err := json.Unmarshal(output, &niriOutputs); err != nil {
		return nil, fmt.Errorf("failed to parse niri output: %w", err)
	}

	monitors := make([]*domain.Monitor, 0, len(niriOutputs))
	for name, o := range niriOutputs {
		monitors = append(monitors, &domain.Monitor{
			Name:        name,
			Width:       o.CurrentMode.Width,
			Height:      o.CurrentMode.Height,
			RefreshRate: float64(o.CurrentMode.RefreshRate) / 1000.0,
			Scale:       o.Scale,
			Focused:     true, // Niri doesn't report focus, assume first
		})
	}

	return monitors, nil
}

// getMonitorsWlrRandr gets monitor info using wlr-randr (generic wlroots)
func getMonitorsWlrRandr() ([]*domain.Monitor, error) {
	cmd := exec.Command("wlr-randr", "--json")
	output, err := cmd.Output()
	if err != nil {
		// Try without --json flag (older versions)
		return getMonitorsWlrRandrLegacy()
	}

	var wlrOutputs []struct {
		Name   string  `json:"name"`
		Width  int     `json:"width"`
		Height int     `json:"height"`
		Scale  float64 `json:"scale"`
	}

	if err := json.Unmarshal(output, &wlrOutputs); err != nil {
		return getMonitorsWlrRandrLegacy()
	}

	monitors := make([]*domain.Monitor, len(wlrOutputs))
	for i, o := range wlrOutputs {
		monitors[i] = &domain.Monitor{
			Name:    o.Name,
			Width:   o.Width,
			Height:  o.Height,
			Scale:   o.Scale,
			Focused: i == 0, // Assume first is focused
		}
	}

	return monitors, nil
}

// getMonitorsWlrRandrLegacy parses text output from older wlr-randr
func getMonitorsWlrRandrLegacy() ([]*domain.Monitor, error) {
	cmd := exec.Command("wlr-randr")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("wlr-randr failed: %w", err)
	}

	return parseWlrRandrText(string(output))
}

// parseWlrRandrText parses the text output of wlr-randr
func parseWlrRandrText(output string) ([]*domain.Monitor, error) {
	var monitors []*domain.Monitor
	var current *domain.Monitor

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// New monitor starts with non-indented line
		if !strings.HasPrefix(line, " ") && len(trimmed) > 0 {
			if current != nil {
				monitors = append(monitors, current)
			}
			parts := strings.Fields(trimmed)
			if len(parts) > 0 {
				current = &domain.Monitor{
					Name:    parts[0],
					Scale:   1.0,
					Focused: len(monitors) == 0, // First is assumed focused
				}
			}
		}

		// Parse resolution from "current" mode line
		if current != nil && strings.Contains(trimmed, "current") {
			parts := strings.Fields(trimmed)
			if len(parts) > 0 {
				// Format: "1920x1080 px, ..."
				res := strings.Split(parts[0], "x")
				if len(res) == 2 {
					fmt.Sscanf(res[0], "%d", &current.Width)
					fmt.Sscanf(res[1], "%d", &current.Height)
				}
			}
		}
	}

	if current != nil {
		monitors = append(monitors, current)
	}

	if len(monitors) == 0 {
		return nil, domain.ErrNoMonitor
	}

	return monitors, nil
}

// GetAllMonitors returns all detected monitors
func GetAllMonitors() ([]*domain.Monitor, error) {
	compositor := detectCompositor()

	switch compositor {
	case "hyprland":
		return getMonitorsHyprland()
	case "sway":
		return getMonitorsSway()
	case "niri":
		return getMonitorsNiri()
	default:
		return getMonitorsWlrRandr()
	}
}

// GetCompositor returns the detected compositor name
func GetCompositor() string {
	return detectCompositor()
}
