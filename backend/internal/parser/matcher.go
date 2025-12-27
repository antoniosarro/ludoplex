package parser

import (
	"strings"
	"unicode"
)

// LevenshteinDistance calculates the edit distance between two strings
func LevenshteinDistance(s1, s2 string) int {
	s1 = strings.ToLower(s1)
	s2 = strings.ToLower(s2)

	if len(s1) == 0 {
		return len(s2)
	}
	if len(s2) == 0 {
		return len(s1)
	}

	r1 := []rune(s1)
	r2 := []rune(s2)

	// Create matrix
	d := make([][]int, len(r1)+1)
	for i := range d {
		d[i] = make([]int, len(r2)+1)
	}

	// Initialize first column
	for i := 0; i <= len(r1); i++ {
		d[i][0] = i
	}

	// Initialize first row
	for j := 0; j <= len(r2); j++ {
		d[0][j] = j
	}

	// Fill in the rest
	for i := 1; i <= len(r1); i++ {
		for j := 1; j <= len(r2); j++ {
			cost := 0
			if r1[i-1] != r2[j-1] {
				cost = 1
			}

			d[i][j] = min(
				d[i-1][j]+1,      // deletion
				d[i][j-1]+1,      // insertion
				d[i-1][j-1]+cost, // substitution
			)
		}
	}

	return d[len(r1)][len(r2)]
}

// Similarity returns a score between 0 and 1 indicating string similarity
func Similarity(s1, s2 string) float64 {
	if s1 == s2 {
		return 1.0
	}

	maxLen := max(len(s1), len(s2))
	if maxLen == 0 {
		return 1.0
	}

	distance := LevenshteinDistance(s1, s2)
	return 1.0 - float64(distance)/float64(maxLen)
}

// FindBestMatch finds the best matching string from candidates
// Returns the match and its similarity score
func FindBestMatch(target string, candidates []string, minSimilarity float64) (string, float64) {
	var bestMatch string
	var bestScore float64

	target = normalizeForMatching(target)

	for _, candidate := range candidates {
		normalized := normalizeForMatching(candidate)
		score := Similarity(target, normalized)

		if score > bestScore && score >= minSimilarity {
			bestScore = score
			bestMatch = candidate
		}
	}

	return bestMatch, bestScore
}

// normalizeForMatching prepares a string for comparison
func normalizeForMatching(s string) string {
	s = strings.ToLower(s)
	s = strings.TrimSpace(s)

	// Remove multiple spaces
	var result strings.Builder
	prevSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !prevSpace {
				result.WriteRune(' ')
				prevSpace = true
			}
		} else {
			result.WriteRune(r)
			prevSpace = false
		}
	}

	return result.String()
}

// ContainsWord checks if a string contains a word (not just substring)
func ContainsWord(s, word string) bool {
	s = strings.ToLower(s)
	word = strings.ToLower(word)

	// Check for exact match
	if s == word {
		return true
	}

	// Check with word boundaries
	words := strings.Fields(s)
	for _, w := range words {
		if w == word {
			return true
		}
	}

	return false
}

// ExtractPrimeName attempts to extract a prime item name from text
func ExtractPrimeName(text string) (baseName string, suffix string, found bool) {
	text = strings.TrimSpace(text)

	// Try each suffix from longest to shortest (sorted in patterns.go)
	for _, sfx := range PrimePartSuffixes {
		if strings.HasSuffix(strings.ToLower(text), strings.ToLower(sfx)) {
			baseName = strings.TrimSpace(text[:len(text)-len(sfx)])
			return baseName, sfx, true
		}
	}

	// Check if it just ends with "Prime"
	if strings.HasSuffix(strings.ToLower(text), "prime") {
		baseName = strings.TrimSpace(text[:len(text)-5])
		return baseName, "Prime", true
	}

	return "", "", false
}
