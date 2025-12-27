package regions

import (
	"github.com/antoniosarro/ludoplex/internal/domain"
)

// Profile contains region definitions for a specific aspect ratio
type Profile struct {
	AspectRatio domain.AspectRatio
	Name        string
	Regions     map[RegionName]domain.RelativeRegion
}

// newProfile16x9 creates the 16:9 aspect ratio profile (1920x1080, 2560x1440, 3840x2160)
func newProfile16x9() *Profile {
	return &Profile{
		AspectRatio: domain.AspectRatio16x9,
		Name:        "16:9 (Standard)",
		Regions: map[RegionName]domain.RelativeRegion{
			// Full reward screen area - contains item names
			RegionRewardScreen: {
				X:      0.25,
				Y:      0.30,
				Width:  0.50,
				Height: 0.15,
			},

			// Individual reward items (4 columns)
			RegionRewardItem1: {
				X:      0.115,
				Y:      0.25,
				Width:  0.175,
				Height: 0.40,
			},
			RegionRewardItem2: {
				X:      0.315,
				Y:      0.25,
				Width:  0.175,
				Height: 0.40,
			},
			RegionRewardItem3: {
				X:      0.515,
				Y:      0.25,
				Width:  0.175,
				Height: 0.40,
			},
			RegionRewardItem4: {
				X:      0.715,
				Y:      0.25,
				Width:  0.175,
				Height: 0.40,
			},

			// Timer region (top center)
			RegionRewardTimer: {
				X:      0.40,
				Y:      0.12,
				Width:  0.20,
				Height: 0.06,
			},

			// Player names region (bottom of reward screen)
			RegionRewardPlayers: {
				X:      0.10,
				Y:      0.70,
				Width:  0.80,
				Height: 0.10,
			},

			// Fissure drop notification (top right)
			RegionFissureDrop: {
				X:      0.65,
				Y:      0.02,
				Width:  0.33,
				Height: 0.12,
			},

			// Relic selection screen
			RegionRelicSelection: {
				X:      0.15,
				Y:      0.20,
				Width:  0.70,
				Height: 0.60,
			},

			// Relic name in selection
			RegionRelicName: {
				X:      0.35,
				Y:      0.15,
				Width:  0.30,
				Height: 0.08,
			},

			// Generic regions
			RegionFullscreen: {
				X:      0.0,
				Y:      0.0,
				Width:  1.0,
				Height: 1.0,
			},
			RegionCenter: {
				X:      0.25,
				Y:      0.25,
				Width:  0.50,
				Height: 0.50,
			},
			RegionTopHalf: {
				X:      0.0,
				Y:      0.0,
				Width:  1.0,
				Height: 0.50,
			},
			RegionBottomHalf: {
				X:      0.0,
				Y:      0.50,
				Width:  1.0,
				Height: 0.50,
			},
		},
	}
}

// newProfile21x9 creates the 21:9 ultrawide aspect ratio profile (2560x1080, 3440x1440)
func newProfile21x9() *Profile {
	return &Profile{
		AspectRatio: domain.AspectRatio21x9,
		Name:        "21:9 (Ultrawide)",
		Regions: map[RegionName]domain.RelativeRegion{
			// Full reward screen area - item names only
			RegionRewardScreen: {
				X:      0.35,
				Y:      0.30,
				Width:  0.30,
				Height: 0.15,
			},

			// Individual reward items
			RegionRewardItem1: {
				X:      0.195,
				Y:      0.25,
				Width:  0.140,
				Height: 0.40,
			},
			RegionRewardItem2: {
				X:      0.355,
				Y:      0.25,
				Width:  0.140,
				Height: 0.40,
			},
			RegionRewardItem3: {
				X:      0.515,
				Y:      0.25,
				Width:  0.140,
				Height: 0.40,
			},
			RegionRewardItem4: {
				X:      0.675,
				Y:      0.25,
				Width:  0.140,
				Height: 0.40,
			},

			// Timer region
			RegionRewardTimer: {
				X:      0.42,
				Y:      0.12,
				Width:  0.16,
				Height: 0.06,
			},

			// Player names region
			RegionRewardPlayers: {
				X:      0.18,
				Y:      0.70,
				Width:  0.64,
				Height: 0.10,
			},

			// Fissure drop notification
			RegionFissureDrop: {
				X:      0.70,
				Y:      0.02,
				Width:  0.28,
				Height: 0.12,
			},

			// Relic selection screen
			RegionRelicSelection: {
				X:      0.22,
				Y:      0.20,
				Width:  0.56,
				Height: 0.60,
			},

			// Relic name
			RegionRelicName: {
				X:      0.38,
				Y:      0.15,
				Width:  0.24,
				Height: 0.08,
			},

			// Generic regions
			RegionFullscreen: {
				X:      0.0,
				Y:      0.0,
				Width:  1.0,
				Height: 1.0,
			},
			RegionCenter: {
				X:      0.30,
				Y:      0.25,
				Width:  0.40,
				Height: 0.50,
			},
			RegionTopHalf: {
				X:      0.0,
				Y:      0.0,
				Width:  1.0,
				Height: 0.50,
			},
			RegionBottomHalf: {
				X:      0.0,
				Y:      0.50,
				Width:  1.0,
				Height: 0.50,
			},
		},
	}
}

// newProfile16x10 creates the 16:10 aspect ratio profile (1920x1200, 2560x1600)
func newProfile16x10() *Profile {
	return &Profile{
		AspectRatio: domain.AspectRatio16x10,
		Name:        "16:10 (Laptop/Mac)",
		Regions: map[RegionName]domain.RelativeRegion{
			// Full reward screen area
			RegionRewardScreen: {
				X:      0.25,
				Y:      0.32,
				Width:  0.50,
				Height: 0.14,
			},

			// Individual reward items
			RegionRewardItem1: {
				X:      0.115,
				Y:      0.27,
				Width:  0.175,
				Height: 0.38,
			},
			RegionRewardItem2: {
				X:      0.315,
				Y:      0.27,
				Width:  0.175,
				Height: 0.38,
			},
			RegionRewardItem3: {
				X:      0.515,
				Y:      0.27,
				Width:  0.175,
				Height: 0.38,
			},
			RegionRewardItem4: {
				X:      0.715,
				Y:      0.27,
				Width:  0.175,
				Height: 0.38,
			},

			// Timer region
			RegionRewardTimer: {
				X:      0.40,
				Y:      0.14,
				Width:  0.20,
				Height: 0.06,
			},

			// Player names region
			RegionRewardPlayers: {
				X:      0.10,
				Y:      0.72,
				Width:  0.80,
				Height: 0.10,
			},

			// Fissure drop notification
			RegionFissureDrop: {
				X:      0.65,
				Y:      0.02,
				Width:  0.33,
				Height: 0.11,
			},

			// Relic selection screen
			RegionRelicSelection: {
				X:      0.15,
				Y:      0.22,
				Width:  0.70,
				Height: 0.56,
			},

			// Relic name
			RegionRelicName: {
				X:      0.35,
				Y:      0.16,
				Width:  0.30,
				Height: 0.07,
			},

			// Generic regions
			RegionFullscreen: {
				X:      0.0,
				Y:      0.0,
				Width:  1.0,
				Height: 1.0,
			},
			RegionCenter: {
				X:      0.25,
				Y:      0.25,
				Width:  0.50,
				Height: 0.50,
			},
			RegionTopHalf: {
				X:      0.0,
				Y:      0.0,
				Width:  1.0,
				Height: 0.50,
			},
			RegionBottomHalf: {
				X:      0.0,
				Y:      0.50,
				Width:  1.0,
				Height: 0.50,
			},
		},
	}
}

// newProfile4x3 creates the 4:3 aspect ratio profile (1024x768, legacy)
func newProfile4x3() *Profile {
	return &Profile{
		AspectRatio: domain.AspectRatio4x3,
		Name:        "4:3 (Legacy)",
		Regions: map[RegionName]domain.RelativeRegion{
			// Full reward screen area
			RegionRewardScreen: {
				X:      0.20,
				Y:      0.28,
				Width:  0.60,
				Height: 0.18,
			},

			// Individual reward items - wider on 4:3
			RegionRewardItem1: {
				X:      0.07,
				Y:      0.23,
				Width:  0.20,
				Height: 0.45,
			},
			RegionRewardItem2: {
				X:      0.29,
				Y:      0.23,
				Width:  0.20,
				Height: 0.45,
			},
			RegionRewardItem3: {
				X:      0.51,
				Y:      0.23,
				Width:  0.20,
				Height: 0.45,
			},
			RegionRewardItem4: {
				X:      0.73,
				Y:      0.23,
				Width:  0.20,
				Height: 0.45,
			},

			// Timer region
			RegionRewardTimer: {
				X:      0.38,
				Y:      0.10,
				Width:  0.24,
				Height: 0.07,
			},

			// Player names region
			RegionRewardPlayers: {
				X:      0.05,
				Y:      0.75,
				Width:  0.90,
				Height: 0.10,
			},

			// Fissure drop notification
			RegionFissureDrop: {
				X:      0.60,
				Y:      0.02,
				Width:  0.38,
				Height: 0.14,
			},

			// Relic selection screen
			RegionRelicSelection: {
				X:      0.10,
				Y:      0.18,
				Width:  0.80,
				Height: 0.62,
			},

			// Relic name
			RegionRelicName: {
				X:      0.32,
				Y:      0.12,
				Width:  0.36,
				Height: 0.08,
			},

			// Generic regions
			RegionFullscreen: {
				X:      0.0,
				Y:      0.0,
				Width:  1.0,
				Height: 1.0,
			},
			RegionCenter: {
				X:      0.20,
				Y:      0.20,
				Width:  0.60,
				Height: 0.60,
			},
			RegionTopHalf: {
				X:      0.0,
				Y:      0.0,
				Width:  1.0,
				Height: 0.50,
			},
			RegionBottomHalf: {
				X:      0.0,
				Y:      0.50,
				Width:  1.0,
				Height: 0.50,
			},
		},
	}
}

// CreateCustomProfile creates a custom profile with specified regions
func CreateCustomProfile(aspectRatio domain.AspectRatio, name string, regions map[RegionName]domain.RelativeRegion) *Profile {
	return &Profile{
		AspectRatio: aspectRatio,
		Name:        name,
		Regions:     regions,
	}
}

// MergeProfiles merges a custom profile with a base profile
func MergeProfiles(base, custom *Profile) *Profile {
	merged := &Profile{
		AspectRatio: custom.AspectRatio,
		Name:        custom.Name,
		Regions:     make(map[RegionName]domain.RelativeRegion),
	}

	for name, region := range base.Regions {
		merged.Regions[name] = region
	}

	for name, region := range custom.Regions {
		merged.Regions[name] = region
	}

	return merged
}
