package widgets

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// Modal provides a reusable modal overlay component
type Modal struct {
	// Display state
	visible      bool
	width        int
	height       int
	screenWidth  int
	screenHeight int

	// Styling
	title         string
	borderColor   lipgloss.Color
	themeAccent   func() lipgloss.Color
	modalWidth    int
	showCloseHint bool
	closeHintText string

	// Content (provided by caller)
	content string
}

// NewModal creates a new modal with custom styling
func NewModal(title string, borderColor lipgloss.Color, width int, showCloseHint bool, closeHintText string) *Modal {
	if width == 0 {
		width = 60 // Default width
	}
	if closeHintText == "" {
		closeHintText = "Esc: Close"
	}

	return &Modal{
		title:         title,
		borderColor:   borderColor,
		modalWidth:    width,
		showCloseHint: showCloseHint,
		closeHintText: closeHintText,
	}
}

// Show opens the modal
func (m *Modal) Show() {
	m.visible = true
}

// Hide closes the modal
func (m *Modal) Hide() {
	m.visible = false
	m.content = ""
}

// IsVisible returns whether the modal is visible
func (m *Modal) IsVisible() bool {
	return m.visible
}

// SetScreenSize updates the screen dimensions for overlay positioning
func (m *Modal) SetScreenSize(width, height int) {
	m.screenWidth = width
	m.screenHeight = height
}

// SetTitle updates the modal title
func (m *Modal) SetTitle(title string) {
	m.title = title
}

// SetContent sets the modal's content area
func (m *Modal) SetContent(content string) {
	m.content = content
}

// SetBorderColor updates the border color
func (m *Modal) SetBorderColor(color lipgloss.Color) {
	m.borderColor = color
	m.themeAccent = nil
}

// HandleCommonKeys handles common modal keyboard shortcuts (esc to close)
// Returns true if the key was handled
func (m *Modal) HandleCommonKeys(msg tea.KeyMsg) bool {
	if !m.visible {
		return false
	}

	switch msg.String() {
	case "esc":
		m.Hide()
		return true
	}
	return false
}

// View renders the modal (just the modal itself, not overlaid)
func (m *Modal) View() string {
	if m.themeAccent != nil {
		m.borderColor = m.themeAccent()
	}
	if !m.visible {
		return ""
	}

	var content strings.Builder

	// Title
	if m.title != "" {
		titleStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(m.borderColor)
		content.WriteString(titleStyle.Render(m.title))
		content.WriteString("\n\n")
	}

	// Content
	content.WriteString(m.content)

	// Close hint
	if m.showCloseHint {
		content.WriteString("\n\n")
		content.WriteString(styles.Subtle.Render(m.closeHintText))
	}

	// Wrap in styled modal box
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.borderColor).
		Padding(1, 2).
		Width(m.modalWidth).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	return modalStyle.Render(content.String())
}

// Overlay renders the modal centered on top of a base view
func (m *Modal) Overlay(baseView string) string {
	if !m.visible {
		return baseView
	}

	modalView := m.View()
	return overlayOnBase(modalView, baseView, m.screenWidth, m.screenHeight)
}

// overlayOnBase is a shared utility for overlaying modal on base view
func overlayOnBase(modal, base string, screenWidth, screenHeight int) string {
	return OverlayModalVertical(modal, base, screenWidth, screenHeight, lipgloss.Center)
}

// OverlayModal is a standalone utility function for overlaying any modal on a base view
// Useful for screens that manage their own modals
func OverlayModal(modal, baseView string, screenWidth, screenHeight int) string {
	return OverlayModalVertical(modal, baseView, screenWidth, screenHeight, lipgloss.Center)
}

// OverlayModalVertical overlays a modal like OverlayModal but controls vertical placement.
// Use lipgloss.Top when the modal height can grow (e.g. autocomplete): centered mode would
// recompute padding and shift the box each frame as content height changes.
func OverlayModalVertical(modal, baseView string, screenWidth, screenHeight int, vertical lipgloss.Position) string {
	if screenWidth <= 0 || screenHeight <= 0 {
		return lipgloss.Place(screenWidth, screenHeight, lipgloss.Center, vertical, modal)
	}

	modalWidth := lipgloss.Width(modal)
	modalHeight := lipgloss.Height(modal)
	left := max((screenWidth-modalWidth)/2, 0)
	top := 0
	if vertical == lipgloss.Center {
		top = max((screenHeight-modalHeight)/2, 0)
	}

	baseLines := strings.Split(baseView, "\n")
	modalLines := strings.Split(modal, "\n")
	output := make([]string, screenHeight)
	for row := range screenHeight {
		baseLine := ""
		if row < len(baseLines) {
			baseLine = ansi.Truncate(baseLines[row], screenWidth, "")
		}
		baseLine += strings.Repeat(" ", max(screenWidth-lipgloss.Width(baseLine), 0))
		if row < top || row >= top+modalHeight {
			output[row] = baseLine
			continue
		}

		modalLine := modalLines[row-top]
		rightStart := left + modalWidth
		output[row] = ansi.Cut(baseLine, 0, left) + modalLine + ansi.Cut(baseLine, rightStart, screenWidth)
	}
	return strings.Join(output, "\n")
}
