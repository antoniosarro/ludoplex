package regions

import (
	"github.com/antoniosarro/ludoplex/internal/domain"
)

// RegionName identifies a specific screen region
type RegionName string

const (
	// Reward screen regions
	RegionRewardScreen  RegionName = "reward_screen"
	RegionRewardItem1   RegionName = "reward_item_1"
	RegionRewardItem2   RegionName = "reward_item_2"
	RegionRewardItem3   RegionName = "reward_item_3"
	RegionRewardItem4   RegionName = "reward_item_4"
	RegionRewardTimer   RegionName = "reward_timer"
	RegionRewardPlayers RegionName = "reward_players"

	// Fissure mission regions
	RegionFissureDrop RegionName = "fissure_drop"

	// Relic selection regions
	RegionRelicSelection RegionName = "relic_selection"
	RegionRelicName      RegionName = "relic_name"

	// General UI regions
	RegionFullscreen RegionName = "fullscreen"
	RegionCenter     RegionName = "center"
	RegionTopHalf    RegionName = "top_half"
	RegionBottomHalf RegionName = "bottom_half"
)

// Provider implements the RegionProvider interface
type Provider struct {
	profiles map[domain.AspectRatio]*Profile
}

// NewProvider creates a new region provider with all aspect ratio profiles
func NewProvider() *Provider {
	return &Provider{
		profiles: map[domain.AspectRatio]*Profile{
			domain.AspectRatio16x9:  newProfile16x9(),
			domain.AspectRatio21x9:  newProfile21x9(),
			domain.AspectRatio16x10: newProfile16x10(),
			domain.AspectRatio4x3:   newProfile4x3(),
		},
	}
}

// GetRegion returns the region coordinates for a given region name and screen size
func (p *Provider) GetRegion(name string, screenWidth, screenHeight int) (domain.RelativeRegion, bool) {
	aspectRatio := domain.DetectAspectRatio(screenWidth, screenHeight)
	profile, ok := p.profiles[aspectRatio]
	if !ok {
		// Fall back to 16:9 profile
		profile = p.profiles[domain.AspectRatio16x9]
	}

	region, ok := profile.Regions[RegionName(name)]
	return region, ok
}

// GetRegionForAspectRatio returns the region for a specific aspect ratio
func (p *Provider) GetRegionForAspectRatio(name RegionName, aspectRatio domain.AspectRatio) (domain.RelativeRegion, bool) {
	profile, ok := p.profiles[aspectRatio]
	if !ok {
		profile = p.profiles[domain.AspectRatio16x9]
	}

	region, ok := profile.Regions[name]
	return region, ok
}

// ListRegions returns all available region names
func (p *Provider) ListRegions() []string {
	regions := []string{
		string(RegionRewardScreen),
		string(RegionRewardItem1),
		string(RegionRewardItem2),
		string(RegionRewardItem3),
		string(RegionRewardItem4),
		string(RegionRewardTimer),
		string(RegionRewardPlayers),
		string(RegionFissureDrop),
		string(RegionRelicSelection),
		string(RegionRelicName),
		string(RegionFullscreen),
		string(RegionCenter),
		string(RegionTopHalf),
		string(RegionBottomHalf),
	}
	return regions
}

// GetAspectRatio returns the detected aspect ratio for given dimensions
func (p *Provider) GetAspectRatio(width, height int) domain.AspectRatio {
	return domain.DetectAspectRatio(width, height)
}

// GetProfile returns the profile for a given aspect ratio
func (p *Provider) GetProfile(aspectRatio domain.AspectRatio) (*Profile, bool) {
	profile, ok := p.profiles[aspectRatio]
	return profile, ok
}

// GetAllProfiles returns all available profiles
func (p *Provider) GetAllProfiles() map[domain.AspectRatio]*Profile {
	return p.profiles
}

// GetRewardItemRegions returns all 4 reward item regions
func (p *Provider) GetRewardItemRegions(screenWidth, screenHeight int) []domain.RelativeRegion {
	regions := make([]domain.RelativeRegion, 4)

	for i := 0; i < 4; i++ {
		regionName := RegionName("reward_item_" + string(rune('1'+i)))
		if region, ok := p.GetRegion(string(regionName), screenWidth, screenHeight); ok {
			regions[i] = region
		}
	}

	return regions
}

// CalculateAbsoluteRegions converts relative regions to absolute pixel coordinates
func (p *Provider) CalculateAbsoluteRegions(screenWidth, screenHeight int) map[RegionName]domain.AbsoluteRegion {
	aspectRatio := domain.DetectAspectRatio(screenWidth, screenHeight)
	profile, ok := p.profiles[aspectRatio]
	if !ok {
		profile = p.profiles[domain.AspectRatio16x9]
	}

	result := make(map[RegionName]domain.AbsoluteRegion)
	for name, region := range profile.Regions {
		result[name] = region.ToAbsolute(screenWidth, screenHeight)
	}

	return result
}
