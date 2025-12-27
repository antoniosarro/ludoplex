package parser

import (
	"testing"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

func TestLevenshteinDistance(t *testing.T) {
	tests := []struct {
		s1, s2   string
		expected int
	}{
		{"", "", 0},
		{"abc", "", 3},
		{"", "abc", 3},
		{"abc", "abc", 0},
		{"abc", "abd", 1},
		{"kitten", "sitting", 3},
		{"Prime", "Pr1me", 1},
		{"Blueprint", "B1ueprint", 1},
	}

	for _, tt := range tests {
		t.Run(tt.s1+"_"+tt.s2, func(t *testing.T) {
			got := LevenshteinDistance(tt.s1, tt.s2)
			if got != tt.expected {
				t.Errorf("LevenshteinDistance(%q, %q) = %d, want %d", tt.s1, tt.s2, got, tt.expected)
			}
		})
	}
}

func TestSimilarity(t *testing.T) {
	tests := []struct {
		s1, s2      string
		minExpected float64
	}{
		{"Prime", "Prime", 1.0},
		{"Prime", "Pr1me", 0.8},
		{"Blueprint", "B1ueprint", 0.8},
		{"Neuroptics", "Neurotics", 0.8},
		{"completely different", "xyz", 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.s1+"_"+tt.s2, func(t *testing.T) {
			got := Similarity(tt.s1, tt.s2)
			if got < tt.minExpected {
				t.Errorf("Similarity(%q, %q) = %.2f, want >= %.2f", tt.s1, tt.s2, got, tt.minExpected)
			}
		})
	}
}

func TestFindBestMatch(t *testing.T) {
	candidates := []string{
		"Ash Prime Blueprint",
		"Ash Prime Systems",
		"Ash Prime Chassis",
		"Ash Prime Neuroptics",
		"Ember Prime Blueprint",
	}

	tests := []struct {
		target        string
		minSimilarity float64
		expectedMatch string
		shouldMatch   bool
	}{
		{"Ash Prime Blueprint", 0.8, "Ash Prime Blueprint", true},
		{"Ash Pr1me B1ueprint", 0.7, "Ash Prime Blueprint", true},
		{"Ash Prime Sys tems", 0.7, "Ash Prime Systems", true},
		{"completely wrong", 0.8, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			match, score := FindBestMatch(tt.target, candidates, tt.minSimilarity)
			if tt.shouldMatch {
				if match != tt.expectedMatch {
					t.Errorf("FindBestMatch(%q) = %q, want %q (score: %.2f)", tt.target, match, tt.expectedMatch, score)
				}
			} else {
				if match != "" {
					t.Errorf("FindBestMatch(%q) = %q, want no match", tt.target, match)
				}
			}
		})
	}
}

func TestExtractPrimeName(t *testing.T) {
	tests := []struct {
		text         string
		expectedBase string
		expectedSfx  string
		shouldFind   bool
	}{
		{"Ash Prime Blueprint", "Ash", "Prime Blueprint", true},
		{"Nikana Prime Blade", "Nikana", "Prime Blade", true},
		{"Ember Prime Systems Blueprint", "Ember", "Prime Systems Blueprint", true},
		{"Not a prime item", "", "", false},
		{"Ash Prime", "Ash", "Prime", true},
	}

	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			base, sfx, found := ExtractPrimeName(tt.text)
			if found != tt.shouldFind {
				t.Errorf("ExtractPrimeName(%q) found = %v, want %v", tt.text, found, tt.shouldFind)
			}
			if found && (base != tt.expectedBase || sfx != tt.expectedSfx) {
				t.Errorf("ExtractPrimeName(%q) = (%q, %q), want (%q, %q)", tt.text, base, sfx, tt.expectedBase, tt.expectedSfx)
			}
		})
	}
}

func TestParser_Parse(t *testing.T) {
	parser := New(DefaultConfig())

	tests := []struct {
		name          string
		input         string
		expectedItems []string
	}{
		{
			name:          "single item",
			input:         "Ash Prime Blueprint",
			expectedItems: []string{"Ash Prime Blueprint"},
		},
		{
			name:          "multiple items newline separated",
			input:         "Ash Prime Blueprint\nEmber Prime Systems\nForma Blueprint",
			expectedItems: []string{"Ash Prime Blueprint", "Ember Prime Systems", "Forma Blueprint"},
		},
		{
			name:          "with OCR errors",
			input:         "Ash Pr1me B1ueprint",
			expectedItems: []string{"Ash Prime Blueprint"},
		},
		{
			name:          "with noise lines",
			input:         "Select Your Reward\nAsh Prime Blueprint\nTimer 10",
			expectedItems: []string{"Ash Prime Blueprint"},
		},
		{
			name:          "forma",
			input:         "Forma Blueprint",
			expectedItems: []string{"Forma Blueprint"},
		},
		{
			name:          "weapon parts newline separated",
			input:         "Nikana Prime Blade\nBraton Prime Receiver",
			expectedItems: []string{"Nikana Prime Blade", "Braton Prime Receiver"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := parser.Parse(tt.input)

			if len(items) != len(tt.expectedItems) {
				t.Errorf("Parse() returned %d items, want %d", len(items), len(tt.expectedItems))
				for i, item := range items {
					t.Logf("  Item %d: %s (conf: %.1f%%)", i, item.Name, item.Confidence)
				}
				return
			}

			for i, expected := range tt.expectedItems {
				if items[i].Name != expected {
					t.Errorf("Parse() item %d = %q, want %q", i, items[i].Name, expected)
				}
			}
		})
	}
}

func TestParser_ParseWithBoxes(t *testing.T) {
	parser := New(DefaultConfig())

	// Simulate OCR boxes for "Ash Prime Blueprint" split across multiple boxes
	texts := []domain.DetectedText{
		{Text: "Ash", Confidence: 95, BoundingBox: domain.BoundingBox{X: 100, Y: 200, Width: 50, Height: 20}},
		{Text: "Prime", Confidence: 92, BoundingBox: domain.BoundingBox{X: 160, Y: 200, Width: 70, Height: 20}},
		{Text: "Blueprint", Confidence: 88, BoundingBox: domain.BoundingBox{X: 240, Y: 200, Width: 100, Height: 20}},
		// Second line
		{Text: "Forma", Confidence: 90, BoundingBox: domain.BoundingBox{X: 100, Y: 250, Width: 60, Height: 20}},
		{Text: "Blueprint", Confidence: 85, BoundingBox: domain.BoundingBox{X: 170, Y: 250, Width: 100, Height: 20}},
	}

	items := parser.ParseWithBoxes(texts)

	if len(items) != 2 {
		t.Errorf("ParseWithBoxes() returned %d items, want 2", len(items))
		for i, item := range items {
			t.Logf("  Item %d: %s", i, item.Name)
		}
		return
	}

	expectedNames := []string{"Ash Prime Blueprint", "Forma Blueprint"}
	for i, expected := range expectedNames {
		if items[i].Name != expected {
			t.Errorf("ParseWithBoxes() item %d = %q, want %q", i, items[i].Name, expected)
		}
	}

	// Check bounding box was expanded
	if items[0].BoundingBox.Width < 200 {
		t.Errorf("Expected expanded bounding box width > 200, got %d", items[0].BoundingBox.Width)
	}
}

func TestParser_isNoiseLine(t *testing.T) {
	parser := New(DefaultConfig())

	noiseLines := []string{
		"Select Your Reward",
		"Choose wisely",
		"Timer 10",
		"123456789",
		"Lith A1 Relic",
		"VOID FISSURE",
	}

	for _, line := range noiseLines {
		if !parser.isNoiseLine(line) {
			t.Errorf("Expected %q to be detected as noise", line)
		}
	}

	validLines := []string{
		"Ash Prime Blueprint",
		"Forma Blueprint",
		"Nikana Prime Blade",
	}

	for _, line := range validLines {
		if parser.isNoiseLine(line) {
			t.Errorf("Expected %q to NOT be detected as noise", line)
		}
	}
}

func TestParser_StrictMode(t *testing.T) {
	cfg := DefaultConfig()
	cfg.StrictMode = true
	parser := New(cfg)

	// Exact match should work
	items := parser.Parse("Ash Prime Blueprint")
	if len(items) != 1 {
		t.Errorf("Strict mode: expected 1 item for exact match, got %d", len(items))
	}

	// OCR-corrupted input should NOT match in strict mode
	// (no corrections applied, no fuzzy matching)
	items = parser.Parse("Ash Pr1me B1ueprint")
	if len(items) != 0 {
		t.Errorf("Strict mode: expected 0 items for OCR-corrupted input, got %d", len(items))
		for _, item := range items {
			t.Logf("  Got: %s", item.Name)
		}
	}
}

func TestOCRCorrections(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Pr1me", "Prime"},
		{"B1ueprint", "Blueprint"},
		{"Rece1ver", "Receiver"},
		{"Neurotics", "Neuroptics"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := applyCorrections(tt.input)
			if got != tt.expected {
				t.Errorf("applyCorrections(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestParser_UnknownPrimeExtraction(t *testing.T) {
	// Use strict mode to prevent fuzzy matching to known items
	cfg := DefaultConfig()
	cfg.StrictMode = false
	cfg.MinSimilarity = 0.95 // Very high threshold to avoid fuzzy matches
	parser := New(cfg)

	// Use a name that won't fuzzy match to anything
	items := parser.Parse("Zzzzyx Prime Barrel")

	if len(items) != 1 {
		t.Errorf("Expected 1 item for unknown prime, got %d", len(items))
		return
	}

	if items[0].Name != "Zzzzyx Prime Barrel" {
		t.Errorf("Expected 'Zzzzyx Prime Barrel', got %q", items[0].Name)
	}

	// Confidence should be lower for unverified items
	if items[0].Confidence >= 100 {
		t.Errorf("Expected lower confidence for unknown item, got %.1f", items[0].Confidence)
	}
}

func BenchmarkParser_Parse(b *testing.B) {
	parser := New(DefaultConfig())
	input := "Select Your Reward\nAsh Prime Blueprint\nEmber Prime Systems\nNova Prime Chassis\nForma Blueprint\nTimer 10"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = parser.Parse(input)
	}
}

func BenchmarkLevenshteinDistance(b *testing.B) {
	s1 := "Ash Prime Blueprint"
	s2 := "Ash Pr1me B1ueprint"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = LevenshteinDistance(s1, s2)
	}
}

func BenchmarkFindBestMatch(b *testing.B) {
	parser := New(DefaultConfig())
	target := "Ash Pr1me B1ueprint"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = FindBestMatch(target, parser.knownItems, 0.75)
	}
}
