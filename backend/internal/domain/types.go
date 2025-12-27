package domain

import "time"

// RelativeRegion defines a screen region using relative coordinates (0.0 to 1.0)
// This allows resolution-independent region definitions
type RelativeRegion struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// AbsoluteRegion defines a screen region using pixel coordinates
type AbsoluteRegion struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ToAbsolute converts relative coordinates to absolute pixel coordinates
func (r RelativeRegion) ToAbsolute(screenWidth, screenHeight int) AbsoluteRegion {
	return AbsoluteRegion{
		X:      int(r.X * float64(screenWidth)),
		Y:      int(r.Y * float64(screenHeight)),
		Width:  int(r.Width * float64(screenWidth)),
		Height: int(r.Height * float64(screenHeight)),
	}
}

// BoundingBox represents the location of detected text within an image
type BoundingBox struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// DetectedText represents raw OCR output before item parsing
type DetectedText struct {
	Text        string      `json:"text"`
	Confidence  float64     `json:"confidence"`
	BoundingBox BoundingBox `json:"bounding_box,omitempty"`
}

// DetectedItem represents a parsed Warframe item from OCR
type DetectedItem struct {
	Name        string       `json:"name"`
	RawText     string       `json:"raw_text"`
	Confidence  float64      `json:"confidence"`
	BoundingBox BoundingBox  `json:"bounding_box,omitempty"`
	Price       *MarketPrice `json:"price,omitempty"`
}

// MarketPrice contains pricing data from warframe.market
type MarketPrice struct {
	Platinum    float64   `json:"platinum"`
	Ducats      int       `json:"ducats"`
	VolumeToday int       `json:"volume_today"`
	Volume48h   int       `json:"volume_48h"`
	LastUpdated time.Time `json:"last_updated"`
}

// ScanResult contains the complete result of a screen scan
type ScanResult struct {
	Items       []DetectedItem `json:"items"`
	RawText     string         `json:"raw_text"`
	Region      string         `json:"region"`
	CapturedAt  time.Time      `json:"captured_at"`
	ProcessedIn time.Duration  `json:"processed_in"`
}

// Monitor represents display information
type Monitor struct {
	Name        string  `json:"name"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	Scale       float64 `json:"scale"`
	RefreshRate float64 `json:"refresh_rate"`
	X           int     `json:"x"`
	Y           int     `json:"y"`
	Focused     bool    `json:"focused"`
}

// AspectRatio represents common display aspect ratios
type AspectRatio string

const (
	AspectRatio16x9  AspectRatio = "16:9"
	AspectRatio21x9  AspectRatio = "21:9"
	AspectRatio16x10 AspectRatio = "16:10"
	AspectRatio4x3   AspectRatio = "4:3"
	AspectRatioOther AspectRatio = "other"
)

// DetectAspectRatio determines the aspect ratio from screen dimensions
func DetectAspectRatio(width, height int) AspectRatio {
	ratio := float64(width) / float64(height)

	switch {
	case ratio >= 2.3:
		return AspectRatio21x9
	case ratio >= 1.7:
		return AspectRatio16x9
	case ratio >= 1.55:
		return AspectRatio16x10
	case ratio >= 1.25:
		return AspectRatio4x3
	default:
		return AspectRatioOther
	}
}
