package ipc

import (
	"time"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

type Action string

const (
	ActionScan           Action = "scan"
	ActionScanReward     Action = "scan_reward"
	ActionScanFullscreen Action = "scan_fullscreen"
	ActionGetPrice       Action = "get_price"
	ActionSearchItems    Action = "search_items"
	ActionRefreshCache   Action = "refresh_cache"
	ActionGetCacheStats  Action = "get_cache_stats"
	ActionGetRegions     Action = "get_regions"
	ActionGetMonitor     Action = "get_monitor"
	ActionPing           Action = "ping"
	ActionShutdown       Action = "shutdown"
)

type Request struct {
	ID     string                 `json:"id"`
	Action Action                 `json:"action"`
	Params map[string]interface{} `json:"params,omitempty"`
}

type Response struct {
	ID      string      `json:"id"`
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

const (
	ErrCodeInvalidRequest = "INVALID_REQUEST"
	ErrCodeInvalidAction  = "INVALID_ACTION"
	ErrCodeInvalidParams  = "INVALID_PARAMS"
	ErrCodeScanFailed     = "SCAN_FAILED"
	ErrCodeItemNotFound   = "ITEM_NOT_FOUND"
	ErrCodeMarketError    = "MARKET_ERROR"
	ErrCodeInternalError  = "INTERNAL_ERROR"
	ErrCodeTimeout        = "TIMEOUT"
	ErrCodeShuttingDown   = "SHUTTING_DOWN"
)

type ScanParams struct {
	Region     string  `json:"region,omitempty"`
	Preprocess string  `json:"preprocess,omitempty"`
	Threshold  int     `json:"threshold,omitempty"`
	Scale      float64 `json:"scale,omitempty"`
	Theme      string  `json:"theme,omitempty"`
}

// ItemPosition represents the screen coordinates for rendering an item
type ItemPosition struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type ScanResponse struct {
	Items       []ItemInfo    `json:"items"`
	RawText     string        `json:"raw_text"`
	Region      string        `json:"region"`
	CapturedAt  time.Time     `json:"captured_at"`
	ProcessedIn time.Duration `json:"processed_in_ms"`
	// Screen dimensions for UI positioning
	ScreenWidth  int `json:"screen_width"`
	ScreenHeight int `json:"screen_height"`
}

type ItemInfo struct {
	Name        string       `json:"name"`
	RawText     string       `json:"raw_text"`
	Confidence  float64      `json:"confidence"`
	Platinum    float64      `json:"platinum,omitempty"`
	Ducats      int          `json:"ducats,omitempty"`
	VolumeToday int          `json:"volume_today,omitempty"`
	Volume48h   int          `json:"volume_48h,omitempty"`
	Position    ItemPosition `json:"position"` // Screen coordinates for this item
}

type PriceParams struct {
	ItemName string `json:"item_name"`
}

type PriceResponse struct {
	ItemName    string    `json:"item_name"`
	Platinum    float64   `json:"platinum"`
	Ducats      int       `json:"ducats"`
	VolumeToday int       `json:"volume_today"`
	Volume48h   int       `json:"volume_48h"`
	LastUpdated time.Time `json:"last_updated"`
}

type SearchParams struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"`
}

type SearchResponse struct {
	Items []SearchResultItem `json:"items"`
	Total int                `json:"total"`
}

type SearchResultItem struct {
	Name         string  `json:"name"`
	URLName      string  `json:"url_name"`
	AveragePrice float64 `json:"average_price"`
	VolumeToday  int     `json:"volume_today"`
}

type CacheStatsResponse struct {
	ItemCount  int  `json:"item_count"`
	IsValid    bool `json:"is_valid"`
	AgeSeconds int  `json:"age_seconds"`
}

type RegionsResponse struct {
	Regions     []string `json:"regions"`
	AspectRatio string   `json:"aspect_ratio"`
	MonitorSize struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	} `json:"monitor_size"`
}

type MonitorResponse struct {
	Name        string  `json:"name"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	Scale       float64 `json:"scale"`
	RefreshRate float64 `json:"refresh_rate"`
	Focused     bool    `json:"focused"`
}

type PingResponse struct {
	Version   string    `json:"version"`
	Uptime    int64     `json:"uptime_seconds"`
	StartedAt time.Time `json:"started_at"`
}

func NewSuccessResponse(id string, data interface{}) Response {
	return Response{
		ID:      id,
		Success: true,
		Data:    data,
	}
}

func NewErrorResponse(id string, code, message string, details string) Response {
	return Response{
		ID:      id,
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
}

func ConvertScanResult(result *domain.ScanResult, screenWidth, screenHeight int, itemPositions []ItemPosition) ScanResponse {
	items := make([]ItemInfo, 0, len(result.Items))
	for i, item := range result.Items {
		info := ItemInfo{
			Name:       item.Name,
			RawText:    item.RawText,
			Confidence: item.Confidence,
		}
		if item.Price != nil {
			info.Platinum = item.Price.Platinum
			info.Ducats = item.Price.Ducats
			info.VolumeToday = item.Price.VolumeToday
			info.Volume48h = item.Price.Volume48h
		}
		// Assign position if available
		if i < len(itemPositions) {
			info.Position = itemPositions[i]
		}
		items = append(items, info)
	}
	return ScanResponse{
		Items:        items,
		RawText:      result.RawText,
		Region:       result.Region,
		CapturedAt:   result.CapturedAt,
		ProcessedIn:  result.ProcessedIn,
		ScreenWidth:  screenWidth,
		ScreenHeight: screenHeight,
	}
}
