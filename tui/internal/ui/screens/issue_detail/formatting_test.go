package issue_detail

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestNormalizeJiraTextStripsNBSPAndMacros(t *testing.T) {
	input := "refundType\u00a0flag {color:#333}value{color} REPS\u00c2 POST"
	got := normalizeJiraText(input)
	want := "refundType flag value REPS POST"
	if got != want {
		t.Fatalf("normalizeJiraText() = %q, want %q", got, want)
	}
}

func TestWordWrapUsesTerminalWidth(t *testing.T) {
	text := "one two three four five six"
	got := wordWrap(text, 10)
	lines := strings.Split(got, "\n")
	if len(lines) < 2 {
		t.Fatalf("expected wrapped lines, got %q", got)
	}
	for _, line := range lines {
		if lipgloss.Width(line) > 10 {
			t.Fatalf("line wider than max width: %q (%d)", line, lipgloss.Width(line))
		}
	}
}

func TestRenderFormattedTextWrapsBeforeStyling(t *testing.T) {
	text := "*User Story*\nAs a user, I want REPS to accept and forward the {{refundType}} flag on the s2s refund flow so downstream systems can process prorated refunds."
	lines := renderFormattedText(text, 40)

	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "Â") {
		t.Fatalf("unexpected mojibake in output: %q", joined)
	}
	if strings.Contains(joined, "{color") {
		t.Fatalf("macro markers leaked into output: %q", joined)
	}

	for _, line := range lines {
		if line == "" {
			continue
		}
		if lipgloss.Width(line) > 42 {
			t.Fatalf("line exceeds max width: %q (%d)", line, lipgloss.Width(line))
		}
	}
}

func TestRenderFormattedTextListContinuationIndent(t *testing.T) {
	text := "* Acceptance Criteria\n* Given a refund request with {{refundType}} set to FULL, when REPS receives the POST /api/v1/return request, then it should forward the flag unchanged."
	lines := renderFormattedText(text, 50)

	var sawWrapped bool
	for i, line := range lines {
		if i == 0 || line == "" {
			continue
		}
		if strings.HasPrefix(strings.TrimLeft(line, " "), "•") || strings.HasPrefix(strings.TrimLeft(line, " "), "▸") {
			continue
		}
		if !strings.HasPrefix(line, "  ") {
			t.Fatalf("continuation line missing indent: %q", line)
		}
		sawWrapped = true
	}
	if !sawWrapped {
		t.Fatalf("expected wrapped list item, got %v", lines)
	}
}

func TestContentMaxWidthRespectsNarrowTerminal(t *testing.T) {
	if got := contentMaxWidth(30, 6); got != 24 {
		t.Fatalf("contentMaxWidth() = %d, want 24", got)
	}
	if got := contentMaxWidth(8, 6); got != 10 {
		t.Fatalf("contentMaxWidth() = %d, want 10", got)
	}
}
