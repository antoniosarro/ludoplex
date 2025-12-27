package regions

import (
	"testing"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

func TestNewProvider(t *testing.T) {
	provider := NewProvider()

	if provider == nil {
		t.Fatal("Expected non-nil provider")
	}

	profiles := provider.GetAllProfiles()
	if len(profiles) != 4 {
		t.Errorf("Expected 4 profiles, got %d", len(profiles))
	}

	expectedRatios := []domain.AspectRatio{
		domain.AspectRatio16x9,
		domain.AspectRatio21x9,
		domain.AspectRatio16x10,
		domain.AspectRatio4x3,
	}

	for _, ratio := range expectedRatios {
		if _, ok := profiles[ratio]; !ok {
			t.Errorf("Missing profile for aspect ratio %s", ratio)
		}
	}
}

func TestProvider_GetRegion(t *testing.T) {
	provider := NewProvider()

	tests := []struct {
		name         string
		regionName   string
		screenWidth  int
		screenHeight int
		shouldExist  bool
	}{
		{"16:9 reward screen", "reward_screen", 1920, 1080, true},
		{"16:9 fullscreen", "fullscreen", 1920, 1080, true},
		{"21:9 reward screen", "reward_screen", 2560, 1080, true},
		{"16:10 reward screen", "reward_screen", 1920, 1200, true},
		{"4:3 reward screen", "reward_screen", 1024, 768, true},
		{"invalid region", "nonexistent_region", 1920, 1080, false},
		{"reward item 1", "reward_item_1", 1920, 1080, true},
		{"reward item 4", "reward_item_4", 1920, 1080, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			region, exists := provider.GetRegion(tt.regionName, tt.screenWidth, tt.screenHeight)

			if exists != tt.shouldExist {
				t.Errorf("GetRegion(%q) exists = %v, want %v", tt.regionName, exists, tt.shouldExist)
			}

			if exists {
				// Validate region bounds
				if region.X < 0 || region.X > 1 {
					t.Errorf("Invalid X coordinate: %f", region.X)
				}
				if region.Y < 0 || region.Y > 1 {
					t.Errorf("Invalid Y coordinate: %f", region.Y)
				}
				if region.Width <= 0 || region.Width > 1 {
					t.Errorf("Invalid width: %f", region.Width)
				}
				if region.Height <= 0 || region.Height > 1 {
					t.Errorf("Invalid height: %f", region.Height)
				}
				if region.X+region.Width > 1.01 { // Small tolerance for floating point
					t.Errorf("Region exceeds right edge: X=%f + Width=%f = %f", region.X, region.Width, region.X+region.Width)
				}
				if region.Y+region.Height > 1.01 {
					t.Errorf("Region exceeds bottom edge: Y=%f + Height=%f = %f", region.Y, region.Height, region.Y+region.Height)
				}
			}
		})
	}
}

func TestProvider_GetRegionForAspectRatio(t *testing.T) {
	provider := NewProvider()

	// Get same region for different aspect ratios
	region16x9, ok := provider.GetRegionForAspectRatio(RegionRewardScreen, domain.AspectRatio16x9)
	if !ok {
		t.Fatal("Expected to find 16:9 reward screen region")
	}

	region21x9, ok := provider.GetRegionForAspectRatio(RegionRewardScreen, domain.AspectRatio21x9)
	if !ok {
		t.Fatal("Expected to find 21:9 reward screen region")
	}

	// 21:9 should have different (more centered) X position
	if region16x9.X == region21x9.X {
		t.Log("Note: 16:9 and 21:9 have same X position (may be intentional)")
	}

	t.Logf("16:9 reward screen: X=%.3f Y=%.3f W=%.3f H=%.3f",
		region16x9.X, region16x9.Y, region16x9.Width, region16x9.Height)
	t.Logf("21:9 reward screen: X=%.3f Y=%.3f W=%.3f H=%.3f",
		region21x9.X, region21x9.Y, region21x9.Width, region21x9.Height)
}

func TestProvider_ListRegions(t *testing.T) {
	provider := NewProvider()
	regions := provider.ListRegions()

	if len(regions) == 0 {
		t.Error("Expected non-empty region list")
	}

	expectedRegions := []string{
		"reward_screen",
		"reward_item_1",
		"reward_item_2",
		"reward_item_3",
		"reward_item_4",
		"fullscreen",
	}

	for _, expected := range expectedRegions {
		found := false
		for _, r := range regions {
			if r == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected region %q not in list", expected)
		}
	}

	t.Logf("Available regions: %v", regions)
}

func TestProvider_GetAspectRatio(t *testing.T) {
	provider := NewProvider()

	tests := []struct {
		width    int
		height   int
		expected domain.AspectRatio
	}{
		{1920, 1080, domain.AspectRatio16x9},
		{2560, 1440, domain.AspectRatio16x9},
		{3840, 2160, domain.AspectRatio16x9},
		{2560, 1080, domain.AspectRatio21x9},
		{3440, 1440, domain.AspectRatio21x9},
		{1920, 1200, domain.AspectRatio16x10},
		{2560, 1600, domain.AspectRatio16x10},
		{1024, 768, domain.AspectRatio4x3},
		{1280, 960, domain.AspectRatio4x3},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			got := provider.GetAspectRatio(tt.width, tt.height)
			if got != tt.expected {
				t.Errorf("GetAspectRatio(%d, %d) = %s, want %s", tt.width, tt.height, got, tt.expected)
			}
		})
	}
}

func TestProvider_GetRewardItemRegions(t *testing.T) {
	provider := NewProvider()

	regions := provider.GetRewardItemRegions(1920, 1080)

	if len(regions) != 4 {
		t.Errorf("Expected 4 reward item regions, got %d", len(regions))
	}

	// Verify regions are ordered left to right
	for i := 1; i < len(regions); i++ {
		if regions[i].X <= regions[i-1].X {
			t.Errorf("Reward item regions not ordered left to right: item %d X=%f <= item %d X=%f",
				i+1, regions[i].X, i, regions[i-1].X)
		}
	}

	// Verify regions don't overlap significantly
	for i := 0; i < len(regions)-1; i++ {
		rightEdge := regions[i].X + regions[i].Width
		nextLeft := regions[i+1].X
		if rightEdge > nextLeft+0.01 { // Small tolerance
			t.Errorf("Reward item regions overlap: item %d right edge %f > item %d left edge %f",
				i+1, rightEdge, i+2, nextLeft)
		}
	}
}

func TestProvider_CalculateAbsoluteRegions(t *testing.T) {
	provider := NewProvider()

	// Test for 1920x1080
	absoluteRegions := provider.CalculateAbsoluteRegions(1920, 1080)

	rewardScreen, ok := absoluteRegions[RegionRewardScreen]
	if !ok {
		t.Fatal("Expected reward_screen in absolute regions")
	}

	// Verify absolute coordinates
	t.Logf("Absolute reward screen (1920x1080): X=%d Y=%d W=%d H=%d",
		rewardScreen.X, rewardScreen.Y, rewardScreen.Width, rewardScreen.Height)

	// X should be around 192 (10% of 1920)
	expectedX := 192 // 0.10 * 1920
	if abs(rewardScreen.X-expectedX) > 5 {
		t.Errorf("Expected X around %d, got %d", expectedX, rewardScreen.X)
	}

	// Test fullscreen is exactly screen size
	fullscreen, ok := absoluteRegions[RegionFullscreen]
	if !ok {
		t.Fatal("Expected fullscreen in absolute regions")
	}

	if fullscreen.X != 0 || fullscreen.Y != 0 {
		t.Errorf("Fullscreen should start at 0,0, got %d,%d", fullscreen.X, fullscreen.Y)
	}

	if fullscreen.Width != 1920 || fullscreen.Height != 1080 {
		t.Errorf("Fullscreen should be 1920x1080, got %dx%d", fullscreen.Width, fullscreen.Height)
	}
}

func TestProfile_AllRegionsValid(t *testing.T) {
	provider := NewProvider()
	profiles := provider.GetAllProfiles()

	for ratio, profile := range profiles {
		t.Run(string(ratio), func(t *testing.T) {
			for name, region := range profile.Regions {
				// Check bounds
				if region.X < 0 || region.X > 1 {
					t.Errorf("%s: region %s has invalid X: %f", ratio, name, region.X)
				}
				if region.Y < 0 || region.Y > 1 {
					t.Errorf("%s: region %s has invalid Y: %f", ratio, name, region.Y)
				}
				if region.Width <= 0 || region.Width > 1 {
					t.Errorf("%s: region %s has invalid Width: %f", ratio, name, region.Width)
				}
				if region.Height <= 0 || region.Height > 1 {
					t.Errorf("%s: region %s has invalid Height: %f", ratio, name, region.Height)
				}
				// Check region doesn't exceed screen
				if region.X+region.Width > 1.01 {
					t.Errorf("%s: region %s exceeds right edge", ratio, name)
				}
				if region.Y+region.Height > 1.01 {
					t.Errorf("%s: region %s exceeds bottom edge", ratio, name)
				}
			}
		})
	}
}

func TestProfile_RewardItemsNonOverlapping(t *testing.T) {
	provider := NewProvider()
	profiles := provider.GetAllProfiles()
	itemRegions := []RegionName{
		RegionRewardItem1,
		RegionRewardItem2,
		RegionRewardItem3,
		RegionRewardItem4,
	}

	for ratio, profile := range profiles {
		t.Run(string(ratio), func(t *testing.T) {
			for i := 0; i < len(itemRegions)-1; i++ {
				current := profile.Regions[itemRegions[i]]
				next := profile.Regions[itemRegions[i+1]]

				currentRight := current.X + current.Width
				if currentRight > next.X+0.02 { // 2% tolerance
					t.Errorf("%s: item %d overlaps with item %d (right edge %f > left edge %f)",
						ratio, i+1, i+2, currentRight, next.X)
				}
			}
		})
	}
}

func TestCreateCustomProfile(t *testing.T) {
	customRegions := map[RegionName]domain.RelativeRegion{
		RegionRewardScreen: {X: 0.15, Y: 0.25, Width: 0.70, Height: 0.45},
	}
	profile := CreateCustomProfile(domain.AspectRatio16x9, "Custom", customRegions)

	if profile.AspectRatio != domain.AspectRatio16x9 {
		t.Errorf("Expected 16:9, got %s", profile.AspectRatio)
	}

	if profile.Name != "Custom" {
		t.Errorf("Expected name 'Custom', got %s", profile.Name)
	}

	region, ok := profile.Regions[RegionRewardScreen]
	if !ok {
		t.Fatal("Expected reward_screen region")
	}

	if region.X != 0.15 {
		t.Errorf("Expected X 0.15, got %f", region.X)
	}
}

func TestMergeProfiles(t *testing.T) {
	base := newProfile16x9()
	custom := &Profile{
		AspectRatio: domain.AspectRatio16x9,
		Name:        "Custom 16:9",
		Regions: map[RegionName]domain.RelativeRegion{
			RegionRewardScreen: {X: 0.12, Y: 0.22, Width: 0.76, Height: 0.48},
		},
	}

	merged := MergeProfiles(base, custom)

	// Custom region should override
	rewardScreen := merged.Regions[RegionRewardScreen]
	if rewardScreen.X != 0.12 {
		t.Errorf("Expected merged reward_screen X=0.12, got %f", rewardScreen.X)
	}

	// Base region should be preserved
	fullscreen := merged.Regions[RegionFullscreen]
	if fullscreen.Width != 1.0 {
		t.Errorf("Expected fullscreen width 1.0, got %f", fullscreen.Width)
	}

	// Name should be from custom
	if merged.Name != "Custom 16:9" {
		t.Errorf("Expected name 'Custom 16:9', got %s", merged.Name)
	}
}

func TestProvider_FallbackToDefault(t *testing.T) {
	provider := NewProvider()
	// Test with an unusual aspect ratio that should fall back to 16:9
	region, ok := provider.GetRegion("reward_screen", 1000, 500) // 2:1 ratio

	if !ok {
		t.Fatal("Expected region to exist (should fall back to 16:9)")
	}

	// Should match 16:9 profile
	expected, _ := provider.GetRegionForAspectRatio(RegionRewardScreen, domain.AspectRatio16x9)
	if region.X != expected.X {
		t.Errorf("Expected fallback to 16:9, got different X: %f vs %f", region.X, expected.X)
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func BenchmarkProvider_GetRegion(b *testing.B) {
	provider := NewProvider()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = provider.GetRegion("reward_screen", 1920, 1080)
	}
}

func BenchmarkProvider_CalculateAbsoluteRegions(b *testing.B) {
	provider := NewProvider()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculateAbsoluteRegions(1920, 1080)
	}
}
