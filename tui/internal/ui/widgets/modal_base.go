package widgets

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// ModalConfig defines the configuration for rendering a modal
type ModalConfig struct {
	// Content to display inside the modal
	Content string

	// Width of the modal (0 = auto, based on content)
	Width int

	// Title to display at the top of the modal
	Title string

	// Whether to show a backdrop behind the modal
	ShowBackdrop bool

	// Terminal dimensions (for centering)
	TermWidth  int
	TermHeight int
}

// RenderModal renders a modal with proper styling
// Note: Backdrop functionality removed - use screen-level overlay compositing instead
func RenderModal(config ModalConfig) string {
	// Default width if not specified
	if config.Width == 0 {
		config.Width = 70
	}

	// Build modal content with title
	var modalContent string
	if config.Title != "" {
		title := lipgloss.NewStyle().
			Bold(true).
			Foreground(styles.ColorMauve).
			Render(config.Title)
		modalContent = title + "\n\n" + config.Content
	} else {
		modalContent = config.Content
	}

	// Modal box styling
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(config.Width).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Render modal
	return modalStyle.Render(modalContent)
}

// RenderModalWithFooter renders a modal with a footer containing keybindings
func RenderModalWithFooter(content string, width int, footer string) string {
	// Build modal content with footer
	divider := strings.Repeat("─", width-4) // -4 for padding
	dividerStyle := lipgloss.NewStyle().Foreground(styles.ColorSubtext)

	fullContent := content + "\n" + dividerStyle.Render(divider) + "\n" + footer

	// Use standard modal rendering
	return RenderModal(ModalConfig{
		Content: fullContent,
		Width:   width,
	})
}

// RenderConfirmationDialog renders a yes/no confirmation dialog
func RenderConfirmationDialog(message string, width int) string {
	// Title
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(styles.ColorYellow).
		Render("⚠ Confirmation Required")

	// Message
	messageStyle := lipgloss.NewStyle().
		Foreground(styles.ColorText).
		Width(width - 4).
		Align(lipgloss.Center)

	msg := messageStyle.Render(message)

	// Options
	optionsStyle := lipgloss.NewStyle().
		Foreground(styles.ColorGreen).
		Bold(true)

	options := optionsStyle.Render("Y = Yes  •  N = No  •  ESC = Cancel")

	// Combine
	content := title + "\n\n" + msg + "\n\n" + options

	return RenderModal(ModalConfig{
		Content: content,
		Width:   width,
	})
}

// RenderLoadingModal renders a modal with a loading message
func RenderLoadingModal(message string, width int) string {
	// Spinner character (we'll use a static one since animation is handled elsewhere)
	spinner := "⠋" // Braille spinner character

	spinnerStyle := lipgloss.NewStyle().
		Foreground(styles.ColorYellow).
		Bold(true)

	messageStyle := lipgloss.NewStyle().
		Foreground(styles.ColorText)

	content := spinnerStyle.Render(spinner) + " " + messageStyle.Render(message)

	return RenderModal(ModalConfig{
		Content: content,
		Width:   width,
		Title:   "",
	})
}

// RenderErrorModal renders an error modal with red styling
func RenderErrorModal(title, message string, width int) string {
	// Error icon and title
	errorTitle := lipgloss.NewStyle().
		Bold(true).
		Foreground(styles.ColorRed).
		Render("✖ " + title)

	// Message
	messageStyle := lipgloss.NewStyle().
		Foreground(styles.ColorText).
		Width(width - 4)

	msg := messageStyle.Render(message)

	// Footer
	footer := styles.Subtle.Render("Press any key to close")

	content := errorTitle + "\n\n" + msg + "\n\n" + footer

	return RenderModal(ModalConfig{
		Content: content,
		Width:   width,
	})
}

// RenderSuccessModal renders a success modal with green styling
func RenderSuccessModal(title, message string, width int) string {
	// Success icon and title
	successTitle := lipgloss.NewStyle().
		Bold(true).
		Foreground(styles.ColorGreen).
		Render("✓ " + title)

	// Message
	messageStyle := lipgloss.NewStyle().
		Foreground(styles.ColorText).
		Width(width - 4)

	msg := messageStyle.Render(message)

	// Footer
	footer := styles.Subtle.Render("Press any key to close")

	content := successTitle + "\n\n" + msg + "\n\n" + footer

	return RenderModal(ModalConfig{
		Content: content,
		Width:   width,
	})
}

// CenterModal centers a modal in the terminal
func CenterModal(modal string, termWidth, termHeight int) string {
	lines := strings.Split(modal, "\n")
	height := len(lines)

	// Calculate vertical centering
	topPadding := (termHeight - height) / 2
	if topPadding < 0 {
		topPadding = 0
	}

	var result strings.Builder

	// Add top padding
	for i := 0; i < topPadding; i++ {
		result.WriteString("\n")
	}

	// Add centered content
	for _, line := range lines {
		lineWidth := lipgloss.Width(line)
		leftPadding := (termWidth - lineWidth) / 2
		if leftPadding < 0 {
			leftPadding = 0
		}

		if leftPadding > 0 {
			result.WriteString(strings.Repeat(" ", leftPadding))
		}
		result.WriteString(line)
		result.WriteString("\n")
	}

	return result.String()
}
