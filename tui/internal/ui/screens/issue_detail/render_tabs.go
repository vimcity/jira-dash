package issue_detail

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

func (d *IssueDetail) renderCommentsTab() string {
	var lines []string

	// Show comment input modal if active
	if d.showCommentInput {
		return d.renderCommentInputModal()
	}

	lines = append(lines, lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("Comments (%d)", len(d.comments))))
	lines = append(lines, "")

	if d.loadingComments {
		lines = append(lines, styles.Subtle.Render("Loading comments..."))
		return lipgloss.JoinVertical(lipgloss.Left, lines...)
	}

	if len(d.comments) == 0 {
		lines = append(lines, styles.Subtle.Render("No comments yet. Press 'c' to add one."))
		return lipgloss.JoinVertical(lipgloss.Left, lines...)
	}

	// Render comments
	for i, comment := range d.comments {
		// Author and time
		authorStyle := lipgloss.NewStyle().Foreground(styles.ColorTeal).Bold(true)
		timeAgo := formatTimeAgo(comment.Created)
		header := fmt.Sprintf("%s • %s", authorStyle.Render(comment.Author.DisplayName), timeAgo)
		lines = append(lines, header)

		// Comment body with formatting
		maxWidth := contentMaxWidth(d.width, 4)
		bodyLines := renderFormattedText(comment.Body, maxWidth)
		lines = append(lines, bodyLines...)

		// Separator between comments
		if i < len(d.comments)-1 {
			lines = append(lines, "")
			lines = append(lines, styles.Subtle.Render(strings.Repeat("─", d.width-4)))
			lines = append(lines, "")
		}
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func (d *IssueDetail) renderSubtasksTab() string {
	var lines []string

	// Show input modal if in input mode
	if d.subtaskInputMode == "create" {
		modalStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(styles.ColorGreen).
			Padding(1, 2).
			Width(60).
			Background(styles.ColorBase)

		var content string
		content += lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true).Render("Create new subtask:") + "\n\n"
		content += d.subtaskCreateInput.View() + "\n\n"
		content += styles.Subtle.Render("Enter: Create • Esc: Cancel")
		return modalStyle.Render(content)
	}

	// Note: "assign" mode now uses autocomplete widget, not manual input

	// Title
	lines = append(lines, lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render(
		fmt.Sprintf("Subtasks (%d)", len(d.subtasksData)),
	))
	lines = append(lines, "")

	// Show loading state
	if d.subtasksLoading {
		lines = append(lines, styles.Subtle.Render("Loading subtasks..."))
		return lipgloss.JoinVertical(lipgloss.Left, lines...)
	}

	// Show error if any
	if d.subtasksErr != nil {
		lines = append(lines, styles.Error.Render(fmt.Sprintf("Error loading subtasks: %v", d.subtasksErr)))
		lines = append(lines, "")
		return lipgloss.JoinVertical(lipgloss.Left, lines...)
	}

	// Show subtasks
	if len(d.subtasksData) == 0 {
		lines = append(lines, styles.Subtle.Render("No subtasks found"))
		lines = append(lines, "")
	} else {
		for idx, subtask := range d.subtasksData {
			// Status indicator with color
			statusIcon := "󰄰" // To Do
			statusColor := styles.ColorSubtext
			switch {
			case subtask.Status.IsDoneLike():
				statusIcon = "󰗠" // Done
				statusColor = styles.ColorGreen
			case subtask.Status.IsInProgressLike():
				statusIcon = "󰡖" // In Progress
				statusColor = styles.ColorYellow
			case subtask.Status.IsInReviewLike():
				statusIcon = "◎" // In Review
				statusColor = styles.ColorTeal
			}

			// Key styling
			keyStyle := lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true)

			// Assignee with color
			assignee := "Unassigned"
			assigneeColor := styles.ColorSubtext
			if subtask.Assignee != nil {
				assignee = "@" + subtask.Assignee.DisplayName
				if len(assignee) > 25 {
					assignee = assignee[:22] + "..."
				}
				assigneeColor = styles.ColorTeal
			}

			// Status name with color
			statusNameStyle := lipgloss.NewStyle().Foreground(statusColor)

			// Build the line
			line := fmt.Sprintf("%s %s %s",
				lipgloss.NewStyle().Foreground(statusColor).Render(statusIcon),
				keyStyle.Render(subtask.Key),
				subtask.Summary,
			)

			// Add status and assignee on second line
			secondLine := fmt.Sprintf("   %s  •  %s",
				statusNameStyle.Render(subtask.Status.Name),
				lipgloss.NewStyle().Foreground(assigneeColor).Render(assignee),
			)

			// Apply cursor background if selected
			if idx == d.subtasksCursor {
				line = lipgloss.NewStyle().Background(styles.ColorMantle).Padding(0, 1).Render(line)
				secondLine = lipgloss.NewStyle().Background(styles.ColorMantle).Padding(0, 1).Render(secondLine)
			} else {
				line = "  " + line
				secondLine = "  " + secondLine
			}

			lines = append(lines, line)
			lines = append(lines, secondLine)
			if idx < len(d.subtasksData)-1 {
				lines = append(lines, "")
			}
		}
		lines = append(lines, "")
	}

	// Add new subtask option
	addText := lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true).Render("[+]") + " Add new subtask"
	if d.subtasksCursor == len(d.subtasksData) {
		addText = lipgloss.NewStyle().Background(styles.ColorMantle).Padding(0, 1).Render(addText)
	} else {
		addText = "  " + addText
	}
	lines = append(lines, addText)

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderAttachmentsTab renders the attachments tab with cached file links and
// inline image preview support.
func (d *IssueDetail) renderAttachmentsTab() string {
	var lines []string

	if d.issue == nil {
		return styles.Subtle.Render("No issue loaded")
	}

	// Get attachments from issue
	attachments := d.issue.Attachments

	lines = append(lines, lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render(
		fmt.Sprintf("Attachments (%d)", len(attachments)),
	))
	lines = append(lines, "")

	if len(attachments) == 0 {
		lines = append(lines, styles.Subtle.Render("No attachments"))
		return lipgloss.JoinVertical(lipgloss.Left, lines...)
	}

	// Show inline preview if we have one
	if d.attachmentPreviewLoading {
		lines = append(lines, styles.Subtle.Render("Loading image preview..."), "")
	}
	if len(d.attachmentPreview) > 0 {
		if isKittyTerminal() {
			lines = append(lines, renderKittyImage(d.attachmentPreview), "")
		} else {
			lines = append(lines, styles.Subtle.Render("Preview: image requires Kitty terminal"), "")
		}
	}

	// Show attachments as file:// links for Rex
	for idx, attachment := range attachments {
		// Format file size
		var sizeStr string
		size := attachment.Size
		if size < 1024 {
			sizeStr = fmt.Sprintf("%d B", size)
		} else if size < 1024*1024 {
			sizeStr = fmt.Sprintf("%.1f KB", float64(size)/1024)
		} else {
			sizeStr = fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
		}

		// Determine if it's an image
		isImage := strings.HasPrefix(attachment.MimeType, "image/")
		var icon string
		if isImage {
			icon = "🖼 "
		} else {
			icon = "📎 "
		}

		// Build the filename + size line
		filenameStyle := lipgloss.NewStyle().Foreground(styles.ColorTeal).Bold(true)
		if idx == d.attachmentsCursor {
			filenameStyle = filenameStyle.Background(styles.ColorMantle).Padding(0, 1)
		}

		line := fmt.Sprintf("%s%s  %s  %s",
			icon,
			filenameStyle.Render(attachment.Filename),
			styles.Subtle.Render(sizeStr),
			styles.Subtle.Render(attachment.MimeType),
		)
		lines = append(lines, line)

		// Show cached file path if available
		if cachePath, ok := d.attachmentCachePaths[idx]; ok && fileExists(cachePath) {
			if idx == d.attachmentsCursor {
				// Cursor line: highlight the cached path
				hint := lipgloss.NewStyle().Foreground(styles.ColorMauve).Render(cachePath)
				lines = append(lines, "   "+hint)
			} else {
				lines = append(lines, "   "+styles.Subtle.Render("Cached: "+cachePath))
			}
		}

		// Show action hints
		if idx == d.attachmentsCursor {
			if isImage {
				hint := styles.Subtle.Render("  Enter: inline preview • Ctrl+O: Preview • d: browser")
				lines = append(lines, hint)
			} else if _, ok := d.attachmentCachePaths[idx]; ok {
				hint := styles.Subtle.Render("  Ctrl+O: open • d: browser")
				lines = append(lines, hint)
			}
		}

		if idx < len(attachments)-1 {
			lines = append(lines, "")
		}
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// fileExists checks if a file exists on disk.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
