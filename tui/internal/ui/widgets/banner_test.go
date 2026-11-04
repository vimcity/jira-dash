package widgets

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

func TestParseBannerContent(t *testing.T) {
	jira, tui, err := parseBannerContent(embeddedBanner)
	if err != nil {
		t.Fatalf("parse embedded banner: %v", err)
	}
	if len(jira) != 6 || len(tui) != 6 {
		t.Fatalf("expected 6 banner lines, got jira=%d tui=%d", len(jira), len(tui))
	}
}

func TestRenderJiraTuiBannerWide(t *testing.T) {
	out := RenderJiraTuiBanner(120)
	if !strings.Contains(out, "██████") {
		t.Fatal("expected block banner content")
	}
	if strings.Count(out, "\n") < 5 {
		t.Fatalf("expected multi-line banner, got %d lines", strings.Count(out, "\n")+1)
	}
}

func TestRenderJiraTuiBannerNarrow(t *testing.T) {
	out := RenderJiraTuiBanner(60)
	if out != "  jira-tui" {
		t.Fatalf("narrow fallback = %q", out)
	}
}

func TestRenderJiraTuiBannerUsesEmbeddedBanner(t *testing.T) {
	jira, tui, err := parseBannerContent(embeddedBanner)
	if err != nil {
		t.Fatalf("parse embedded banner: %v", err)
	}

	jiraStyle := lipgloss.NewStyle().Foreground(styles.ColorBlue).Bold(true)
	tuiStyle := lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true)

	var expected []string
	for i := range jira {
		expected = append(expected, jiraStyle.Render(jira[i])+bannerPartSep+tuiStyle.Render(tui[i]))
	}
	want := strings.Join(expected, "\n")
	got := RenderJiraTuiBanner(120)
	if got != want {
		t.Fatalf("rendered banner does not match embedded banner.txt:\nwant:\n%s\ngot:\n%s", want, got)
	}
}
