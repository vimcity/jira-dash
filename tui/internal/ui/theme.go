package ui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

// loadInitialTheme runs before any retained dashboard styles are constructed.
func loadInitialTheme() (locked bool, warning string) {
	id := styles.DefaultTheme
	appearance, err := config.LoadAppearance()
	if err != nil {
		warning = fmt.Sprintf("Appearance: %v", err)
	} else if appearance.Theme != "" {
		if knownTheme(appearance.Theme) {
			id = appearance.Theme
		} else {
			warning = fmt.Sprintf("Unknown saved theme %q; ignored", appearance.Theme)
		}
	}
	if env := strings.TrimSpace(os.Getenv("JIRA_TUI_THEME")); env != "" {
		if knownTheme(env) {
			id, locked = env, true
		} else {
			warning = strings.TrimSpace(warning + " Invalid JIRA_TUI_THEME " + fmt.Sprintf("%q; using saved/default theme", env))
		}
	}
	if err := styles.ApplyTheme(id); err != nil {
		warning = fmt.Sprintf("Appearance: %v", err)
	}
	return locked, warning
}

func knownTheme(id string) bool {
	for _, theme := range styles.Themes() {
		if theme.ID == id {
			return true
		}
	}
	return false
}

type themePicker struct {
	input  *widgets.TextInput
	cursor int
	status string
}

// Picker input commands (paste, cursor ticks, and nested batches) belong only
// to the instance that created them, even if it closes before they complete.
type themePickerMsg struct {
	picker *themePicker
	msg    tea.Msg
}

func (p *themePicker) scopeCommand(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() tea.Msg {
		msg := cmd()
		if batch, ok := msg.(tea.BatchMsg); ok {
			for i, command := range batch {
				batch[i] = p.scopeCommand(command)
			}
			return batch
		}
		if msg == nil {
			return nil
		}
		return themePickerMsg{picker: p, msg: msg}
	}
}

func (p *themePicker) choices() []styles.Theme {
	var choices []styles.Theme
	query := strings.ToLower(strings.TrimSpace(p.input.Value()))
	for _, theme := range styles.Themes() {
		if strings.Contains(strings.ToLower(theme.Name+" "+theme.ID), query) {
			choices = append(choices, theme)
		}
	}
	return choices
}

func (a *App) canOpenThemePicker() bool {
	if a.help != nil {
		return true
	}
	checker, ok := a.dashboard.(interface{ CanOpenThemePicker() bool })
	return ok && checker.CanOpenThemePicker()
}

func (a *App) openThemePicker() tea.Cmd {
	input := widgets.NewTextInput(widgets.SingleLine, "Search themes...")
	input.SetWidth(48)
	a.themePicker = &themePicker{input: input}
	if a.themeLocked {
		a.themePicker.status = "Locked by JIRA_TUI_THEME; unset it to change themes."
	}
	return a.themePicker.scopeCommand(input.Focus())
}

func (a *App) updateThemePicker(msg tea.KeyMsg) tea.Cmd {
	p := a.themePicker
	switch msg.String() {
	case "ctrl+c":
		return tea.Quit
	case "esc":
		a.themePicker = nil
		return nil
	case "up", "shift+tab":
		if p.cursor > 0 {
			p.cursor--
		}
		return nil
	case "down", "tab":
		if p.cursor+1 < len(p.choices()) {
			p.cursor++
		}
		return nil
	case "enter":
		if a.themeLocked {
			return nil
		}
		choices := p.choices()
		if len(choices) == 0 {
			return nil
		}
		if p.cursor >= len(choices) {
			p.cursor = len(choices) - 1
		}
		id := choices[p.cursor].ID
		// Save first: failed persistence must not claim success or change the session.
		if err := config.SaveAppearance(config.Appearance{Theme: id}); err != nil {
			p.status = fmt.Sprintf("Theme not changed or saved: %v", err)
			return nil
		}
		if err := styles.ApplyTheme(id); err != nil {
			p.status = err.Error()
			return nil
		}
		a.themeNotice = "Theme saved: " + choices[p.cursor].Name
		a.themePicker = nil
		return nil
	default:
		_, cmd := p.input.Update(msg)
		p.cursor = 0
		return p.scopeCommand(cmd)
	}
}

func (a *App) renderThemePicker(base string) string {
	p := a.themePicker
	inputWidth := a.width - 12
	if inputWidth > 48 {
		inputWidth = 48
	}
	if inputWidth < 1 {
		inputWidth = 1
	}
	p.input.SetWidth(inputWidth)
	var content strings.Builder
	content.WriteString(styles.Title.Render("Theme / Appearance") + "\n\n" + p.input.View() + "\n\n")
	for i, theme := range p.choices() {
		label := "  " + theme.Name
		if theme.ID == styles.CurrentTheme() {
			label += " (current)"
		}
		style := lipgloss.NewStyle().Foreground(styles.ColorText)
		if i == p.cursor {
			label = "› " + strings.TrimSpace(label)
			style = style.Background(styles.ColorHighlight).Bold(true)
		}
		content.WriteString(style.Render(label) + "\n")
	}
	if len(p.choices()) == 0 {
		content.WriteString("No matching themes\n")
	}
	if p.status != "" {
		content.WriteString("\n" + styles.Subtle.Render(p.status) + "\n")
	}
	content.WriteString("\n" + styles.Subtle.Render("↑/↓: choose • Enter: save • Esc: cancel • Ctrl+C: quit"))
	width := 62
	if a.width-6 < width {
		width = a.width - 6
	}
	if width < 1 {
		width = 1
	}
	modal := widgets.RenderModal(widgets.ModalConfig{Content: content.String(), Width: width})
	return widgets.OverlayModal(modal, base, a.width, a.height)
}
