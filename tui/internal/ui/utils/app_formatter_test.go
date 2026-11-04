package utils

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

func TestBuildAppTableLabel(t *testing.T) {
	tests := []struct {
		names []string
		want  string
	}{
		{nil, ""},
		{[]string{"Alpha"}, "[Alpha]"},
		{[]string{"Alpha", "Beta"}, "[Alpha] [Beta]"},
		{[]string{"Alpha", "Beta", "Gamma"}, "[Alpha] [Beta] ..."},
	}
	for _, tt := range tests {
		if got := BuildAppTableLabel(tt.names); got != tt.want {
			t.Errorf("BuildAppTableLabel(%v) = %q, want %q", tt.names, got, tt.want)
		}
	}
}

func TestFormatSummaryWithHighlightedBracketsKeepsFullText(t *testing.T) {
	summary := "[Example App] Fix login"
	base := lipgloss.NewStyle().Foreground(styles.ColorText)
	got := FormatSummaryWithHighlightedBracketsGlobal(summary, base)
	plain := lipgloss.NewStyle().Render(got)
	if !strings.Contains(plain, "Fix login") || !strings.Contains(plain, "[Example App]") {
		t.Fatalf("summary content missing after styling: %q", plain)
	}
}

func TestFormatSummaryWithHighlightedBracketsAppliesHighlightBase(t *testing.T) {
	summary := "[Alpha] tail"
	base := lipgloss.NewStyle().Background(styles.ColorHighlight).Foreground(styles.ColorText)
	got := FormatSummaryWithHighlightedBracketsGlobal(summary, base)
	if !strings.Contains(got, "tail") {
		t.Fatalf("tail text missing: %q", got)
	}
}

func TestFormatSummaryWithHighlightedBracketsNoTags(t *testing.T) {
	summary := "Plain summary without tags"
	base := lipgloss.NewStyle().Foreground(styles.ColorText)
	if got := FormatSummaryWithHighlightedBracketsGlobal(summary, base); lipgloss.NewStyle().Render(got) != summary {
		t.Fatalf("got %q, want unchanged summary", got)
	}
}
