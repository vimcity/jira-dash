package issue_detail

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

func (d *IssueDetail) renderEditModal() string {
	// Calculate responsive modal width
	modalWidth := d.width - 10
	if modalWidth < 60 {
		modalWidth = 60
	}

	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(modalWidth).
		Background(styles.ColorBase)

	var content string
	content += lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render(
		fmt.Sprintf("Edit %s", strings.Title(d.editMode)),
	) + "\n\n"

	// Add helpful hints based on field type
	if d.editMode == "labels" {
		content += lipgloss.NewStyle().Foreground(styles.ColorYellow).Render("Enter labels (comma-separated): ") + "\n"
		content += styles.Subtle.Render("Example: frontend, bug, urgent") + "\n"
	} else if d.editMode == "description" {
		content += lipgloss.NewStyle().Foreground(styles.ColorYellow).Render("Edit description:") + "\n\n"
	} else {
		content += lipgloss.NewStyle().Foreground(styles.ColorYellow).Render(
			fmt.Sprintf("Enter %s: ", d.editMode),
		) + "\n"
	}

	// Display the appropriate editor based on field type
	if d.editMode == "description" {
		content += d.descriptionEditor.View() + "\n"
	} else if d.editMode == "title" {
		content += d.titleEditor.View() + "\n"
	} else {
		content += fmt.Sprintf("> %s_\n", d.editInputValue)
	}

	// Show appropriate controls based on field type
	if d.editMode == "description" {
		content += "\n" + styles.Subtle.Render("Ctrl+S: Save • Alt+Left/Right: Jump words • Alt+Up/Down: Scroll • Esc: Discard (asks to confirm)")
	} else if d.editMode == "title" {
		content += "\n" + styles.Subtle.Render("Enter: Save • Alt+Left/Right: Jump words • Ctrl+A/E: Line start/end • Esc: Discard (asks to confirm)")
	} else {
		content += "\n" + styles.Subtle.Render("Enter: Save • Esc: Discard (asks to confirm)")
	}

	return modalStyle.Render(content)
}

func (d *IssueDetail) renderCommentInputModal() string {
	modalWidth := d.width - 8
	if modalWidth > 100 {
		modalWidth = 100
	}
	if modalWidth < 40 {
		modalWidth = 40
	}
	inputWidth := modalWidth - 6
	if inputWidth < 20 {
		inputWidth = 20
	}
	d.commentInput.SetWidth(inputWidth)
	d.commentInput.SetHeight(10)

	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(modalWidth).
		Background(styles.ColorBase)

	var content string
	content += lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render("Add Comment") + "\n\n"
	content += d.commentInput.View() + "\n\n"
	content += styles.Subtle.Render("Ctrl+S: Post • Enter: New line • Alt+arrows: Navigate words • Esc: Cancel")

	return modalStyle.Render(content)
}

// Helper functions
