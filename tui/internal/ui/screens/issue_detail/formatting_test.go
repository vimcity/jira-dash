package issue_detail

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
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

func TestWordWrapHardBreaksLongWords(t *testing.T) {
	longWord := "https://example.com/account/12345/processAccountClosure"
	got := wordWrap(longWord, 30)
	lines := strings.Split(got, "\n")
	if len(lines) < 2 {
		t.Fatalf("expected hard-broken lines, got %d: %q", len(lines), got)
	}
	for _, line := range lines {
		if lipgloss.Width(line) > 30 {
			t.Fatalf("line exceeds max width: %q (%d)", line, lipgloss.Width(line))
		}
	}
}

func TestRenderFormattedTextCodeBlockWithLanguage(t *testing.T) {
	text := "Before\n{code:java}\nString x = \"hello\";\n{code}\nAfter"
	lines := renderFormattedText(text, 60)
	joined := strings.Join(lines, "\n")
	// The code block markers should not appear in output
	if strings.Contains(joined, "{code") {
		t.Fatalf("code block markers leaked: %q", joined)
	}
	// The code content should be rendered
	if !strings.Contains(joined, "String x") {
		t.Fatalf("code content missing: %q", joined)
	}
	// "After" should appear after the code block
	if !strings.Contains(joined, "After") {
		t.Fatalf("text after code block missing: %q", joined)
	}
}

func TestRenderFormattedTextUnderlineConvertedToBold(t *testing.T) {
	text := "+Expected Result:+\nThe cancel closure action is blocked."
	lines := renderFormattedText(text, 60)
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "+Expected") {
		t.Fatalf("underline markers leaked: %q", joined)
	}
	if !strings.Contains(joined, "Expected Result") {
		t.Fatalf("expected result text missing: %q", joined)
	}
}

func TestRenderFormattedTextCodeMacrosBesideContentDoNotConsumeFollowingText(t *testing.T) {
	text := "{code:json}{\"errorCode\":\"bad request\"}{code}\n\nNext paragraph\n* normal list item"
	lines := renderFormattedText(text, 60)
	joined := strings.Join(lines, "\n")

	if strings.Contains(joined, "{code") {
		t.Fatalf("code markers leaked: %q", joined)
	}
	if strings.Contains(joined, "│   Next paragraph") || strings.Contains(joined, "│   • normal list item") {
		t.Fatalf("content after code block remained styled as code: %q", joined)
	}
	if !strings.Contains(joined, "Next paragraph") || !strings.Contains(joined, "• normal list item") {
		t.Fatalf("content after code block missing: %q", joined)
	}
}

func TestRenderFormattedTextCodeBlockDoesNotCreateLargeBlankGap(t *testing.T) {
	text := "Additional Info:\n\n{noformat}\n{\"errorCode\":\"bad request\"}\n{noformat}\n\nURL: https://example.com"
	lines := renderFormattedText(text, 60)

	blankCount := 0
	for _, line := range lines {
		if line == "" {
			blankCount++
			if blankCount > 1 {
				t.Fatalf("consecutive blank lines around code block: %q", lines)
			}
		} else {
			blankCount = 0
		}
	}
}

func TestRenderFormattedTextHardWrapsLongCodeTokens(t *testing.T) {
	longToken := `{"errorCode":"CMT.Family_owner_is_scheduled_for_closure"}`
	wrapped := wrapCodeLine(longToken, 18)
	if strings.Join(wrapped, "") != longToken {
		t.Fatalf("hard-wrapped code lost content: %q", wrapped)
	}
	for _, part := range wrapped {
		if runewidth.StringWidth(part) > 18 {
			t.Fatalf("wrapped code segment exceeds width: %q (%d)", part, runewidth.StringWidth(part))
		}
	}

	lines := renderFormattedText("{noformat}\n"+longToken+"\n{noformat}", 24)
	for _, line := range lines {
		if lipgloss.Width(line) > 24 {
			t.Fatalf("code line exceeds max width: %q (%d)", line, lipgloss.Width(line))
		}
	}
}
