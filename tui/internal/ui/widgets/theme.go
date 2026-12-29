package widgets

import (
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// RefreshTextareaTheme changes only presentation, not editor contents, focus,
// cursor or scroll. Retained editors refresh lazily when they next render.
func RefreshTextareaTheme(input *textarea.Model) {
	input.FocusedStyle.Base = lipgloss.NewStyle().Foreground(styles.ColorText).Background(styles.ColorBase)
	input.FocusedStyle.CursorLine = lipgloss.NewStyle()
	input.FocusedStyle.Prompt = lipgloss.NewStyle().Foreground(styles.ColorYellow)
	input.FocusedStyle.Text = lipgloss.NewStyle().Foreground(styles.ColorText)
	input.FocusedStyle.Placeholder = lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	input.BlurredStyle.Base = lipgloss.NewStyle().Foreground(styles.ColorText).Background(styles.ColorBase)
	input.BlurredStyle.CursorLine = lipgloss.NewStyle()
	input.BlurredStyle.Prompt = lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	input.BlurredStyle.Text = lipgloss.NewStyle().Foreground(styles.ColorText)
	input.BlurredStyle.Placeholder = lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	input.Cursor.Style = lipgloss.NewStyle().Foreground(styles.ColorMauve)
}

func refreshTextInputTheme(input *textinput.Model) {
	input.PromptStyle = lipgloss.NewStyle().Foreground(styles.ColorYellow)
	input.TextStyle = lipgloss.NewStyle().Foreground(styles.ColorText).Background(styles.ColorBase)
	input.PlaceholderStyle = lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	input.Cursor.Style = lipgloss.NewStyle().Foreground(styles.ColorMauve)
}
