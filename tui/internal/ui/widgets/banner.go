package widgets

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

//go:embed banner.txt
var embeddedBanner string

const (
	jiraDashBannerMinWidth = 72
	bannerSectionSep       = "\n---\n"
	bannerPartSep          = "    "
)

var (
	bannerOnce  sync.Once
	bannerJira  []string
	bannerDash  []string
	bannerError error
)

func loadBannerLines() ([]string, []string, error) {
	bannerOnce.Do(func() {
		data, source, err := readBannerData()
		if err != nil {
			bannerError = err
			return
		}
		bannerJira, bannerDash, bannerError = parseBannerContent(data)
		if bannerError != nil {
			bannerError = fmt.Errorf("parse %s: %w", source, bannerError)
		}
	})
	return bannerJira, bannerDash, bannerError
}

// readBannerData loads banner.txt from disk when present, otherwise uses the
// copy embedded in the binary at build time.
func readBannerData() (string, string, error) {
	for _, path := range bannerSearchPaths() {
		data, err := os.ReadFile(path)
		if err == nil {
			return string(data), path, nil
		}
	}
	if strings.TrimSpace(embeddedBanner) == "" {
		return "", "", fmt.Errorf("embedded banner.txt is empty")
	}
	return embeddedBanner, "embed:banner.txt", nil
}

func bannerSearchPaths() []string {
	seen := map[string]struct{}{}
	add := func(out []string, path string) []string {
		if path == "" {
			return out
		}
		if _, ok := seen[path]; ok {
			return out
		}
		seen[path] = struct{}{}
		return append(out, path)
	}

	var paths []string
	paths = add(paths, "banner.txt")
	paths = add(paths, "../banner.txt")

	wd, err := os.Getwd()
	if err != nil {
		return paths
	}

	dir := wd
	for i := 0; i < 8; i++ {
		paths = add(paths, filepath.Join(dir, "banner.txt"))
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return paths
}

func parseBannerContent(data string) ([]string, []string, error) {
	data = strings.TrimRight(data, "\r\n")
	parts := strings.SplitN(data, bannerSectionSep, 2)
	if len(parts) != 2 {
		return nil, nil, fmt.Errorf("banner must contain a --- section separator")
	}

	jira := nonEmptyLines(parts[0])
	dash := nonEmptyLines(parts[1])
	if len(jira) == 0 || len(dash) == 0 {
		return nil, nil, fmt.Errorf("banner sections must not be empty")
	}
	if len(jira) != len(dash) {
		return nil, nil, fmt.Errorf("banner jira/dash line count mismatch")
	}
	return jira, dash, nil
}

func nonEmptyLines(text string) []string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		out = append(out, line)
	}
	return out
}

// RenderJiraDashBanner renders a left-aligned block-letter banner for the dashboard header.
func RenderJiraDashBanner(terminalWidth int) string {
	if terminalWidth > 0 && terminalWidth < jiraDashBannerMinWidth {
		jira := lipgloss.NewStyle().
			Bold(true).
			Foreground(styles.ColorBlue).
			Render("  Jira")
		dash := lipgloss.NewStyle().
			Bold(true).
			Foreground(styles.ColorGreen).
			Render(" Dash")
		return jira + dash
	}

	jiraLines, dashLines, err := loadBannerLines()
	if err != nil || len(jiraLines) == 0 {
		return ""
	}

	jiraStyle := lipgloss.NewStyle().Foreground(styles.ColorBlue).Bold(true)
	dashStyle := lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true)

	var styled []string
	for i := range jiraLines {
		line := jiraLines[i] + bannerPartSep + dashLines[i]
		if strings.TrimSpace(line) == "" {
			continue
		}
		rendered := jiraStyle.Render(jiraLines[i]) + bannerPartSep + dashStyle.Render(dashLines[i])
		styled = append(styled, rendered)
	}

	return strings.Join(styled, "\n")
}
