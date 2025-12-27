package market

import (
	"sync"
	"time"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

// Cache provides TTL-based caching for market data
type Cache struct {
	mu        sync.RWMutex
	ttl       time.Duration
	prices    map[string]*cachedPrice
	allItems  []domain.MarketItem
	itemsTime time.Time
	relics    *Relics
}

type cachedPrice struct {
	price     *domain.MarketPrice
	timestamp time.Time
}

// NewCache creates a new cache with the specified TTL
func NewCache(ttl time.Duration) *Cache {
	return &Cache{
		ttl:    ttl,
		prices: make(map[string]*cachedPrice),
	}
}

// GetPrice retrieves a cached price if valid
func (c *Cache) GetPrice(normalizedName string) (*domain.MarketPrice, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	cached, ok := c.prices[normalizedName]
	if !ok {
		return nil, false
	}

	if time.Since(cached.timestamp) > c.ttl {
		return nil, false
	}

	return cached.price, true
}

// SetPrice stores a price in the cache
func (c *Cache) SetPrice(normalizedName string, price *domain.MarketPrice) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.prices[normalizedName] = &cachedPrice{
		price:     price,
		timestamp: time.Now(),
	}
}

// GetAllItems retrieves the cached item list if valid
func (c *Cache) GetAllItems() ([]domain.MarketItem, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.allItems == nil {
		return nil, false
	}

	// Items list has longer TTL (1 hour)
	if time.Since(c.itemsTime) > time.Hour {
		return nil, false
	}

	return c.allItems, true
}

// SetAllItems stores the complete item list in cache
func (c *Cache) SetAllItems(items []domain.MarketItem) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.allItems = items
	c.itemsTime = time.Now()
}

// GetRelics retrieves the cached relics data
func (c *Cache) GetRelics() (*Relics, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.relics == nil {
		return nil, false
	}

	return c.relics, true
}

// SetRelics stores the relics data in cache
func (c *Cache) SetRelics(relics *Relics) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.relics = relics
}

// GetStats returns cache statistics
func (c *Cache) GetStats() domain.CacheStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	validPrices := 0
	now := time.Now()

	for _, cached := range c.prices {
		if now.Sub(cached.timestamp) <= c.ttl {
			validPrices++
		}
	}

	itemsValid := c.allItems != nil && time.Since(c.itemsTime) <= time.Hour

	ageSeconds := 0
	if !c.itemsTime.IsZero() {
		ageSeconds = int(time.Since(c.itemsTime).Seconds())
	}

	return domain.CacheStats{
		ItemCount:  len(c.allItems),
		IsValid:    itemsValid,
		AgeSeconds: ageSeconds,
	}
}

// Invalidate clears all cached data
func (c *Cache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.prices = make(map[string]*cachedPrice)
	c.allItems = nil
	c.itemsTime = time.Time{}
	c.relics = nil
}

// InvalidatePrice removes a specific price from cache
func (c *Cache) InvalidatePrice(normalizedName string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.prices, normalizedName)
}

// Cleanup removes expired entries from the cache
func (c *Cache) Cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, cached := range c.prices {
		if now.Sub(cached.timestamp) > c.ttl {
			delete(c.prices, key)
		}
	}
}
