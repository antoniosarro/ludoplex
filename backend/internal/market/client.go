package market

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

const (
	defaultPricesURL        = "https://api.warframestat.us/wfinfo/prices"
	defaultFilteredItemsURL = "https://api.warframestat.us/wfinfo/filtered_items"
	defaultTimeout          = 30 * time.Second
	defaultUserAgent        = "Ludoplex/1.0"
)

// Config holds market client configuration
type Config struct {
	PricesURL        string
	FilteredItemsURL string
	Timeout          time.Duration
	UserAgent        string
	CacheTTL         time.Duration
}

// DefaultConfig returns sensible defaults
func DefaultConfig() Config {
	return Config{
		PricesURL:        defaultPricesURL,
		FilteredItemsURL: defaultFilteredItemsURL,
		Timeout:          defaultTimeout,
		UserAgent:        defaultUserAgent,
		CacheTTL:         15 * time.Minute,
	}
}

// Client implements the PriceProvider interface
type Client struct {
	config     Config
	httpClient *http.Client
	cache      *Cache
}

// New creates a new market client
func New(cfg Config) *Client {
	if cfg.PricesURL == "" {
		cfg.PricesURL = defaultPricesURL
	}
	if cfg.FilteredItemsURL == "" {
		cfg.FilteredItemsURL = defaultFilteredItemsURL
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = defaultTimeout
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = defaultUserAgent
	}
	if cfg.CacheTTL == 0 {
		cfg.CacheTTL = 15 * time.Minute
	}

	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
		cache: NewCache(cfg.CacheTTL),
	}
}

// API response types for warframestat.us

// PriceEntry represents a single item price from the prices API
type PriceEntry struct {
	Name         string `json:"name"`
	YesterdayVol string `json:"yesterday_vol"`
	TodayVol     string `json:"today_vol"`
	CustomAvg    string `json:"custom_avg"`
}

// FilteredItems represents the filtered_items API response
type FilteredItems struct {
	Eqmt         map[string]EquipmentItem `json:"eqmt"`
	IgnoredItems map[string]interface{}   `json:"ignored_items"`
	Relics       Relics                   `json:"relics"`
}

// EquipmentItem represents an equipment item with its parts
type EquipmentItem struct {
	ItemType string              `json:"item_type"`
	Parts    map[string]PartItem `json:"parts"`
}

// PartItem represents a part with its ducat value
type PartItem struct {
	Ducats int `json:"ducats"`
}

// Relics contains all relic tiers
type Relics struct {
	Lith map[string]Relic `json:"lith"`
	Meso map[string]Relic `json:"meso"`
	Neo  map[string]Relic `json:"neo"`
	Axi  map[string]Relic `json:"axi"`
}

// Relic represents a single relic and its drops
type Relic struct {
	Common1   string `json:"common1"`
	Common2   string `json:"common2"`
	Common3   string `json:"common3"`
	Uncommon1 string `json:"uncommon1"`
	Uncommon2 string `json:"uncommon2"`
	Rare1     string `json:"rare1"`
}

// GetPrice fetches the current market price for an item
func (c *Client) GetPrice(ctx context.Context, itemName string) (*domain.MarketPrice, error) {
	// Normalize item name
	normalizedName := normalizeItemName(itemName)

	// Check cache first
	if price, found := c.cache.GetPrice(normalizedName); found {
		return price, nil
	}

	// Ensure we have price data loaded
	if err := c.ensurePriceDataLoaded(ctx); err != nil {
		return nil, err
	}

	// Try to find the price
	if price, found := c.cache.GetPrice(normalizedName); found {
		return price, nil
	}

	// Try alternative name formats
	alternativeNames := []string{
		itemName,
		itemName + " Blueprint",
		strings.TrimSuffix(itemName, " Blueprint"),
	}

	for _, name := range alternativeNames {
		normalized := normalizeItemName(name)
		if price, found := c.cache.GetPrice(normalized); found {
			return price, nil
		}
	}

	return nil, domain.ErrItemNotFound
}

// SearchItems searches for items matching the query
func (c *Client) SearchItems(ctx context.Context, query string) ([]domain.MarketItem, error) {
	// Ensure we have data loaded
	if err := c.ensurePriceDataLoaded(ctx); err != nil {
		return nil, err
	}

	allItems, found := c.cache.GetAllItems()
	if !found {
		return nil, domain.ErrMarketUnavailable
	}

	// Filter items matching query
	query = strings.ToLower(query)
	var results []domain.MarketItem

	for _, item := range allItems {
		if strings.Contains(strings.ToLower(item.Name), query) {
			results = append(results, item)
		}
	}

	return results, nil
}

// RefreshCache refreshes the item cache from the API
func (c *Client) RefreshCache(ctx context.Context) error {
	// Fetch prices
	prices, err := c.fetchPrices(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch prices: %w", err)
	}

	// Fetch filtered items for ducat values
	filteredItems, err := c.fetchFilteredItems(ctx)
	if err != nil {
		// Non-fatal, we can continue without ducat info
		filteredItems = nil
	}

	// Build ducat lookup
	ducatLookup := make(map[string]int)
	if filteredItems != nil {
		for _, eqmt := range filteredItems.Eqmt {
			for partName, part := range eqmt.Parts {
				ducatLookup[normalizeItemName(partName)] = part.Ducats
			}
		}
	}

	// Process prices into cache
	items := make([]domain.MarketItem, 0, len(prices))

	for _, p := range prices {
		platinum := parseFloat(p.CustomAvg)
		todayVol := parseInt(p.TodayVol)
		yesterdayVol := parseInt(p.YesterdayVol)

		normalizedName := normalizeItemName(p.Name)

		// Create market price
		price := &domain.MarketPrice{
			Platinum:    platinum,
			Ducats:      ducatLookup[normalizedName],
			VolumeToday: todayVol,
			Volume48h:   todayVol + yesterdayVol,
			LastUpdated: time.Now(),
		}

		// Cache the price
		c.cache.SetPrice(normalizedName, price)

		// Add to items list
		items = append(items, domain.MarketItem{
			Name:         p.Name,
			URLName:      normalizedName,
			AveragePrice: platinum,
			VolumeToday:  todayVol,
			Volume48h:    todayVol + yesterdayVol,
		})
	}

	// Store the relics if available
	if filteredItems != nil {
		c.cache.SetRelics(&filteredItems.Relics)
	}

	c.cache.SetAllItems(items)

	return nil
}

// GetCacheStats returns cache statistics
func (c *Client) GetCacheStats() domain.CacheStats {
	return c.cache.GetStats()
}

// GetRelics returns the cached relics data
func (c *Client) GetRelics() (*Relics, bool) {
	return c.cache.GetRelics()
}

// ensurePriceDataLoaded loads price data if not already cached
func (c *Client) ensurePriceDataLoaded(ctx context.Context) error {
	if _, found := c.cache.GetAllItems(); found {
		return nil
	}
	return c.RefreshCache(ctx)
}

// fetchPrices fetches price data from warframestat.us
func (c *Client) fetchPrices(ctx context.Context) ([]PriceEntry, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.config.PricesURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrMarketUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", domain.ErrMarketUnavailable, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var prices []PriceEntry
	if err := json.Unmarshal(body, &prices); err != nil {
		return nil, fmt.Errorf("failed to parse prices: %w", err)
	}

	return prices, nil
}

// fetchFilteredItems fetches filtered items data from warframestat.us
func (c *Client) fetchFilteredItems(ctx context.Context) (*FilteredItems, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.config.FilteredItemsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrMarketUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", domain.ErrMarketUnavailable, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var items FilteredItems
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("failed to parse filtered items: %w", err)
	}

	return &items, nil
}

// setHeaders sets common headers for API requests
func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("User-Agent", c.config.UserAgent)
	req.Header.Set("Accept", "application/json")
}

// normalizeItemName converts an item name to a normalized format for lookups
func normalizeItemName(name string) string {
	name = strings.ToLower(name)
	name = strings.TrimSpace(name)
	// Remove extra whitespace
	fields := strings.Fields(name)
	return strings.Join(fields, " ")
}

// parseFloat safely parses a string to float64
func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

// parseInt safely parses a string to int
func parseInt(s string) int {
	var i int
	fmt.Sscanf(s, "%d", &i)
	return i
}
