package capturer

import (
	"testing"
)

func TestDetectCompositor(t *testing.T) {
	// This test just ensures the function doesn't panic
	compositor := detectCompositor()
	t.Logf("Detected compositor: %s", compositor)
}

func TestParseWlrRandrText(t *testing.T) {
	// Sample wlr-randr output
	output := `DP-1 "Some Monitor" (DP-1)
  Physical size: 600x340 mm
  Enabled: yes
  Modes:
    2560x1440 px, 144.000000 Hz (preferred, current)
    1920x1080 px, 60.000000 Hz
  Position: 0,0
  Transform: normal
  Scale: 1.000000
HDMI-A-1 "Another Monitor" (HDMI-A-1)
  Physical size: 530x300 mm
  Enabled: yes
  Modes:
    1920x1080 px, 60.000000 Hz (preferred, current)
  Position: 2560,0
  Transform: normal
  Scale: 1.000000`

	monitors, err := parseWlrRandrText(output)
	if err != nil {
		t.Fatalf("parseWlrRandrText failed: %v", err)
	}

	if len(monitors) != 2 {
		t.Errorf("Expected 2 monitors, got %d", len(monitors))
	}

	if monitors[0].Name != "DP-1" {
		t.Errorf("Expected first monitor name 'DP-1', got '%s'", monitors[0].Name)
	}

	// First monitor should be marked as focused
	if !monitors[0].Focused {
		t.Error("Expected first monitor to be focused")
	}
}

func TestGetCompositor(t *testing.T) {
	compositor := GetCompositor()
	t.Logf("Current compositor: %s", compositor)
}
