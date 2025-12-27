package domain

import "testing"

func TestRelativeRegion_ToAbsolute(t *testing.T) {
	tests := []struct {
		name         string
		region       RelativeRegion
		screenWidth  int
		screenHeight int
		want         AbsoluteRegion
	}{
		{
			name:         "center quarter",
			region:       RelativeRegion{X: 0.25, Y: 0.25, Width: 0.5, Height: 0.5},
			screenWidth:  1920,
			screenHeight: 1080,
			want:         AbsoluteRegion{X: 480, Y: 270, Width: 960, Height: 540},
		},
		{
			name:         "full screen",
			region:       RelativeRegion{X: 0, Y: 0, Width: 1.0, Height: 1.0},
			screenWidth:  2560,
			screenHeight: 1440,
			want:         AbsoluteRegion{X: 0, Y: 0, Width: 2560, Height: 1440},
		},
		{
			name:         "top right corner",
			region:       RelativeRegion{X: 0.75, Y: 0, Width: 0.25, Height: 0.25},
			screenWidth:  1920,
			screenHeight: 1080,
			want:         AbsoluteRegion{X: 1440, Y: 0, Width: 480, Height: 270},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.region.ToAbsolute(tt.screenWidth, tt.screenHeight)
			if got != tt.want {
				t.Errorf("ToAbsolute() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDetectAspectRatio(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		height int
		want   AspectRatio
	}{
		{"1080p", 1920, 1080, AspectRatio16x9},
		{"1440p", 2560, 1440, AspectRatio16x9},
		{"4K", 3840, 2160, AspectRatio16x9},
		{"ultrawide 1440p", 3440, 1440, AspectRatio21x9},
		{"ultrawide 1080p", 2560, 1080, AspectRatio21x9},
		{"16:10 laptop", 1920, 1200, AspectRatio16x10},
		{"4:3 legacy", 1024, 768, AspectRatio4x3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetectAspectRatio(tt.width, tt.height)
			if got != tt.want {
				t.Errorf("DetectAspectRatio(%d, %d) = %v, want %v", tt.width, tt.height, got, tt.want)
			}
		})
	}
}
