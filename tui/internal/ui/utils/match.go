package utils

import "strings"

// FuzzyMatch reports whether every rune in pattern appears in text in order (case-insensitive).
func FuzzyMatch(text, pattern string) bool {
	if pattern == "" {
		return true
	}

	textLower := asciiToLower(text)
	patternLower := asciiToLower(pattern)

	textIdx := 0
	patternIdx := 0

	for textIdx < len(textLower) && patternIdx < len(patternLower) {
		if textLower[textIdx] == patternLower[patternIdx] {
			patternIdx++
		}
		textIdx++
	}

	return patternIdx == len(patternLower)
}

// ContainsIgnoreCase reports whether s contains substr (ASCII case-insensitive).
func ContainsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			len(substr) == 0 ||
			indexIgnoreCase(s, substr) >= 0)
}

// FuzzyMatchScore ranks a query against summary and key. Each whitespace-separated
// term contributes when it matches; unmatched terms do not disqualify the issue.
func FuzzyMatchScore(summary, key, query string) int {
	terms := strings.Fields(query)
	if len(terms) == 0 {
		return 0
	}

	score := 0
	for _, term := range terms {
		summaryScore := fuzzyFieldScore(summary, term)
		keyScore := fuzzyFieldScore(key, term) - 100
		best := summaryScore
		if keyScore > best {
			best = keyScore
		}
		if best >= 0 {
			// Matching more query terms is better than matching one very well.
			score += 2000 + best
		}
	}
	if score == 0 {
		return -1
	}
	if ContainsIgnoreCase(summary, query) {
		score += 500
	}
	return score
}

func fuzzyFieldScore(text, pattern string) int {
	if ContainsIgnoreCase(text, pattern) {
		return 1000 + len(pattern)
	}
	// Fuzzy matching is useful for short, slightly incomplete terms, but a
	// match must stay inside one word. Otherwise a query such as "sasl" can
	// match unrelated characters scattered across an entire summary.
	if !fuzzyMatchWithinWord(text, pattern) {
		return -1
	}
	return 100 - fuzzyGap(text, pattern)
}

func fuzzyMatchWithinWord(text, pattern string) bool {
	for _, word := range strings.FieldsFunc(text, func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'))
	}) {
		if FuzzyMatch(word, pattern) {
			return true
		}
	}
	return false
}

func fuzzyGap(text, pattern string) int {
	textLower := asciiToLower(text)
	patternLower := asciiToLower(pattern)
	start, last := -1, -1
	for _, want := range patternLower {
		idx := strings.IndexRune(textLower[last+1:], want)
		if idx < 0 {
			return len(text)
		}
		idx += last + 1
		if start < 0 {
			start = idx
		}
		last = idx
	}
	return (last - start + 1) - len([]rune(patternLower))
}

func indexIgnoreCase(s, substr string) int {
	sLower := asciiToLower(s)
	substrLower := asciiToLower(substr)
	for i := 0; i <= len(sLower)-len(substrLower); i++ {
		if sLower[i:i+len(substrLower)] == substrLower {
			return i
		}
	}
	return -1
}

func asciiToLower(s string) string {
	result := make([]rune, len(s))
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			result[i] = r + 32
		} else {
			result[i] = r
		}
	}
	return string(result)
}
