package utils

import "testing"

func TestFuzzyMatch(t *testing.T) {
	if !FuzzyMatch("hello world", "hld") {
		t.Fatal("expected fuzzy match")
	}
	if FuzzyMatch("hello", "xyz") {
		t.Fatal("expected no match")
	}
}

func TestContainsIgnoreCase(t *testing.T) {
	if !ContainsIgnoreCase("Hello", "ell") {
		t.Fatal("expected contains")
	}
}

func TestFuzzyMatchScoreRanksMoreTermsAndPrefersSummary(t *testing.T) {
	if FuzzyMatchScore("Payment retry flow", "PROJ-1", "payment retry") <=
		FuzzyMatchScore("Payment processing", "PROJ-2", "payment retry") {
		t.Fatal("expected complete summary match to rank higher")
	}
	if FuzzyMatchScore("Payment flow", "PROJ-3", "payment retry") <= 0 {
		t.Fatal("expected partial term match to remain visible")
	}
	if FuzzyMatchScore("Unrelated", "PROJ-4", "payment retry") >= 0 {
		t.Fatal("expected unrelated issue not to match")
	}
}
