package market

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

// Mock API responses

func mockPricesResponse() []PriceEntry {
	return []PriceEntry{
		{Name: "Ash Prime Blueprint", YesterdayVol: "15", TodayVol: "20", CustomAvg: "45.5"},
		{Name: "Ash Prime Systems", YesterdayVol: "10", TodayVol: "12", CustomAvg: "25.0"},
		{Name: "Ember Prime Blueprint", YesterdayVol: "8", TodayVol: "10", CustomAvg: "30.0"},
		{Name: "Forma Blueprint", YesterdayVol: "100", TodayVol: "120", CustomAvg: "11.67"},
		{Name: "Nikana Prime Blade", YesterdayVol: "5", TodayVol: "8", CustomAvg: "15.0"},
	}
}

func mockFilteredItemsResponse() FilteredItems {
	return FilteredItems{
		Eqmt: map[string]EquipmentItem{
			"Ash Prime": {
				ItemType: "Warframes",
				Parts: map[string]PartItem{
					"Ash Prime Blueprint":  {Ducats: 45},
					"Ash Prime Systems":    {Ducats: 45},
					"Ash Prime Chassis":    {Ducats: 15},
					"Ash Prime Neuroptics": {Ducats: 15},
				},
			},
			"Ember Prime": {
				ItemType: "Warframes",
				Parts: map[string]PartItem{
					"Ember Prime Blueprint": {Ducats: 45},
				},
			},
			"Nikana Prime": {
				ItemType: "Melee",
				Parts: map[string]PartItem{
					"Nikana Prime Blade":     {Ducats: 15},
					"Nikana Prime Blueprint": {Ducats: 45},
				},
			},
		},
		IgnoredItems: map[string]interface{}{
			"Forma Blueprint": nil,
		},
		Relics: Relics{
			Lith: map[string]Relic{
				"A1": {
					Common1:   "Forma Blueprint",
					Common2:   "Ash Prime Chassis",
					Common3:   "Ember Prime Blueprint",
					Uncommon1: "Ash Prime Systems",
					Uncommon2: "Nikana Prime Blade",
					Rare1:     "Ash Prime Blueprint",
				},
			},
		},
	}
}

func setupMockServer(t *testing.T, handlers map[string]http.HandlerFunc) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if handler, ok := handlers[r.URL.Path]; ok {
			handler(w, r)
			return
		}
		t.Logf("Unhandled path: %s", r.URL.Path)
		http.NotFound(w, r)
	}))
}

func TestClient_New(t *testing.T) {
	client := New(DefaultConfig())

	if client == nil {
		t.Fatal("Expected non-nil client")
	}

	if client.config.PricesURL != defaultPricesURL {
		t.Errorf("Expected prices URL %s, got %s", defaultPricesURL, client.config.PricesURL)
	}
}

func TestClient_GetPrice(t *testing.T) {
	handlers := map[string]http.HandlerFunc{
		"/prices": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mockPricesResponse())
		},
		"/filtered_items": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mockFilteredItemsResponse())
		},
	}

	server := setupMockServer(t, handlers)
	defer server.Close()

	cfg := DefaultConfig()
	cfg.PricesURL = server.URL + "/prices"
	cfg.FilteredItemsURL = server.URL + "/filtered_items"
	client := New(cfg)

	ctx := context.Background()

	// Test getting a price
	price, err := client.GetPrice(ctx, "Ash Prime Blueprint")
	if err != nil {
		t.Fatalf("GetPrice failed: %v", err)
	}

	if price == nil {
		t.Fatal("Expected non-nil price")
	}

	if price.Platinum != 45.5 {
		t.Errorf("Expected platinum 45.5, got %.2f", price.Platinum)
	}

	if price.Ducats != 45 {
		t.Errorf("Expected ducats 45, got %d", price.Ducats)
	}

	if price.VolumeToday != 20 {
		t.Errorf("Expected today volume 20, got %d", price.VolumeToday)
	}

	if price.Volume48h != 35 {
		t.Errorf("Expected 48h volume 35, got %d", price.Volume48h)
	}

	t.Logf("Price: %.2f plat, %d ducats, volume today: %d, 48h: %d",
		price.Platinum, price.Ducats, price.VolumeToday, price.Volume48h)
}

func TestClient_GetPrice_CaseInsensitive(t *testing.T) {
	handlers := map[string]http.HandlerFunc{
		"/prices": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mockPricesResponse())
		},
		"/filtered_items": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mockFilteredItemsResponse())
		},
	}

	server := setupMockServer(t, handlers)
	defer server.Close()

	cfg := DefaultConfig()
	cfg.PricesURL = server.URL + "/prices"
	cfg.FilteredItemsURL = server.URL + "/filtered_items"
	client := New(cfg)

	ctx := context.Background()

	// Test case insensitive lookup
	testCases := []string{
		"ash prime blueprint",
		"ASH PRIME BLUEPRINT",
		"Ash Prime Blueprint",
		"  Ash  Prime  Blueprint  ",
	}

	for _, name := range testCases {
		price, err := client.GetPrice(ctx, name)
		if err != nil {
			t.Errorf("GetPrice(%q) failed: %v", name, err)
			continue
		}
		if price.Platinum != 45.5 {
			t.Errorf("GetPrice(%q) returned wrong price: %.2f", name, price.Platinum)
		}
	}
}

func TestClient_GetPrice_Cached(t *testing.T) {
	callCount := 0
	handlers := map[string]http.HandlerFunc{
		"/prices": func(w http.ResponseWriter, r *http.Request) {
			callCount++
			json.NewEncoder(w).Encode(mockPricesResponse())
		},
		"/filtered_items": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mockFilteredItemsResponse())
		},
	}

	server := setupMockServer(t, handlers)
	defer server.Close()

	cfg := DefaultConfig()
	cfg.PricesURL = server.URL + "/prices"
	cfg.FilteredItemsURL = server.URL + "/filtered_items"
	cfg.CacheTTL = time.Minute
	client := New(cfg)

	ctx := context.Background()

	// First call
	_, err := client.GetPrice(ctx, "Ash Prime Blueprint")
	if err != nil {
		t.Fatalf("First GetPrice failed: %v", err)
	}

	// Second call should use cache
	_, err = client.GetPrice(ctx, "Ash Prime Blueprint")
	if err != nil {
		t.Fatalf("Second GetPrice failed: %v", err)
	}

	// Third call for different item should still use cache
	_, err = client.GetPrice(ctx, "Ember Prime Blueprint")
	if err != nil {
		t.Fatalf("Third GetPrice failed: %v", err)
	}

	if callCount != 1 {
		t.Errorf("Expected 1 API call (cached), got %d", callCount)
	}
}

func TestClient_GetPrice_NotFound(t *testing.T) {
	handlers := map[string]http.HandlerFunc{
		"/prices": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mockPricesResponse())
		},
		"/filtered_items": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mockFilteredItemsResponse())
		},
	}

	server := setupMockServer(t, handlers)
	defer server.Close()

	cfg := DefaultConfig()
	cfg.PricesURL = server.URL + "/prices"
	cfg.FilteredItemsURL = server.URL + "/filtered_items"
	client := New(cfg)

	ctx := context.Background()
	_, err := client.GetPrice(ctx, "Nonexistent Item XYZ")

	if err != domain.ErrItemNotFound {
		t.Errorf("Expected ErrItemNotFound, got %v", err)
	}
}

func TestClient_SearchItems(t *testing.T) {
	handlers := map[string]http.HandlerFunc{
		"/prices": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mockPricesResponse())
		},
		"/filtered_items": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mockFilteredItemsResponse())
		},
	}

	server := setupMockServer(t, handlers)
	defer server.Close()

	cfg := DefaultConfig()
	cfg.PricesURL = server.URL + "/prices"
	cfg.FilteredItemsURL = server.URL + "/filtered_items"
	client := New(cfg)

	ctx := context.Background()

	// Search for "ash"
	results, err := client.SearchItems(ctx, "ash")
	if err != nil {
		t.Fatalf("SearchItems failed: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results for 'ash', got %d", len(results))
		for _, r := range results {
			t.Logf("  - %s", r.Name)
		}
	}

	// Search for "prime"
	results, err = client.SearchItems(ctx, "prime")
	if err != nil {
		t.Fatalf("SearchItems failed: %v", err)
	}

	if len(results) != 4 {
		t.Errorf("Expected 4 results for 'prime', got %d", len(results))
	}

	// Search for "forma"
	results, err = client.SearchItems(ctx, "forma")
	if err != nil {
		t.Fatalf("SearchItems failed: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result for 'forma', got %d", len(results))
	}
}

func TestClient_RefreshCache(t *testing.T) {
	handlers := map[string]http.HandlerFunc{
		"/prices": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mockPricesResponse())
		},
		"/filtered_items": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mockFilteredItemsResponse())
		},
	}

	server := setupMockServer(t, handlers)
	defer server.Close()

	cfg := DefaultConfig()
	cfg.PricesURL = server.URL + "/prices"
	cfg.FilteredItemsURL = server.URL + "/filtered_items"
	client := New(cfg)

	ctx := context.Background()

	// Initially cache is empty
	stats := client.GetCacheStats()
	if stats.ItemCount != 0 {
		t.Errorf("Expected empty cache, got %d items", stats.ItemCount)
	}

	// Refresh cache
	err := client.RefreshCache(ctx)
	if err != nil {
		t.Fatalf("RefreshCache failed: %v", err)
	}

	// Now cache should have items
	stats = client.GetCacheStats()
	if stats.ItemCount != 5 {
		t.Errorf("Expected 5 items in cache, got %d", stats.ItemCount)
	}

	if !stats.IsValid {
		t.Error("Expected cache to be valid")
	}

	// Check relics were cached
	relics, found := client.GetRelics()
	if !found {
		t.Error("Expected relics to be cached")
	}

	if relics != nil && len(relics.Lith) != 1 {
		t.Errorf("Expected 1 Lith relic, got %d", len(relics.Lith))
	}
}

func TestClient_GetPrice_ServerError(t *testing.T) {
	handlers := map[string]http.HandlerFunc{
		"/prices": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		},
	}

	server := setupMockServer(t, handlers)
	defer server.Close()

	cfg := DefaultConfig()
	cfg.PricesURL = server.URL + "/prices"
	cfg.FilteredItemsURL = server.URL + "/filtered_items"
	client := New(cfg)

	ctx := context.Background()
	_, err := client.GetPrice(ctx, "Ash Prime Blueprint")

	if err == nil {
		t.Error("Expected error for server error response")
	}
}

func TestClient_GetPrice_ContextCanceled(t *testing.T) {
	handlers := map[string]http.HandlerFunc{
		"/prices": func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(100 * time.Millisecond)
			json.NewEncoder(w).Encode(mockPricesResponse())
		},
	}
	server := setupMockServer(t, handlers)
	defer server.Close()

	cfg := DefaultConfig()
	cfg.PricesURL = server.URL + "/prices"
	cfg.FilteredItemsURL = server.URL + "/filtered_items"
	client := New(cfg)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := client.GetPrice(ctx, "Ash Prime Blueprint")

	if err == nil {
		t.Error("Expected error for canceled context")
	}
}

func TestNormalizeItemName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Ash Prime Blueprint", "ash prime blueprint"},
		{"  Forma  Blueprint  ", "forma blueprint"},
		{"NIKANA PRIME BLADE", "nikana prime blade"},
		{"Nami Skyla Prime Blade", "nami skyla prime blade"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := normalizeItemName(tt.input)
			if got != tt.expected {
				t.Errorf("normalizeItemName(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestParseFloat(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"45.5", 45.5},
		{"100", 100.0},
		{"0", 0.0},
		{"", 0.0},
		{"invalid", 0.0},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := parseFloat(tt.input)
			if got != tt.expected {
				t.Errorf("parseFloat(%q) = %f, want %f", tt.input, got, tt.expected)
			}
		})
	}
}

func TestParseInt(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"45", 45},
		{"100", 100},
		{"0", 0},
		{"", 0},
		{"invalid", 0},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := parseInt(tt.input)
			if got != tt.expected {
				t.Errorf("parseInt(%q) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func TestCache_TTL(t *testing.T) {
	cache := NewCache(50 * time.Millisecond)
	price := &domain.MarketPrice{
		Platinum:    50.0,
		LastUpdated: time.Now(),
	}

	cache.SetPrice("test item", price)

	// Should be found immediately
	_, found := cache.GetPrice("test item")
	if !found {
		t.Error("Expected to find cached price immediately")
	}

	// Wait for TTL to expire
	time.Sleep(60 * time.Millisecond)

	// Should not be found after TTL
	_, found = cache.GetPrice("test item")
	if found {
		t.Error("Expected cache entry to expire after TTL")
	}
}

func TestCache_Invalidate(t *testing.T) {
	cache := NewCache(time.Minute)
	price := &domain.MarketPrice{Platinum: 50.0}
	cache.SetPrice("test item", price)
	cache.SetAllItems([]domain.MarketItem{{Name: "Test"}})
	cache.SetRelics(&Relics{})

	// Verify data exists
	_, found := cache.GetPrice("test item")
	if !found {
		t.Error("Expected to find cached price")
	}

	items, found := cache.GetAllItems()
	if !found || len(items) != 1 {
		t.Error("Expected to find cached items")
	}

	_, found = cache.GetRelics()
	if !found {
		t.Error("Expected to find cached relics")
	}

	// Invalidate
	cache.Invalidate()

	// Verify data is gone
	_, found = cache.GetPrice("test item")
	if found {
		t.Error("Expected cache to be invalidated")
	}

	_, found = cache.GetAllItems()
	if found {
		t.Error("Expected items cache to be invalidated")
	}

	_, found = cache.GetRelics()
	if found {
		t.Error("Expected relics cache to be invalidated")
	}
}

func BenchmarkClient_GetPrice_Cached(b *testing.B) {
	cfg := DefaultConfig()
	cfg.CacheTTL = time.Hour
	client := New(cfg)
	// Pre-populate cache
	client.cache.SetPrice("ash prime blueprint", &domain.MarketPrice{
		Platinum:    50.0,
		LastUpdated: time.Now(),
	})
	client.cache.SetAllItems([]domain.MarketItem{{Name: "Ash Prime Blueprint"}})

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = client.GetPrice(ctx, "Ash Prime Blueprint")
	}
}

func BenchmarkNormalizeItemName(b *testing.B) {
	name := "Ash Prime Systems Blueprint"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = normalizeItemName(name)
	}
}
