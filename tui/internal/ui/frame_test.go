package ui

import (
	"encoding/json"
	"image/color"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/cellbuf"
	"github.com/muesli/termenv"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/screens"
	"github.com/vimcity/jira-dash/internal/ui/screens/issue_detail"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

func frameBuffer(frame string) *cellbuf.Buffer {
	buffer := cellbuf.NewBuffer(lipgloss.Width(frame), lipgloss.Height(frame))
	cellbuf.SetContent(buffer, frame)
	return buffer
}

func sameFrameColor(first, second color.Color) bool {
	if first == nil || second == nil {
		return first == nil && second == nil
	}
	r1, g1, b1, a1 := first.RGBA()
	r2, g2, b2, a2 := second.RGBA()
	return r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2
}

func trueColorFrameTest(t *testing.T) {
	t.Helper()
	isolateTheme(t)
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	if err := styles.ApplyTheme("catppuccin-latte"); err != nil {
		t.Fatal(err)
	}
}

func TestPaintThemeDefaultsResolvesNestedResetsWithoutChangingExplicitColors(t *testing.T) {
	trueColorFrameTest(t)
	for _, test := range []struct {
		name, sequence         string
		foreground, background color.Color
	}{
		{"RGB components resembling resets", "\x1b[38;2;0;39;49;48;2;49;0;39m", color.RGBA{R: 0, G: 39, B: 49, A: 255}, color.RGBA{R: 49, G: 0, B: 39, A: 255}},
		{"colon RGB with color space", "\x1b[38:2::0:39:49;48:2::49:0:39m", color.RGBA{R: 0, G: 39, B: 49, A: 255}, color.RGBA{R: 49, G: 0, B: 39, A: 255}},
		{"indexed colors resembling resets", "\x1b[38;5;49;48;5;39m", ansi.IndexedColor(49), ansi.IndexedColor(39)},
		{"reset before explicit colors", "\x1b[0;38;2;0;39;49;48;2;49;0;39m", color.RGBA{R: 0, G: 39, B: 49, A: 255}, color.RGBA{R: 49, G: 0, B: 39, A: 255}},
	} {
		t.Run(test.name, func(t *testing.T) {
			frame := paintThemeDefaults("A" + test.sequence + "B\x1b[39mC\x1b[49mD\x1b[0mE\x1b[mF")
			if !strings.Contains(frame, test.sequence) {
				t.Fatal("original SGR sequence was modified")
			}
			buffer := frameBuffer(frame)
			for x, want := range []struct{ fg, bg color.Color }{
				{styles.ColorText, styles.ColorBase},
				{test.foreground, test.background},
				{styles.ColorText, test.background},
				{styles.ColorText, styles.ColorBase},
				{styles.ColorText, styles.ColorBase},
				{styles.ColorText, styles.ColorBase},
			} {
				cell := buffer.Cell(x, 0)
				if cell == nil || !sameFrameColor(cell.Style.Fg, want.fg) || !sameFrameColor(cell.Style.Bg, want.bg) {
					t.Fatalf("cell %d has incorrect colors: %+v", x, cell)
				}
			}
		})
	}
}

func TestPaintThemeDefaultsKeepsIndependentLinesHighlightsAndEscapePayloads(t *testing.T) {
	trueColorFrameTest(t)
	highlight := ansi.NewStyle(1, 4).ForegroundColor(styles.ColorMauve).BackgroundColor(styles.ColorHighlight).String() + "first\nsecond" + ansi.ResetStyle
	link := "\x1b]8;;https://example.test/0;39;49\x1b\\link\x1b]8;;\x1b\\"
	payload := "\x1bPprivate;0;39;49\x1b\\"
	frame := paintThemeDefaults(highlight + "\n" + link + payload)
	if !strings.Contains(frame, link) || !strings.Contains(frame, payload) {
		t.Fatal("non-SGR escape data was changed")
	}
	for y, line := range strings.Split(frame, "\n") {
		buffer := frameBuffer(line) // Each row must work when Bubble Tea redraws it alone.
		for x := range lipgloss.Width(line) {
			cell := buffer.Cell(x, 0)
			if cell == nil || cell.Style.Fg == nil || cell.Style.Bg == nil {
				t.Fatalf("row %d column %d depends on previous terminal-row styling", y, x)
			}
			if y < 2 && (!sameFrameColor(cell.Style.Bg, styles.ColorHighlight) || !cell.Style.Attrs.Contains(cellbuf.BoldAttr) || cell.Style.UlStyle == cellbuf.NoUnderline) {
				t.Fatalf("explicit highlight or attributes lost at %d,%d", x, y)
			}
		}
	}
	for _, osc := range []string{"\x1b]10;", "\x1b]11;", "\x1b]110", "\x1b]111"} {
		if strings.Contains(frame, osc) {
			t.Fatal("frame mutates persistent terminal defaults")
		}
	}
}

func TestPaintThemeDefaultsRespectsColorProfileAndNoColor(t *testing.T) {
	trueColorFrameTest(t)
	for _, profile := range []termenv.Profile{termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		t.Run(profile.Name(), func(t *testing.T) {
			lipgloss.SetColorProfile(profile)
			frame := paintThemeDefaults("plain\x1b[0m text")
			buffer := frameBuffer(frame)
			fg := termenv.ConvertToRGB(profile.Color(string(styles.ColorText)))
			bg := termenv.ConvertToRGB(profile.Color(string(styles.ColorBase)))
			for x := range 10 {
				cell := buffer.Cell(x, 0)
				if cell == nil || !sameFrameColor(cell.Style.Fg, fg) || !sameFrameColor(cell.Style.Bg, bg) {
					t.Fatalf("profile %s was not respected at column %d", profile.Name(), x)
				}
			}
		})
	}
	lipgloss.SetColorProfile(termenv.Ascii)
	if frame := paintThemeDefaults("plain text"); frame != "plain text" {
		t.Fatal("ASCII profile gained escape sequences")
	}
	originalRenderer := lipgloss.DefaultRenderer()
	t.Setenv("NO_COLOR", "1")
	lipgloss.SetDefaultRenderer(lipgloss.NewRenderer(io.Discard, termenv.WithProfile(termenv.TrueColor)))
	t.Cleanup(func() { lipgloss.SetDefaultRenderer(originalRenderer) })
	if frame := paintThemeDefaults("plain text"); frame != "plain text" {
		t.Fatal("NO_COLOR gained escape sequences")
	}
}

// Cover the same assembled banner/welcome, real table and inline hints seen in
// the terminal smoke recording, not only a synthetic string with a background.
func TestAppFramePaintsAllLatteDashboardHelpPickerAndDetailCells(t *testing.T) {
	trueColorFrameTest(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/users/me":
			_ = json.NewEncoder(w).Encode(api.User{DisplayName: "Example Person"})
		case "/api/issues/DEMO-1":
			_ = json.NewEncoder(w).Encode(api.Issue{Key: "DEMO-1", Summary: "Existing issue", Description: "Example description", Status: api.Status{Name: "In Progress"}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client := api.NewClient(server.URL)
	// Construct during the dark theme, then exercise the live light transition.
	_ = styles.ApplyTheme(styles.DefaultTheme)
	dashboard := screens.NewDashboardWithClient(client)
	initial := dashboard.Init()().(tea.BatchMsg)
	dashboard.Update(initial[1]()) // Synthetic user only; do not run cache/backend jobs.
	a := &App{width: 120, height: 40, dashboard: dashboard}
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.Update(widgets.FetchIssueCmd{IssueKey: "DEMO-1"})
	_ = styles.ApplyTheme("catppuccin-latte")

	check := func(name, frame string) *cellbuf.Buffer {
		t.Helper()
		buffer := frameBuffer(frame)
		for y := range lipgloss.Height(frame) {
			for x := range a.width {
				cell := buffer.Cell(x, y)
				if cell == nil || cell.Style.Fg == nil || cell.Style.Bg == nil {
					t.Fatalf("%s has terminal-default colors at %d,%d: %+v", name, x, y, cell)
				}
				if sameFrameColor(cell.Style.Bg, color.RGBA{R: 48, G: 52, B: 70, A: 255}) {
					t.Fatalf("%s retained old dark base at %d,%d", name, x, y)
				}
			}
		}
		return buffer
	}
	frame := a.View()
	buffer := check("dashboard", frame)
	foundWelcome, foundHints, foundHighlight := false, false, false
	for y, line := range strings.Split(ansi.Strip(frame), "\n") {
		if x := strings.Index(line, "Welcome, Example Person"); x >= 0 {
			foundWelcome = true
			for col := range a.width {
				if !sameFrameColor(buffer.Cell(col, y).Style.Bg, styles.ColorBase) {
					t.Fatalf("banner/welcome cell %d,%d is not base background", col, y)
				}
			}
		}
		if strings.Contains(line, "Save as view") && strings.Contains(line, "Rename") {
			foundHints = true
			for x := range a.width {
				if !sameFrameColor(buffer.Cell(x, y).Style.Bg, styles.ColorBase) {
					t.Fatalf("inline hint cell %d,%d is not base background", x, y)
				}
			}
		}
		if strings.Contains(line, "Existing issue") {
			for x := range a.width {
				if sameFrameColor(buffer.Cell(x, y).Style.Bg, styles.ColorHighlight) {
					foundHighlight = true
				}
			}
		}
	}
	if !foundWelcome || !foundHints || !foundHighlight {
		t.Fatalf("fixture missing welcome=%v hints=%v retained table highlight=%v", foundWelcome, foundHints, foundHighlight)
	}
	openTheme(a)
	check("dashboard picker", a.View())
	a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	a.help = screens.NewHelp(screens.HelpScopeDashboard)
	a.help.Update(tea.WindowSizeMsg{Width: a.width, Height: a.height})
	check("Help", a.View())
	openTheme(a)
	check("Help picker", a.View())
	a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	a.help = nil
	detail := issue_detail.NewIssueDetailWithClient(client)
	load := detail.LoadIssue("DEMO-1")().(tea.BatchMsg)
	detail.Update(load[1]())
	a.dashboard = detail
	a.Update(tea.WindowSizeMsg{Width: a.width, Height: a.height})
	check("issue detail", a.View())
	a.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	check("description editor", a.View())
}
