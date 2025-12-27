package ipc

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/antoniosarro/ludoplex/internal/domain"
	"github.com/antoniosarro/ludoplex/internal/regions"
	"github.com/antoniosarro/ludoplex/internal/scanner"
)

const (
	DefaultSocketPath = "/tmp/ludoplex.sock"
	DefaultTimeout    = 30 * time.Second
	Version           = "0.1.0"
)

type Config struct {
	SocketPath     string
	RequestTimeout time.Duration
}

func DefaultConfig() Config {
	socketPath := DefaultSocketPath
	if runtimeDir := os.Getenv("XDG_RUNTIME_DIR"); runtimeDir != "" {
		socketPath = filepath.Join(runtimeDir, "ludoplex.sock")
	}
	return Config{
		SocketPath:     socketPath,
		RequestTimeout: DefaultTimeout,
	}
}

type Server struct {
	config    Config
	scanner   *scanner.Scanner
	listener  net.Listener
	startedAt time.Time
	mu        sync.RWMutex
	running   bool
	clients   map[net.Conn]struct{}
	shutdown  chan struct{}
	wg        sync.WaitGroup
}

func New(cfg Config, scan *scanner.Scanner) *Server {
	return &Server{
		config:   cfg,
		scanner:  scan,
		clients:  make(map[net.Conn]struct{}),
		shutdown: make(chan struct{}),
	}
}

func (s *Server) Start() error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("server already running")
	}
	if err := os.Remove(s.config.SocketPath); err != nil && !os.IsNotExist(err) {
		s.mu.Unlock()
		return fmt.Errorf("failed to remove existing socket: %w", err)
	}
	socketDir := filepath.Dir(s.config.SocketPath)
	if err := os.MkdirAll(socketDir, 0755); err != nil {
		s.mu.Unlock()
		return fmt.Errorf("failed to create socket directory: %w", err)
	}
	listener, err := net.Listen("unix", s.config.SocketPath)
	if err != nil {
		s.mu.Unlock()
		return fmt.Errorf("failed to create socket: %w", err)
	}
	if err := os.Chmod(s.config.SocketPath, 0660); err != nil {
		listener.Close()
		s.mu.Unlock()
		return fmt.Errorf("failed to set socket permissions: %w", err)
	}
	s.listener = listener
	s.running = true
	s.startedAt = time.Now()
	s.shutdown = make(chan struct{})
	s.mu.Unlock()
	s.wg.Add(1)
	go s.acceptLoop()
	return nil
}

func (s *Server) Stop() error {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return nil
	}
	s.running = false
	close(s.shutdown)
	if s.listener != nil {
		s.listener.Close()
	}
	for conn := range s.clients {
		conn.Close()
	}
	s.clients = make(map[net.Conn]struct{})
	s.mu.Unlock()
	s.wg.Wait()
	os.Remove(s.config.SocketPath)
	return nil
}

func (s *Server) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

func (s *Server) SocketPath() string {
	return s.config.SocketPath
}

func (s *Server) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.shutdown:
				return
			default:
				continue
			}
		}
		s.mu.Lock()
		s.clients[conn] = struct{}{}
		s.mu.Unlock()
		s.wg.Add(1)
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer s.wg.Done()
	defer func() {
		s.mu.Lock()
		delete(s.clients, conn)
		s.mu.Unlock()
		conn.Close()
	}()
	reader := bufio.NewReader(conn)
	for {
		select {
		case <-s.shutdown:
			return
		default:
		}
		conn.SetReadDeadline(time.Now().Add(time.Minute))
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return
		}
		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			resp := NewErrorResponse("", ErrCodeInvalidRequest, "Invalid JSON", err.Error())
			s.sendResponse(conn, resp)
			continue
		}
		resp := s.handleRequest(req)
		s.sendResponse(conn, resp)
		if req.Action == ActionShutdown {
			go s.Stop()
			return
		}
	}
}

func (s *Server) sendResponse(conn net.Conn, resp Response) {
	data, err := json.Marshal(resp)
	if err != nil {
		return
	}
	conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	conn.Write(append(data, '\n'))
}

func (s *Server) handleRequest(req Request) Response {
	ctx, cancel := context.WithTimeout(context.Background(), s.config.RequestTimeout)
	defer cancel()
	switch req.Action {
	case ActionPing:
		return s.handlePing(req)
	case ActionScan:
		return s.handleScan(ctx, req)
	case ActionScanReward:
		return s.handleScanReward(ctx, req)
	case ActionScanFullscreen:
		return s.handleScanFullscreen(ctx, req)
	case ActionGetPrice:
		return s.handleGetPrice(ctx, req)
	case ActionSearchItems:
		return s.handleSearchItems(ctx, req)
	case ActionRefreshCache:
		return s.handleRefreshCache(ctx, req)
	case ActionGetCacheStats:
		return s.handleGetCacheStats(req)
	case ActionGetRegions:
		return s.handleGetRegions(req)
	case ActionGetMonitor:
		return s.handleGetMonitor(req)
	case ActionShutdown:
		return s.handleShutdown(req)
	default:
		return NewErrorResponse(req.ID, ErrCodeInvalidAction, "Unknown action", string(req.Action))
	}
}

func (s *Server) handlePing(req Request) Response {
	return NewSuccessResponse(req.ID, PingResponse{
		Version:   Version,
		Uptime:    int64(time.Since(s.startedAt).Seconds()),
		StartedAt: s.startedAt,
	})
}

func (s *Server) handleScan(ctx context.Context, req Request) Response {
	region := "reward_screen"
	if r, ok := req.Params["region"].(string); ok && r != "" {
		region = r
	}
	result, err := s.scanner.Scan(ctx, region)
	if err != nil {
		return NewErrorResponse(req.ID, ErrCodeScanFailed, "Scan failed", err.Error())
	}
	// Get screen dimensions and item positions
	screenWidth, screenHeight, itemPositions := s.getItemPositions()
	return NewSuccessResponse(req.ID, ConvertScanResult(result, screenWidth, screenHeight, itemPositions))
}

func (s *Server) handleScanReward(ctx context.Context, req Request) Response {
	result, err := s.scanner.ScanRewardScreen(ctx)
	if err != nil {
		return NewErrorResponse(req.ID, ErrCodeScanFailed, "Scan failed", err.Error())
	}
	// Get screen dimensions and item positions
	screenWidth, screenHeight, itemPositions := s.getItemPositions()
	return NewSuccessResponse(req.ID, ConvertScanResult(result, screenWidth, screenHeight, itemPositions))
}

func (s *Server) handleScanFullscreen(ctx context.Context, req Request) Response {
	result, err := s.scanner.ScanFullscreen(ctx)
	if err != nil {
		return NewErrorResponse(req.ID, ErrCodeScanFailed, "Scan failed", err.Error())
	}
	screenWidth, screenHeight, itemPositions := s.getItemPositions()
	return NewSuccessResponse(req.ID, ConvertScanResult(result, screenWidth, screenHeight, itemPositions))
}

// getItemPositions calculates the screen positions for each reward item
func (s *Server) getItemPositions() (screenWidth, screenHeight int, positions []ItemPosition) {
	provider := s.scanner.GetRegionProvider()

	// Try to get monitor info from scanner's capturer
	// For now, use default values that can be overridden
	screenWidth = 1920
	screenHeight = 1080

	// Get the 4 reward item regions
	itemRegions := provider.GetRewardItemRegions(screenWidth, screenHeight)

	positions = make([]ItemPosition, len(itemRegions))
	for i, region := range itemRegions {
		abs := region.ToAbsolute(screenWidth, screenHeight)
		// Position the overlay box below the in-game item
		// Offset Y to place it under the item, with some padding
		positions[i] = ItemPosition{
			X:      abs.X,
			Y:      abs.Y + abs.Height + 10, // 10px below the item region
			Width:  abs.Width,
			Height: 120, // Fixed height for the info box
		}
	}

	return screenWidth, screenHeight, positions
}

func (s *Server) handleGetPrice(ctx context.Context, req Request) Response {
	itemName, ok := req.Params["item_name"].(string)
	if !ok || itemName == "" {
		return NewErrorResponse(req.ID, ErrCodeInvalidParams, "Missing item_name parameter", "")
	}
	price, err := s.scanner.GetMarketClient().GetPrice(ctx, itemName)
	if err != nil {
		if err == domain.ErrItemNotFound {
			return NewErrorResponse(req.ID, ErrCodeItemNotFound, "Item not found", itemName)
		}
		return NewErrorResponse(req.ID, ErrCodeMarketError, "Failed to get price", err.Error())
	}
	return NewSuccessResponse(req.ID, PriceResponse{
		ItemName:    itemName,
		Platinum:    price.Platinum,
		Ducats:      price.Ducats,
		VolumeToday: price.VolumeToday,
		Volume48h:   price.Volume48h,
		LastUpdated: price.LastUpdated,
	})
}

func (s *Server) handleSearchItems(ctx context.Context, req Request) Response {
	query, ok := req.Params["query"].(string)
	if !ok || query == "" {
		return NewErrorResponse(req.ID, ErrCodeInvalidParams, "Missing query parameter", "")
	}
	limit := 20
	if l, ok := req.Params["limit"].(float64); ok && l > 0 {
		limit = int(l)
	}
	items, err := s.scanner.GetMarketClient().SearchItems(ctx, query)
	if err != nil {
		return NewErrorResponse(req.ID, ErrCodeMarketError, "Search failed", err.Error())
	}
	total := len(items)
	if len(items) > limit {
		items = items[:limit]
	}
	results := make([]SearchResultItem, 0, len(items))
	for _, item := range items {
		results = append(results, SearchResultItem{
			Name:         item.Name,
			URLName:      item.URLName,
			AveragePrice: item.AveragePrice,
			VolumeToday:  item.VolumeToday,
		})
	}
	return NewSuccessResponse(req.ID, SearchResponse{
		Items: results,
		Total: total,
	})
}

func (s *Server) handleRefreshCache(ctx context.Context, req Request) Response {
	err := s.scanner.RefreshMarketCache(ctx)
	if err != nil {
		return NewErrorResponse(req.ID, ErrCodeMarketError, "Cache refresh failed", err.Error())
	}
	stats := s.scanner.GetMarketCacheStats()
	return NewSuccessResponse(req.ID, CacheStatsResponse{
		ItemCount:  stats.ItemCount,
		IsValid:    stats.IsValid,
		AgeSeconds: stats.AgeSeconds,
	})
}

func (s *Server) handleGetCacheStats(req Request) Response {
	stats := s.scanner.GetMarketCacheStats()
	return NewSuccessResponse(req.ID, CacheStatsResponse{
		ItemCount:  stats.ItemCount,
		IsValid:    stats.IsValid,
		AgeSeconds: stats.AgeSeconds,
	})
}

func (s *Server) handleGetRegions(req Request) Response {
	provider := s.scanner.GetRegionProvider()
	regionsList := provider.ListRegions()
	var width, height int
	var aspectRatio string
	if cap := s.scanner; cap != nil {
		aspectRatio = "unknown"
	}
	return NewSuccessResponse(req.ID, RegionsResponse{
		Regions:     regionsList,
		AspectRatio: aspectRatio,
		MonitorSize: struct {
			Width  int `json:"width"`
			Height int `json:"height"`
		}{
			Width:  width,
			Height: height,
		},
	})
}

func (s *Server) handleGetMonitor(req Request) Response {
	return NewSuccessResponse(req.ID, MonitorResponse{
		Name:    "unknown",
		Width:   0,
		Height:  0,
		Scale:   1.0,
		Focused: true,
	})
}

func (s *Server) handleShutdown(req Request) Response {
	return NewSuccessResponse(req.ID, map[string]string{
		"message": "Server shutting down",
	})
}

// Ensure regions package is imported
var _ = regions.RegionRewardItem1
