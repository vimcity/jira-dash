package widgets

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

func TestParseBannerContent(t *testing.T) {
	jira, dash, err := parseBannerContent(embeddedBanner)
	if err != nil {
		t.Fatalf("parse embedded banner: %v", err)
	}
	if len(jira) != 6 || len(dash) != 6 {
		t.Fatalf("expected 6 banner lines, got jira=%d dash=%d", len(jira), len(dash))
	}
}

func TestRenderJiraDashBannerWide(t *testing.T) {
	out := RenderJiraDashBanner(120)
	if !strings.Contains(out, "██████") {
		t.Fatal("expected block banner content")
	}
	if strings.Count(out, "\n") < 5 {
		t.Fatalf("expected multi-line banner, got %d lines", strings.Count(out, "\n")+1)
	}
}

func TestRenderJiraDashBannerNarrow(t *testing.T) {
	out := RenderJiraDashBanner(60)
	if out != "  Jira Dash" {
		t.Fatalf("narrow fallback = %q", out)
	}
}

func TestRenderJiraDashBannerUsesEmbeddedBanner(t *testing.T) {
	jira, dash, err := parseBannerContent(embeddedBanner)
	if err != nil {
		t.Fatalf("parse embedded banner: %v", err)
	}

	jiraStyle := lipgloss.NewStyle().Foreground(styles.ColorBlue).Bold(true)
	dashStyle := lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true)

	var expected []string
	for i := range jira {
		expected = append(expected, jiraStyle.Render(jira[i])+bannerPartSep+dashStyle.Render(dash[i]))
	}
	want := strings.Join(expected, "\n")
	got := RenderJiraDashBanner(120)
	if got != want {
		t.Fatalf("rendered banner does not match embedded banner.txt:\nwant:\n%s\ngot:\n%s", want, got)
	}
}
