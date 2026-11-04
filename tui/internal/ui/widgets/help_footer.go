package widgets

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// KeyBinding represents a single keyboard shortcut
type KeyBinding struct {
	Key         string
	Description string
}

// ModalHint is a compact key/action pair rendered inside modal dialogs.
type ModalHint struct {
	Key         string
	Description string
}

// RenderModalHints renders modal actions with consistent key emphasis.
func RenderModalHints(hints []ModalHint) string {
	keyStyle := lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true)
	descStyle := styles.Subtle
	separator := descStyle.Render("  •  ")
	parts := make([]string, 0, len(hints))
	for _, hint := range hints {
		parts = append(parts, keyStyle.Render(hint.Key)+" "+descStyle.Render(hint.Description))
	}
	return strings.Join(parts, separator)
}

// HelpFooterConfig configures the help footer appearance
type HelpFooterConfig struct {
	Width       int
	KeyBindings []KeyBinding
	StatusInfo  string
}

// RenderHelpFooter renders a styled help footer with keybindings
func RenderHelpFooter(config HelpFooterConfig) string {
	keyStyle := lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(styles.ColorSubtext)

	// Build keybinding lines
	var lines []string
	var currentLine string
	currentWidth := 0
	maxWidth := config.Width - 8 // Account for padding

	sep := descStyle.Render(" • ")

	for i, kb := range config.KeyBindings {
		// Estimate width of this binding
		bindingText := fmt.Sprintf("%s %s", kb.Key, kb.Description)
		bindingWidth := len(bindingText) + 3 // +3 for " • "

		// Check if we need to wrap to next line
		if currentWidth+bindingWidth > maxWidth && currentLine != "" {
			lines = append(lines, currentLine)
			currentLine = ""
			currentWidth = 0
		}

		// Add separator if not first in line
		if currentLine != "" {
			currentLine += sep
		}

		// Add the binding with styling
		binding := fmt.Sprintf("%s %s",
			keyStyle.Render(kb.Key),
			descStyle.Render(kb.Description),
		)
		currentLine += binding
		currentWidth += bindingWidth

		// Add last line if we're at the end
		if i == len(config.KeyBindings)-1 && currentLine != "" {
			lines = append(lines, currentLine)
		}
	}

	// Add status info if provided
	if config.StatusInfo != "" {
		lines = append(lines, "", descStyle.Render(config.StatusInfo))
	}

	// Create footer without background, just with spacing
	footerStyle := lipgloss.NewStyle().
		Width(config.Width).
		Padding(1, 0).
		MarginTop(1)

	helpContent := lipgloss.JoinVertical(lipgloss.Left, lines...)
	return footerStyle.Render(helpContent)
}
