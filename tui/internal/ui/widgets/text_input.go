package widgets

import (
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// TextInputMode determines the behavior of the text input
type TextInputMode int

const (
	// SingleLine mode: Height=1, Enter submits
	SingleLine TextInputMode = iota
	// MultiLine mode: Enter adds newline, Ctrl+S submits
	MultiLine
)

// TextInput is a unified text input component with consistent styling
// and behavior across the application. It wraps bubble tea's textarea.Model.
type TextInput struct {
	textarea.Model
	mode        TextInputMode
	placeholder string
	width       int
	height      int
}

// NewTextInput creates a new text input with default settings
func NewTextInput(mode TextInputMode, placeholder string) *TextInput {
	ta := textarea.New()
	ta.Placeholder = placeholder
	ta.ShowLineNumbers = false
	ta.CharLimit = 0

	// Apply Catppuccin Frappé styling
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ta.FocusedStyle.Base = lipgloss.NewStyle()
	ta.FocusedStyle.Prompt = lipgloss.NewStyle().Foreground(styles.ColorYellow)
	ta.FocusedStyle.Text = lipgloss.NewStyle().Foreground(styles.ColorText)
	ta.FocusedStyle.Placeholder = lipgloss.NewStyle().Foreground(styles.ColorSubtext)

	ta.BlurredStyle.Prompt = lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	ta.BlurredStyle.Text = lipgloss.NewStyle().Foreground(styles.ColorText)
	ta.BlurredStyle.Placeholder = lipgloss.NewStyle().Foreground(styles.ColorSubtext)

	// Configure based on mode
	if mode == SingleLine {
		ta.SetHeight(1)
		ta.KeyMap.InsertNewline.SetEnabled(false) // Enter submits, not newline
	} else {
		ta.SetHeight(5)                          // Default multi-line height
		ta.KeyMap.InsertNewline.SetEnabled(true) // Enter adds newline
	}

	// Default width
	ta.SetWidth(70)

	ti := &TextInput{
		Model:       ta,
		mode:        mode,
		placeholder: placeholder,
		width:       70,
		height:      5,
	}

	// Start blurred by default
	ti.Blur()

	return ti
}

// SetWidth updates the width of the text input
func (ti *TextInput) SetWidth(width int) {
	ti.width = width
	ti.Model.SetWidth(width)
}

// SetHeight updates the height (only for multi-line mode)
func (ti *TextInput) SetHeight(height int) {
	if ti.mode == MultiLine {
		ti.height = height
		ti.Model.SetHeight(height)
	}
}

// Mode returns the current input mode
func (ti *TextInput) Mode() TextInputMode {
	return ti.mode
}

// Update handles keyboard input with mode-specific behavior
func (ti *TextInput) Update(msg tea.Msg) (*TextInput, tea.Cmd) {
	var cmd tea.Cmd
	ti.Model, cmd = ti.Model.Update(msg)
	return ti, cmd
}

// View renders the text input
func (ti *TextInput) View() string {
	RefreshTextareaTheme(&ti.Model)
	return ti.Model.View()
}

// Reset clears the input and blurs it
func (ti *TextInput) Reset() {
	ti.Model.Reset()
	ti.Blur()
}

// Value returns the current text value
func (ti *TextInput) Value() string {
	return ti.Model.Value()
}

// SetValue sets the text value
func (ti *TextInput) SetValue(value string) {
	ti.Model.SetValue(value)
}

// SetCursor sets cursor column for current line.
func (ti *TextInput) SetCursor(col int) {
	ti.Model.SetCursor(col)
}

// CursorOffset returns cursor character offset within current line.
func (ti *TextInput) CursorOffset() int {
	return ti.Model.LineInfo().CharOffset
}

// Focus focuses the input
func (ti *TextInput) Focus() tea.Cmd {
	return ti.Model.Focus()
}

// Blur blurs the input
func (ti *TextInput) Blur() {
	ti.Model.Blur()
}

// Focused returns whether the input is focused
func (ti *TextInput) Focused() bool {
	return ti.Model.Focused()
}
