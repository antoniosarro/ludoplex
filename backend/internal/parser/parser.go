package parser

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/antoniosarro/ludoplex/internal/domain"
)

// Config holds parser configuration
type Config struct {
	MinConfidence float64  // Minimum OCR confidence to consider
	MinSimilarity float64  // Minimum similarity for fuzzy matching
	KnownItems    []string // Additional known item names
	StrictMode    bool     // Only return exact matches (no fuzzy, no OCR corrections)
}

// DefaultConfig returns sensible defaults
func DefaultConfig() Config {
	return Config{
		MinConfidence: 30.0,
		MinSimilarity: 0.70, // Lowered for better OCR error tolerance
		KnownItems:    nil,
		StrictMode:    false,
	}
}

// Parser implements the ItemParser interface
type Parser struct {
	config     Config
	knownItems []string
}

// New creates a new parser with the given configuration
func New(cfg Config) *Parser {
	// Build combined known items list
	items := make([]string, 0, 1000)

	// Add frame primes with their parts
	for _, frame := range KnownPrimeFrames {
		items = append(items,
			frame+" Prime Blueprint",
			frame+" Prime Systems Blueprint",
			frame+" Prime Chassis Blueprint",
			frame+" Prime Neuroptics Blueprint",
			frame+" Prime Systems",
			frame+" Prime Chassis",
			frame+" Prime Neuroptics",
		)
	}

	// Add weapon primes with common parts
	for _, weapon := range KnownPrimeWeapons {
		items = append(items,
			weapon+" Prime Blueprint",
			weapon+" Prime Barrel",
			weapon+" Prime Stock",
			weapon+" Prime Receiver",
			weapon+" Prime Blade",
			weapon+" Prime Handle",
			weapon+" Prime Grip",
			weapon+" Prime String",
			weapon+" Prime Lower Limb",
			weapon+" Prime Upper Limb",
			weapon+" Prime Disc",
			weapon+" Prime Head",
			weapon+" Prime Ornament",
			weapon+" Prime Band",
			weapon+" Prime Stars",
			weapon+" Prime Pouch",
			weapon+" Prime Link",
			weapon+" Prime Gauntlet",
			weapon+" Prime Chain",
		)
	}

	// Add special items
	items = append(items, SpecialItems...)

	// Add user-provided items
	items = append(items, cfg.KnownItems...)

	return &Parser{
		config:     cfg,
		knownItems: items,
	}
}

// Parse extracts item names from raw OCR text
func (p *Parser) Parse(rawText string) []domain.ParsedItem {
	// Clean and split text into candidate lines/segments
	candidates := p.preprocessText(rawText)

	var items []domain.ParsedItem
	seen := make(map[string]bool)

	for _, candidate := range candidates {
		if item, ok := p.parseLine(candidate); ok {
			// Deduplicate
			key := strings.ToLower(item.Name)
			if !seen[key] {
				seen[key] = true
				items = append(items, item)
			}
		}
	}

	return items
}

// ParseWithBoxes extracts items using bounding box information
func (p *Parser) ParseWithBoxes(texts []domain.DetectedText) []domain.ParsedItem {
	var items []domain.ParsedItem
	seen := make(map[string]bool)

	// Group nearby text boxes into lines based on Y coordinate
	lines := p.groupIntoLines(texts)

	for _, lineTexts := range lines {
		// Combine text from boxes on the same line
		var lineBuilder strings.Builder
		for i, dt := range lineTexts {
			if i > 0 {
				lineBuilder.WriteRune(' ')
			}
			lineBuilder.WriteString(dt.Text)
		}

		lineText := lineBuilder.String()
		if item, ok := p.parseLine(lineText); ok {
			key := strings.ToLower(item.Name)
			if !seen[key] {
				seen[key] = true

				// Use bounding box from first text in line
				if len(lineTexts) > 0 {
					item.BoundingBox = lineTexts[0].BoundingBox
					// Expand to cover all boxes in line
					for _, dt := range lineTexts[1:] {
						item.BoundingBox = expandBox(item.BoundingBox, dt.BoundingBox)
					}
				}

				items = append(items, item)
			}
		}
	}

	return items
}

// preprocessText cleans OCR text and splits into candidate item strings
func (p *Parser) preprocessText(text string) []string {
	// Apply OCR corrections only if not in strict mode
	if !p.config.StrictMode {
		text = applyCorrections(text)
	}

	// Split into lines first
	rawLines := strings.Split(text, "\n")

	var candidates []string
	for _, line := range rawLines {
		// Normalize whitespace within the line
		line = normalizeWhitespace(line)
		line = strings.TrimSpace(line)

		if len(line) < 3 {
			continue
		}

		// Strip unwanted characters
		line = stripChars(line)

		// Try to split line by known item patterns
		// This handles cases where multiple items are on one line
		splitItems := p.splitByItemPatterns(line)
		for _, item := range splitItems {
			item = strings.TrimSpace(item)
			if len(item) < 3 {
				continue
			}
			if p.isNoiseLine(item) {
				continue
			}
			candidates = append(candidates, item)
		}
	}

	return candidates
}

// splitByItemPatterns splits a line that may contain multiple items
func (p *Parser) splitByItemPatterns(line string) []string {
	// Common patterns that indicate item boundaries
	// Items typically end with: Blueprint, Systems, Chassis, Neuroptics, Barrel, Stock, etc.
	suffixPattern := regexp.MustCompile(`(?i)(Blueprint|Systems|Chassis|Neuroptics|Barrel|Stock|Receiver|Blade|Handle|Grip|String|Limb|Disc|Head|Ornament|Band|Stars|Pouch|Link|Gauntlet|Chain|Harness|Wings|Carapace|Cerebrum)\s+`)

	// Try to split by suffix patterns
	parts := suffixPattern.Split(line, -1)
	matches := suffixPattern.FindAllString(line, -1)

	if len(matches) == 0 {
		// No patterns found, return the whole line
		return []string{line}
	}

	// Reconstruct items by combining parts with their suffixes
	var items []string
	for i := 0; i < len(parts)-1; i++ {
		if i < len(matches) {
			item := strings.TrimSpace(parts[i]) + " " + strings.TrimSpace(matches[i])
			item = strings.TrimSpace(item)
			if len(item) > 3 {
				items = append(items, item)
			}
		}
	}

	// Handle the last part if it looks like an item
	lastPart := strings.TrimSpace(parts[len(parts)-1])
	if len(lastPart) > 3 && !p.isNoiseLine(lastPart) {
		// Check if it might be a complete item (e.g., "Forma Blueprint" at the end)
		for _, suffix := range PrimePartSuffixes {
			if strings.HasSuffix(strings.ToLower(lastPart), strings.ToLower(suffix)) {
				items = append(items, lastPart)
				break
			}
		}
	}

	if len(items) == 0 {
		return []string{line}
	}

	return items
}

// parseLine attempts to extract an item from a single line of text
func (p *Parser) parseLine(line string) (domain.ParsedItem, bool) {
	line = strings.TrimSpace(line)
	if len(line) < 3 {
		return domain.ParsedItem{}, false
	}

	// Try exact match first (case-insensitive)
	for _, known := range p.knownItems {
		if strings.EqualFold(line, known) {
			return domain.ParsedItem{
				Name:       known,
				RawText:    line,
				Confidence: 100.0,
			}, true
		}
	}

	// In strict mode, only exact matches are allowed
	if p.config.StrictMode {
		return domain.ParsedItem{}, false
	}

	// Try fuzzy match against known items
	if match, score := FindBestMatch(line, p.knownItems, p.config.MinSimilarity); match != "" {
		return domain.ParsedItem{
			Name:       match,
			RawText:    line,
			Confidence: score * 100,
		}, true
	}

	// Check for special items with fuzzy matching
	for _, special := range SpecialItems {
		sim := Similarity(line, special)
		if sim >= p.config.MinSimilarity {
			return domain.ParsedItem{
				Name:       special,
				RawText:    line,
				Confidence: sim * 100,
			}, true
		}
	}

	// Try to extract prime pattern even if not in known list
	if baseName, suffix, found := ExtractPrimeName(line); found {
		if p.isValidBaseName(baseName) {
			fullName := baseName + " " + suffix
			return domain.ParsedItem{
				Name:       fullName,
				RawText:    line,
				Confidence: 60.0,
			}, true
		}
	}

	return domain.ParsedItem{}, false
}

// groupIntoLines groups text boxes by Y coordinate
func (p *Parser) groupIntoLines(texts []domain.DetectedText) [][]domain.DetectedText {
	if len(texts) == 0 {
		return nil
	}

	sorted := make([]domain.DetectedText, len(texts))
	copy(sorted, texts)
	sortByY(sorted)

	const yThreshold = 20

	var lines [][]domain.DetectedText
	var currentLine []domain.DetectedText
	var currentY int

	for _, dt := range sorted {
		if len(currentLine) == 0 {
			currentLine = append(currentLine, dt)
			currentY = dt.BoundingBox.Y
		} else if abs(dt.BoundingBox.Y-currentY) <= yThreshold {
			currentLine = append(currentLine, dt)
		} else {
			lines = append(lines, currentLine)
			currentLine = []domain.DetectedText{dt}
			currentY = dt.BoundingBox.Y
		}
	}

	if len(currentLine) > 0 {
		lines = append(lines, currentLine)
	}

	for i := range lines {
		sortByX(lines[i])
	}

	return lines
}

// isNoiseLine checks if a line is likely OCR noise
func (p *Parser) isNoiseLine(line string) bool {
	if len(line) < 4 {
		return true
	}

	lower := strings.ToLower(line)

	// If it contains "Prime", it's probably an item
	if strings.Contains(lower, "prime") {
		return false
	}

	// If it contains "Forma", it's probably an item
	if strings.Contains(lower, "forma") {
		return false
	}

	// If it contains known suffixes, it's probably an item
	itemSuffixes := []string{"blueprint", "systems", "chassis", "neuroptics", "barrel", "stock", "receiver", "blade", "handle", "grip"}
	for _, suffix := range itemSuffixes {
		if strings.Contains(lower, suffix) {
			return false
		}
	}

	// Check if it's all digits (or mostly digits)
	digitCount := 0
	letterCount := 0
	for _, r := range line {
		if unicode.IsDigit(r) {
			digitCount++
		}
		if unicode.IsLetter(r) {
			letterCount++
		}
	}

	if letterCount == 0 {
		return true
	}

	if digitCount > letterCount {
		return true
	}

	// Common noise patterns
	noisePatterns := []string{
		"select", "reward", "choose", "player", "timer",
		"void", "fissure", "relic", "era", "lith", "meso", "neo", "axi",
		"intact", "exceptional", "flawless", "radiant",
	}

	for _, pattern := range noisePatterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}

	return false
}

// isValidBaseName checks if a base name looks like a valid Warframe item
func (p *Parser) isValidBaseName(name string) bool {
	name = strings.TrimSpace(name)

	hasLetter := false
	for _, r := range name {
		if unicode.IsLetter(r) {
			hasLetter = true
			break
		}
	}
	if !hasLetter {
		return false
	}

	if len(name) < 2 || len(name) > 30 {
		return false
	}

	runes := []rune(name)
	if !unicode.IsLetter(runes[0]) {
		return false
	}

	return true
}

// Helper functions

func applyCorrections(text string) string {
	for wrong, correct := range OCRCorrections {
		text = strings.ReplaceAll(text, wrong, correct)
	}
	return text
}

func normalizeWhitespace(text string) string {
	re := regexp.MustCompile(`[ \t]+`)
	return re.ReplaceAllString(text, " ")
}

func stripChars(text string) string {
	for _, c := range StripChars {
		text = strings.ReplaceAll(text, string(c), "")
	}
	return text
}

func expandBox(a, b domain.BoundingBox) domain.BoundingBox {
	minX := min(a.X, b.X)
	minY := min(a.Y, b.Y)
	maxX := max(a.X+a.Width, b.X+b.Width)
	maxY := max(a.Y+a.Height, b.Y+b.Height)

	return domain.BoundingBox{
		X:      minX,
		Y:      minY,
		Width:  maxX - minX,
		Height: maxY - minY,
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sortByX(texts []domain.DetectedText) {
	for i := 0; i < len(texts)-1; i++ {
		for j := i + 1; j < len(texts); j++ {
			if texts[j].BoundingBox.X < texts[i].BoundingBox.X {
				texts[i], texts[j] = texts[j], texts[i]
			}
		}
	}
}

func sortByY(texts []domain.DetectedText) {
	for i := 0; i < len(texts)-1; i++ {
		for j := i + 1; j < len(texts); j++ {
			if texts[j].BoundingBox.Y < texts[i].BoundingBox.Y {
				texts[i], texts[j] = texts[j], texts[i]
			}
		}
	}
}
