package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/cellbuf"
	"github.com/muesli/termenv"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/ui/keybindings"
	"github.com/vimcity/jira-dash/internal/ui/screens"
	"github.com/vimcity/jira-dash/internal/ui/screens/issue_detail"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

func isolateTheme(t *testing.T) {
	t.Helper()
	old := styles.CurrentTheme()
	t.Cleanup(func() { _ = styles.ApplyTheme(old) })
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("JIRA_TUI_THEME", "")
	if err := styles.ApplyTheme(styles.DefaultTheme); err != nil {
		t.Fatal(err)
	}
}

func TestLoadInitialThemePrecedenceAndWarnings(t *testing.T) {
	for _, test := range []struct {
		name, saved, env, want string
		locked, warning        bool
	}{
		{name: "default", want: styles.DefaultTheme},
		{name: "saved", saved: "catppuccin-latte", want: "catppuccin-latte"},
		{name: "environment", saved: "catppuccin-latte", env: "dracula", want: "dracula", locked: true},
		{name: "invalid env falls back", saved: "nord", env: "missing", want: "nord", warning: true},
		{name: "invalid saved falls back", saved: "missing", want: styles.DefaultTheme, warning: true},
		{name: "valid env despite invalid saved", saved: "missing", env: "dracula", want: "dracula", locked: true, warning: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			isolateTheme(t)
			if test.saved != "" {
				if err := config.SaveAppearance(config.Appearance{Theme: test.saved}); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("JIRA_TUI_THEME", test.env)
			locked, warning := loadInitialTheme()
			if styles.CurrentTheme() != test.want || locked != test.locked || (warning != "") != test.warning {
				t.Fatalf("theme=%s locked=%v warning=%q", styles.CurrentTheme(), locked, warning)
			}
		})
	}
	t.Run("malformed file is visible and nonfatal", func(t *testing.T) {
		isolateTheme(t)
		path, _ := config.AppearancePath()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
		_, warning := loadInitialTheme()
		if warning == "" || styles.CurrentTheme() != styles.DefaultTheme {
			t.Fatalf("warning=%q theme=%s", warning, styles.CurrentTheme())
		}
		a := NewApp()
		a.Update(tea.WindowSizeMsg{Width: 160, Height: 30})
		if !strings.Contains(a.View(), "Appearance:") {
			t.Fatal("startup warning missing from root view")
		}
	})
}

type themeDashboard struct {
	allow bool
	seen  []tea.Msg
	table *widgets.BubbleDashboardTable
}

func (d *themeDashboard) Init() tea.Cmd { return nil }
func (d *themeDashboard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	d.seen = append(d.seen, msg)
	return d, nil
}
func (d *themeDashboard) View() string {
	if d.table != nil {
		return d.table.View()
	}
	return "retained dashboard"
}
func (d *themeDashboard) CanOpenThemePicker() bool { return d.allow }

type themeBackgroundMsg struct{}

func testThemeApp(t *testing.T) (*App, *themeDashboard) {
	t.Helper()
	isolateTheme(t)
	d := &themeDashboard{allow: true}
	return &App{width: 120, height: 32, dashboard: d}, d
}
func typeThemeQuery(a *App, s string) {
	for _, r := range s {
		a.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}
func openTheme(a *App) { a.Update(tea.KeyMsg{Type: tea.KeyCtrlT}) }

func TestThemePickerRoutesKeysAndCommitsOnlyOnEnter(t *testing.T) {
	a, d := testThemeApp(t)
	openTheme(a)
	if a.themePicker == nil {
		t.Fatal("Ctrl+T did not open picker")
	}
	typeThemeQuery(a, "q")
	if a.themePicker.input.Value() != "q" || len(d.seen) != 0 {
		t.Fatal("q quit or leaked out of picker")
	}
	a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if a.themePicker != nil || styles.CurrentTheme() != styles.DefaultTheme {
		t.Fatal("Escape changed theme")
	}
	if saved, _ := config.LoadAppearance(); saved.Theme != "" {
		t.Fatal("Escape persisted theme")
	}
	openTheme(a)
	typeThemeQuery(a, "latte")
	a.Update(tea.KeyMsg{Type: tea.KeyTab})
	if styles.CurrentTheme() != styles.DefaultTheme {
		t.Fatal("Tab committed theme")
	}
	a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if a.themePicker != nil || styles.CurrentTheme() != "catppuccin-latte" || a.dashboard != d {
		t.Fatal("commit did not retain dashboard/apply theme")
	}
	saved, err := config.LoadAppearance()
	if err != nil || saved.Theme != "catppuccin-latte" || !strings.Contains(a.themeNotice, "saved") {
		t.Fatalf("saved=%+v err=%v notice=%s", saved, err, a.themeNotice)
	}
	// Live switch back, without constructing a new model.
	openTheme(a)
	typeThemeQuery(a, "frappe")
	a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if styles.CurrentTheme() != styles.DefaultTheme || a.dashboard != d {
		t.Fatal("live switch back failed")
	}
	openTheme(a)
	_, cmd := a.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("Ctrl+C did not quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("Ctrl+C did not return Quit")
	}
}

func TestThemePickerPreservesHelpAndRoutesBackgroundMessages(t *testing.T) {
	a, d := testThemeApp(t)
	a.help = screens.NewHelp(screens.HelpScopeDashboard)
	a.help.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	a.help.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	help := a.help
	before := help.View()
	openTheme(a)
	a.Update(themeBackgroundMsg{})
	a.Update(widgets.SelectItemCmd{Context: "other-selector", ItemID: "other"})
	a.Update(tea.WindowSizeMsg{Width: 130, Height: 34})
	if len(d.seen) != 3 {
		t.Fatalf("background messages not forwarded: %v", d.seen)
	}
	size, ok := d.seen[2].(tea.WindowSizeMsg)
	if !ok || size.Width != 130 || size.Height != 34-styles.AppFooterHeight {
		t.Fatalf("resize=%+v", d.seen[2])
	}
	a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if a.help != help || a.themePicker != nil || !strings.Contains(before, "Filter:") || !strings.Contains(help.View(), "x") {
		t.Fatal("Help state was replaced")
	}
}

func TestThemePickerPersistenceFailureAndEnvironmentLock(t *testing.T) {
	t.Run("write error keeps current palette", func(t *testing.T) {
		a, _ := testThemeApp(t)
		file := filepath.Join(t.TempDir(), "not-a-directory")
		if err := os.WriteFile(file, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("XDG_CONFIG_HOME", file)
		openTheme(a)
		typeThemeQuery(a, "latte")
		a.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if a.themePicker == nil || !strings.Contains(a.themePicker.status, "not changed or saved") || styles.CurrentTheme() != styles.DefaultTheme {
			t.Fatal("persistence error hidden or theme changed")
		}
	})
	t.Run("environment remains authoritative", func(t *testing.T) {
		a, _ := testThemeApp(t)
		t.Setenv("JIRA_TUI_THEME", "dracula")
		a.themeLocked, a.themeNotice = loadInitialTheme()
		openTheme(a)
		typeThemeQuery(a, "latte")
		a.Update(tea.KeyMsg{Type: tea.KeyEnter})
		saved, err := config.LoadAppearance()
		if err != nil || saved.Theme != "" || styles.CurrentTheme() != "dracula" || a.themePicker == nil || !strings.Contains(a.View(), "Locked by JIRA_TUI_THEME") {
			t.Fatal("picker violated environment lock")
		}
	})
}

func TestThemePickerConfigurableBindingAndFocusGate(t *testing.T) {
	a, d := testThemeApp(t)
	old, _ := json.Marshal(keybindings.Current())
	originalPath := filepath.Join(t.TempDir(), "original.json")
	if err := os.WriteFile(originalPath, old, 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "keys.json")
	if err := os.WriteFile(path, []byte(`{"theme":"ctrl+y","help":"ctrl+h"}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JIRA_TUI_KEYBINDINGS_FILE", path)
	t.Cleanup(func() { _ = os.Setenv("JIRA_TUI_KEYBINDINGS_FILE", originalPath); keybindings.Load() })
	keybindings.Load()
	openTheme(a)
	if a.themePicker != nil {
		t.Fatal("hardcoded Ctrl+T still intercepted")
	}
	d.allow = false
	a.Update(tea.KeyMsg{Type: tea.KeyCtrlY})
	if a.themePicker != nil {
		t.Fatal("theme key stole editing focus")
	}
	d.allow = true
	a.Update(tea.KeyMsg{Type: tea.KeyCtrlY})
	if a.themePicker == nil {
		t.Fatal("configured theme key not used")
	}
	if !strings.Contains(a.renderFooter(), "ctrl+y: theme") || !strings.Contains(a.renderFooter(), "ctrl+h: help") {
		t.Fatal("footer hardcodes keys")
	}
	a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	a.Update(tea.KeyMsg{Type: tea.KeyCtrlH})
	if a.help == nil || !strings.Contains(a.help.View(), "ctrl+y") {
		t.Fatal("configured help/theme entry missing")
	}
	d.allow = false // Help itself is an allowed host even when dashboard has an editor.
	a.Update(tea.KeyMsg{Type: tea.KeyCtrlY})
	if a.themePicker == nil {
		t.Fatal("Help did not allow picker")
	}
}

func TestThemeViewsPaintLightForegroundAndBackground(t *testing.T) {
	a, _ := testThemeApp(t)
	oldProfile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProfile) })
	if err := styles.ApplyTheme("catppuccin-latte"); err != nil {
		t.Fatal(err)
	}
	for _, help := range []bool{false, true} {
		if help {
			a.help = screens.NewHelp(screens.HelpScopeDashboard)
			a.help.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
		}
		view := a.View()
		if !strings.Contains(view, "48;2;239;241;245") || !strings.Contains(view, "38;2;76;79;105") {
			t.Fatal("light viewport lacks full foreground/background")
		}
		openTheme(a)
		if !strings.Contains(a.View(), "48;2;239;241;245") {
			t.Fatal("picker lost light background")
		}
		a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}
}

// Exercise the root commit path against a populated pre-existing table, not a
// reconstructed model or restart. ANSI checks force a true-color renderer.
func TestThemePickerLiveRepaintsRetainedDashboardTable(t *testing.T) {
	a, d := testThemeApp(t)
	oldProfile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProfile) })
	model := widgets.NewBubbleDashboardTable(120, 5)
	issues := make([]widgets.DashboardIssue, 35)
	for i := range issues {
		issues[i].Issue = api.Issue{Key: fmt.Sprintf("DEMO-%d", i), Summary: "[ExampleApp] Existing row", Status: api.Status{Name: "In Progress"}}
	}
	model.SetIssues(issues)
	model.ScrollRight()
	model.SetCurrentRow(22)
	model.SetActive(true)
	model.SetFindActive(true)
	d.table = model
	before := a.View()
	openTheme(a)
	typeThemeQuery(a, "latte")
	a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	light := a.View()
	if a.dashboard != d || d.table != model || model.GetCurrentRow() != 22 || model.GetTotalRows() != 35 || model.GetColumnOffset() != 1 {
		t.Fatal("root switch reset existing table")
	}
	if before == light || !strings.Contains(light, "38;2;30;102;245") || !strings.Contains(light, "48;2;239;241;245") {
		t.Fatal("live root/table did not repaint light colors")
	}
	openTheme(a)
	typeThemeQuery(a, "frappe")
	a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	dark := a.View()
	if !strings.Contains(dark, "48;2;48;52;70") || model.GetCurrentRow() != 22 || model.GetTotalRows() != 35 {
		t.Fatal("switch back did not repaint or retain selection")
	}
}

// Use a private fake clipboard executable: no real clipboard contents are read
// or changed, and the command still produces the library's actual pasteMsg.
func mockThemeClipboard(t *testing.T, text string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake clipboard commands require a POSIX shell")
	}
	dir := t.TempDir()
	for _, name := range []string{"pbpaste", "xclip", "xsel", "wl-paste", "termux-clipboard-get", "powershell.exe"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nprintf '%s' '"+text+"'\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	unsupported := clipboard.Unsupported
	clipboard.Unsupported = false
	t.Cleanup(func() { clipboard.Unsupported = unsupported })
}

func TestThemePickerClipboardResultsCannotEditDescriptionUnderHelp(t *testing.T) {
	a, _ := testThemeApp(t)
	mockThemeClipboard(t, "latte")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/issues/DEMO-1" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(api.Issue{Key: "DEMO-1", Summary: "Example issue", Description: "Initial description"})
	}))
	t.Cleanup(server.Close)
	detail := issue_detail.NewIssueDetailWithClient(api.NewClient(server.URL))
	// Run only the issue-load command from the batch; no spinner/network work
	// besides the synthetic local issue fixture is needed for this editor test.
	batch := detail.LoadIssue("DEMO-1")().(tea.BatchMsg)
	detail.Update(batch[1]())
	a.dashboard = detail
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	typeThemeQuery(a, " UNSAVED-DRAFT")
	draft := ansi.Strip(detail.View())
	if !strings.Contains(draft, "UNSAVED-DRAFT") || !strings.Contains(draft, "Edit Description") {
		t.Fatal("description editor draft was not established")
	}
	a.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	if a.help == nil {
		t.Fatal("Help did not overlay the description editor")
	}
	openTheme(a)
	_, cmd := a.Update(tea.KeyMsg{Type: tea.KeyCtrlV})
	if cmd == nil {
		t.Fatal("picker did not produce a clipboard command")
	}
	paste := cmd()
	scoped, ok := paste.(themePickerMsg)
	if !ok || fmt.Sprintf("%T", scoped.msg) != "textarea.pasteMsg" {
		t.Fatalf("clipboard result was not scoped: %T / %+v", paste, paste)
	}
	a.Update(paste)
	if a.themePicker.input.Value() != "latte" {
		t.Fatal("active picker did not receive its own paste")
	}
	if got := ansi.Strip(detail.View()); got != draft {
		t.Fatal("picker paste altered hidden description draft")
	}
	// A second clipboard command completes only after cancellation. Its result
	// must not go to the editor, or to a subsequently opened picker instance.
	_, lateCmd := a.Update(tea.KeyMsg{Type: tea.KeyCtrlV})
	a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	latePaste := lateCmd()
	a.Update(latePaste)
	if got := ansi.Strip(detail.View()); got != draft {
		t.Fatal("late cancelled-picker paste altered hidden draft")
	}
	openTheme(a)
	typeThemeQuery(a, "nord")
	a.Update(latePaste)
	if a.themePicker.input.Value() != "nord" || ansi.Strip(detail.View()) != draft {
		t.Fatal("old picker paste reached a different picker or hidden editor")
	}
}

func TestThemePickerScopesNestedCommandBatchesAndFocus(t *testing.T) {
	a, dashboard := testThemeApp(t)
	_, focus := a.Update(tea.KeyMsg{Type: tea.KeyCtrlT})
	if focus == nil {
		t.Fatal("missing focus command")
	}
	if msg := focus(); msg != nil {
		if _, ok := msg.(themePickerMsg); !ok {
			t.Fatalf("unscoped focus message %T", msg)
		}
	}
	picker := a.themePicker
	command := picker.scopeCommand(tea.Batch(
		func() tea.Msg { return themeBackgroundMsg{} },
		tea.Batch(func() tea.Msg { return themeBackgroundMsg{} }, func() tea.Msg { return themeBackgroundMsg{} }),
	))
	var deliver func(tea.Cmd)
	count := 0
	deliver = func(cmd tea.Cmd) {
		switch msg := cmd().(type) {
		case tea.BatchMsg:
			for _, nested := range msg {
				deliver(nested)
			}
		case themePickerMsg:
			if msg.picker != picker {
				t.Fatal("batch lost picker identity")
			}
			count++
			a.Update(msg)
		default:
			t.Fatalf("unscoped command result %T", msg)
		}
	}
	deliver(command)
	if count != 3 || len(dashboard.seen) != 0 {
		t.Fatal("picker command results leaked to dashboard")
	}
	// Genuine non-picker messages retain their normal routing.
	a.Update(themeBackgroundMsg{})
	a.Update(tea.WindowSizeMsg{Width: 130, Height: 42})
	if len(dashboard.seen) != 2 {
		t.Fatal("backend message or resize was blocked by picker")
	}
}

func TestThemeFooterMarginPaintsEveryLightBackgroundCell(t *testing.T) {
	a, _ := testThemeApp(t)
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	if err := styles.ApplyTheme("catppuccin-latte"); err != nil {
		t.Fatal(err)
	}
	frame := a.View()
	gapRow := lipgloss.Height(frame) - lipgloss.Height(a.renderFooter())
	if styles.Footer.GetMarginTop() != 1 || strings.TrimSpace(ansi.Strip(strings.Split(frame, "\n")[gapRow])) != "" {
		t.Fatal("test did not locate footer margin gap")
	}
	buffer := cellbuf.NewBuffer(lipgloss.Width(frame), lipgloss.Height(frame))
	cellbuf.SetContent(buffer, frame)
	for x := range a.width {
		cell := buffer.Cell(x, gapRow)
		if cell == nil || cell.Style.Bg == nil {
			t.Fatalf("footer margin cell %d has terminal-default background", x)
		}
		r, g, b, _ := cell.Style.Bg.RGBA()
		if r != 239*257 || g != 241*257 || b != 245*257 {
			t.Fatalf("footer margin cell %d background = %v; want Latte base", x, cell.Style.Bg)
		}
	}
}
