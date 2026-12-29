package widgets

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// InputModal is a reusable modal for single text input with native clipboard support
type InputModal struct {
	modal *Modal

	// Input field (with native clipboard support)
	textInput        textinput.Model
	inputLabel       string
	inputHint        string
	loading          bool
	suggestions      []string
	accessoryContent string
	transformKey     func(string) string // Optional: transform input (e.g., toUpper for issue keys)

	// Callback when submitted
	onSubmit func(string) tea.Cmd
}

// InputModalConfig configures an input modal
type InputModalConfig struct {
	Title            string
	ThemeAccent      func() lipgloss.Color // Live palette role; preserves accents across theme changes
	BorderColor      lipgloss.Color
	Width            int
	InputLabel       string
	InputPlaceholder string
	InputHint        string
	TransformKey     func(string) string // Optional: transform input (e.g., toUpper)
	OnSubmit         func(string) tea.Cmd
}

// NewInputModal creates a new input modal with native text input
func NewInputModal(config InputModalConfig) *InputModal {
	if config.Width == 0 {
		config.Width = 50
	}

	modal := NewModal(
		config.Title,
		config.BorderColor,
		config.Width,
		true, // showCloseHint
		"Enter: Submit • Cmd/Ctrl+V: Paste • Esc: Cancel",
	)

	modal.themeAccent = config.ThemeAccent

	// Create text input with native clipboard support
	ti := textinput.New()
	ti.Placeholder = config.InputPlaceholder
	if ti.Placeholder == "" {
		ti.Placeholder = config.InputHint
	}
	ti.CharLimit = 0             // No limit
	ti.Width = config.Width - 10 // Leave room for borders/padding

	// Apply Catppuccin Frappé styling
	ti.PromptStyle = lipgloss.NewStyle().Foreground(styles.ColorYellow)
	ti.TextStyle = lipgloss.NewStyle().Foreground(styles.ColorText)
	ti.PlaceholderStyle = lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(styles.ColorMauve)

	// Focus the input by default when modal opens
	ti.Focus()

	return &InputModal{
		modal:        modal,
		textInput:    ti,
		inputLabel:   config.InputLabel,
		inputHint:    config.InputHint,
		transformKey: config.TransformKey,
		onSubmit:     config.OnSubmit,
	}
}

// Show opens the modal with optional initial value
func (m *InputModal) Show(initialValue string) {
	m.modal.Show()
	m.textInput.SetValue(initialValue)
	m.textInput.Focus()
	m.loading = false
}

// Hide closes the modal
func (m *InputModal) Hide() {
	m.modal.Hide()
	m.textInput.SetValue("")
	m.textInput.Blur()
	m.loading = false
}

// IsVisible returns whether the modal is visible
func (m *InputModal) IsVisible() bool {
	return m.modal.IsVisible()
}

// SetScreenSize updates screen dimensions
func (m *InputModal) SetScreenSize(width, height int) {
	m.modal.SetScreenSize(width, height)
}

// SetLoading shows loading state
func (m *InputModal) SetLoading(loading bool) {
	m.loading = loading
}

// SetTitle updates the modal title
func (m *InputModal) SetTitle(title string) {
	m.modal.SetTitle(title)
}

func (m *InputModal) SetValue(value string) {
	m.textInput.SetValue(value)
}

func (m *InputModal) Value() string {
	return m.textInput.Value()
}

func (m *InputModal) SetSuggestions(suggestions []string) {
	m.suggestions = suggestions
}

func (m *InputModal) SetAccessoryContent(content string) {
	m.accessoryContent = content
}

func (m *InputModal) ContentWidth() int {
	return m.textInput.Width
}

// Update handles keyboard input - textinput has native clipboard support
func (m *InputModal) Update(msg tea.Msg) tea.Cmd {
	if !m.modal.IsVisible() {
		return nil
	}

	// Handle keyboard input
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		// Forward other messages to textinput for potential handling
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		return cmd
	}

	// Handle common keys (esc) BEFORE passing to textinput
	if m.modal.HandleCommonKeys(keyMsg) {
		return nil
	}

	switch keyMsg.String() {
	case "enter":
		value := m.textInput.Value()
		// Apply transformation if provided (e.g., uppercase for issue keys)
		if m.transformKey != nil {
			value = m.transformKey(value)
		}
		if value != "" && m.onSubmit != nil {
			m.loading = true
			return m.onSubmit(value)
		}
		return nil
	default:
		// Forward all other keys to textinput (handles clipboard, navigation, etc.)
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		return cmd
	}
}

// View renders the modal
func (m *InputModal) View() string {
	refreshTextInputTheme(&m.textInput)
	if !m.modal.IsVisible() {
		return ""
	}

	var content strings.Builder

	// Show loading state
	if m.loading {
		content.WriteString(styles.Subtle.Render("Loading..."))
		content.WriteString("\n")
		m.modal.SetContent(content.String())
		return m.modal.View()
	}

	// Input label
	if m.inputLabel != "" {
		labelStyle := lipgloss.NewStyle().Foreground(styles.ColorYellow)
		content.WriteString(labelStyle.Render(m.inputLabel))
		content.WriteString("\n")
	}

	// Render native text input (with cursor and clipboard support)
	content.WriteString(m.textInput.View())
	content.WriteString("\n")
	if m.accessoryContent != "" {
		content.WriteString(m.accessoryContent)
		content.WriteString("\n")
	}
	if len(m.suggestions) > 0 {
		content.WriteString(styles.Subtle.Render("Tab completes: " + strings.Join(m.suggestions, " · ")))
		content.WriteString("\n")
	}

	// Hint text
	if m.inputHint != "" {
		content.WriteString("\n")
		content.WriteString(styles.Subtle.Render(m.inputHint))
	}

	m.modal.SetContent(content.String())
	return m.modal.View()
}

// Overlay renders the modal on top of base view
func (m *InputModal) Overlay(baseView string) string {
	if !m.modal.IsVisible() {
		return baseView
	}

	// Build and render the modal content
	modalView := m.View()

	// Overlay on base view
	return overlayOnBase(modalView, baseView, m.modal.screenWidth, m.modal.screenHeight)
}
