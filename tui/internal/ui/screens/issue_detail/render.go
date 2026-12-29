package issue_detail

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/utils"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

func (d *IssueDetail) View() string {
	d.spinner.Style = lipgloss.NewStyle().Foreground(styles.ColorMauve)
	widgets.RefreshTextareaTheme(&d.descriptionEditor)
	d.descriptionEditor.BlurredStyle.Text = lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	if d.width == 0 {
		return "Loading..."
	}

	// Show loading state with spinner
	if d.loading {
		content := styles.PanelTitle.Render(" Issue Details") + "\n\n"
		content += fmt.Sprintf("%s %s\n",
			d.spinner.View(),
			styles.Info.Render("Loading issue..."),
		)
		return content
	}

	// Show error if any
	if d.err != nil {
		content := styles.PanelTitle.Render(" Issue Details") + "\n\n"
		content += styles.Error.Render(fmt.Sprintf("Error loading issue: %v", d.err)) + "\n"
		content += styles.Subtle.Render("Press 'esc' to go back") + "\n"
		return content
	}

	// Show empty state
	if d.issue == nil {
		content := styles.PanelTitle.Render(" Issue Details") + "\n\n"
		content += styles.Error.Render("No issue loaded") + "\n"
		content += styles.Subtle.Render("Press 'esc' to go back") + "\n"
		return content
	}

	if d.showShortcutsOverlay {
		return d.renderShortcutsModal()
	}

	// Render active tab based on activeTab state
	var tabContent string
	switch d.activeTab {
	case "linked":
		tabContent = d.renderLinkedIssuesTab()
	case "attachments":
		tabContent = d.renderAttachmentsTab()
	default:
		// Default to details tab (shows details + comments inline)
		tabContent = d.renderDetailsTab()
	}

	// Render header with issue key, type, and dedicated tab row.
	headerStyle := lipgloss.NewStyle().Foreground(styles.ColorBlue).Bold(true)
	typeBadge := widgets.RenderTypeBadge(d.issue.IssueType)
	issueKey := headerStyle.Render(d.issue.Key)
	if d.issue.Flagged {
		issueKey += " " + lipgloss.NewStyle().Foreground(styles.ColorRed).Bold(true).Render("⚑")
	}
	issueHeader := issueKey + "  " + typeBadge + "\n" + d.renderTabHeader() + "\n"
	if d.notification != nil && d.notification.IsVisible() {
		issueHeader += d.notification.View() + "\n"
	}
	if d.fieldSaving {
		issueHeader += d.spinner.View() + " Saving Jira field…\n"
	}
	issueHeader += "\n"

	// Show comment input modal if active
	if d.showCommentInput {
		baseContent := issueHeader + tabContent + "\n"
		modalOverlay := lipgloss.Place(d.width, d.height, lipgloss.Center, lipgloss.Center, d.renderCommentInputModal())
		baseContent += "\n" + modalOverlay
		return baseContent
	}

	if d.fieldsVisible {
		// Overlay instead of a full-screen blank block: the issue stays
		// visible behind the popup so you never lose your place.
		return widgets.OverlayModal(d.renderEditableFields(), issueHeader+tabContent+"\n", d.width, d.height)
	}

	// Show autocomplete modal if active
	if d.autocomplete.IsVisible() {
		baseContent := issueHeader + tabContent + "\n"
		modalOverlay := lipgloss.Place(d.width, 15, lipgloss.Center, lipgloss.Top, d.autocomplete.View())
		baseContent += "\n" + modalOverlay
		return baseContent
	}

	// Confirmation dialog for discarding an in-progress edit (Esc while editing)
	if d.confirmDiscardEdit {
		baseContent := issueHeader + tabContent + "\n"
		modalOverlay := lipgloss.Place(
			d.width, d.height, lipgloss.Center, lipgloss.Center,
			widgets.RenderConfirmationDialog("You're editing. Are you sure you want to do this?", 54),
		)
		return baseContent + "\n" + modalOverlay
	}

	// Show modals if active
	baseContentHeader := issueHeader + tabContent + "\n"

	if d.subtasksModal.IsVisible() {
		return widgets.OverlayModal(d.subtasksModal.View(), baseContentHeader, d.width, d.height)
	}

	if d.transitionModal.IsVisible() {
		modalOverlay := lipgloss.Place(d.width, 15, lipgloss.Center, lipgloss.Top, d.transitionModal.View())
		return baseContentHeader + "\n" + modalOverlay
	}

	if d.fixVersionsModal.IsVisible() {
		modalOverlay := lipgloss.Place(d.width, 20, lipgloss.Center, lipgloss.Top, d.fixVersionsModal.View())
		return baseContentHeader + "\n" + modalOverlay
	}

	if d.labelsModal.IsVisible() {
		return widgets.OverlayModal(d.labelsModal.View(), baseContentHeader, d.width, d.height)
	}

	if d.componentsModal.IsVisible() {
		return widgets.OverlayModal(d.componentsModal.View(), baseContentHeader, d.width, d.height)
	}

	if d.epicModal.IsVisible() {
		modalOverlay := lipgloss.Place(d.width, 22, lipgloss.Center, lipgloss.Top, d.epicModal.View())
		return baseContentHeader + "\n" + modalOverlay
	}

	if d.sprintModal.IsVisible() {
		modalOverlay := lipgloss.Place(d.width, 20, lipgloss.Center, lipgloss.Top, d.sprintModal.View())
		return baseContentHeader + "\n" + modalOverlay
	}

	// Apply scrolling to the content
	// Calculate available height (total height - header - footer)
	headerLines := 3 // Issue key header + tab header + blank line
	footerLines := 2 // Help text + blank line
	availableHeight := d.height - headerLines - footerLines
	if availableHeight < 5 {
		availableHeight = 5
	}

	// Split content into lines and apply scroll offset
	contentLines := strings.Split(tabContent, "\n")

	// Jump to the comment the inbox opened us on, once its line position is
	// known. View already mutates scrollOffset for clamping, so this follows
	// the existing pattern.
	if d.focusCommentID != "" && !d.focusScrollDone {
		if start, ok := d.commentLineStarts[d.focusCommentID]; ok {
			d.scrollOffset = start - 1
			if d.scrollOffset < 0 {
				d.scrollOffset = 0
			}
			d.focusScrollDone = true
		}
	}

	// Apply scroll offset
	if d.scrollOffset > len(contentLines)-availableHeight {
		d.scrollOffset = len(contentLines) - availableHeight
		if d.scrollOffset < 0 {
			d.scrollOffset = 0
		}
	}

	// Get the visible lines
	endLine := d.scrollOffset + availableHeight
	if endLine > len(contentLines) {
		endLine = len(contentLines)
	}

	visibleLines := contentLines[d.scrollOffset:endLine]

	// Add scroll padding if needed
	for len(visibleLines) < availableHeight && len(visibleLines) < len(contentLines) {
		visibleLines = append(visibleLines, "")
	}

	scrolledContent := strings.Join(visibleLines, "\n")

	// Build final content with tab header
	return issueHeader + scrolledContent
}

func (d *IssueDetail) renderDetailsTab() string {
	if d.issue == nil {
		return ""
	}

	var lines []string

	// Show edit modal if in edit mode
	if d.editMode != "" {
		return d.renderEditModal()
	}

	// Summary/Title with app name extraction and color coding
	appName, cleanSummary := formatSummaryWithApp(d.issue.Summary)

	// Build summary line: KEY [AppName] SummaryText — the ticket key always
	// sits next to the title so the issue being viewed is never ambiguous.
	summaryStyle := lipgloss.NewStyle().Foreground(styles.ColorText)
	keyLine := lipgloss.NewStyle().Foreground(styles.ColorBlue).Bold(true).Render(d.issue.Key) + "  "
	var summaryLine string
	if appName != "" {
		// App name is already formatted with color
		summaryLine = keyLine + appName + "  " + summaryStyle.Render(cleanSummary)
	} else {
		summaryLine = keyLine + summaryStyle.Render(d.issue.Summary)
	}

	lines = append(lines, summaryLine)
	lines = append(lines, "")

	// Metadata row: Status, Priority, Story Points
	var metaItems []string

	// Status badge with icon
	statusIcon := "󰄰" // To Do
	statusColor := styles.ColorSubtext
	switch {
	case d.issue.Status.IsDoneLike():
		statusIcon = "󰗠" // Done
		statusColor = styles.ColorGreen
	case d.issue.Status.IsInProgressLike():
		statusIcon = "󰡖" // In Progress
		statusColor = styles.ColorYellow
	case d.issue.Status.IsInReviewLike():
		statusIcon = "◎" // In Review
		statusColor = styles.ColorTeal
	}
	statusBadge := lipgloss.NewStyle().
		Foreground(statusColor).
		Background(styles.ColorMantle).
		Padding(0, 1).
		Render(fmt.Sprintf("%s %s", statusIcon, d.issue.Status.Name))
	metaItems = append(metaItems, statusBadge)

	if d.issue.Flagged {
		flaggedBadge := lipgloss.NewStyle().
			Foreground(styles.ColorRed).
			Background(styles.ColorMantle).
			Padding(0, 1).
			Bold(true).
			Render("⚑ Flagged")
		metaItems = append(metaItems, flaggedBadge)
	}

	// Priority badge
	if d.issue.Priority != nil {
		priorityColor := styles.ColorSubtext
		priorityIcon := ""
		switch d.issue.Priority.Name {
		case "Highest", "Blocker":
			priorityColor = styles.ColorRed
			priorityIcon = "󰀨"
		case "High":
			priorityColor = styles.ColorRed
			priorityIcon = "󰀦"
		case "Medium":
			priorityColor = styles.ColorYellow
			priorityIcon = "󰀧"
		case "Low", "Lowest":
			priorityColor = styles.ColorBlue
			priorityIcon = "󰀥"
		}
		priorityBadge := lipgloss.NewStyle().
			Foreground(priorityColor).
			Background(styles.ColorMantle).
			Padding(0, 1).
			Render(fmt.Sprintf("%s %s", priorityIcon, d.issue.Priority.Name))
		metaItems = append(metaItems, priorityBadge)
	}

	// Story Points badge
	if d.issue.StoryPoints != nil {
		pointsColor := styles.ColorSubtext
		switch *d.issue.StoryPoints {
		case 1, 2:
			pointsColor = styles.ColorBlue
		case 3, 5:
			pointsColor = styles.ColorYellow
		default:
			if *d.issue.StoryPoints >= 8 {
				pointsColor = styles.ColorRed
			}
		}
		pointsBadge := lipgloss.NewStyle().
			Foreground(pointsColor).
			Background(styles.ColorMantle).
			Padding(0, 1).
			Bold(true).
			Render(fmt.Sprintf(" %d points", *d.issue.StoryPoints))
		metaItems = append(metaItems, pointsBadge)
	}

	lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Left, metaItems...))
	lines = append(lines, "")

	// Labels as badges
	if len(d.issue.Labels) > 0 {
		var labelBadges []string
		for _, label := range d.issue.Labels {
			badge := lipgloss.NewStyle().
				Foreground(styles.ColorMauve).
				Background(styles.ColorMantle).
				Padding(0, 1).
				Render(fmt.Sprintf("󰓹 %s", label))
			labelBadges = append(labelBadges, badge)
		}
		lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Left, labelBadges...))
		lines = append(lines, "")
	}

	valueStyle := lipgloss.NewStyle().Foreground(styles.ColorTeal)
	labelStyle := lipgloss.NewStyle().Foreground(styles.ColorSubtext)

	metadataRows := []string{}
	if d.issue.SprintName != "" {
		metadataRows = append(metadataRows, "  "+labelStyle.Render("Sprint: ")+valueStyle.Render(d.issue.SprintName))
	} else {
		metadataRows = append(metadataRows, "  "+labelStyle.Render("Sprint: ")+styles.Subtle.Render("None"))
	}

	epicValue := styles.Subtle.Render("None")
	if strings.EqualFold(d.issue.IssueType.Name, "Epic") {
		epicValue = styles.Subtle.Render("— (this issue is an Epic)")
	} else if d.issue.EpicKey != "" {
		if d.issue.EpicName != "" {
			epicValue = valueStyle.Render(d.issue.EpicKey + " — " + d.issue.EpicName)
		} else {
			epicValue = valueStyle.Render(d.issue.EpicKey)
		}
	}
	metadataRows = append(metadataRows, "  "+labelStyle.Render("Epic: ")+epicValue)

	assigneeValue := styles.Subtle.Render("Unassigned")
	if d.issue.Assignee != nil {
		assigneeValue = valueStyle.Render(d.issue.Assignee.DisplayName)
	}
	metadataRows = append(metadataRows, "  "+labelStyle.Render("Assignee: ")+assigneeValue)
	metadataRows = append(metadataRows, "  "+labelStyle.Render("Reporter: ")+valueStyle.Render(d.issue.Reporter.DisplayName))
	for _, field := range []struct{ label, value string }{
		{"Found in Build", d.issue.FoundInBuild},
		{"Fixed in Build", d.issue.FixedInBuild},
		{"Verified in Build", d.issue.VerifiedInBuild},
	} {
		if strings.TrimSpace(field.value) != "" {
			metadataRows = append(metadataRows, "  "+labelStyle.Render(field.label+": ")+valueStyle.Render(field.value))
		}
	}
	metadataRows = append(metadataRows, fmt.Sprintf("  %s%s (%s)",
		labelStyle.Render("Created: "),
		d.issue.Created.Format("Jan 2, 2006 15:04"),
		formatTimeAgo(d.issue.Created),
	))
	metadataRows = append(metadataRows, fmt.Sprintf("  %s%s (%s)",
		labelStyle.Render("Updated: "),
		d.issue.Updated.Format("Jan 2, 2006 15:04"),
		formatTimeAgo(d.issue.Updated),
	))

	fixVersionsValue := styles.Subtle.Render("-")
	if len(d.issue.FixVersions) > 0 {
		var versionNames []string
		for _, v := range d.issue.FixVersions {
			versionNames = append(versionNames, v.Name)
		}
		fixVersionsValue = valueStyle.Render(strings.Join(versionNames, ", "))
	}
	metadataRows = append(metadataRows, "  "+labelStyle.Render("Fix Versions: ")+fixVersionsValue)

	componentsValue := styles.Subtle.Render("-")
	if len(d.issue.Components) > 0 {
		componentsValue = lipgloss.NewStyle().Foreground(styles.ColorBlue).Render(strings.Join(d.issue.Components, ", "))
	}
	metadataRows = append(metadataRows, "  "+labelStyle.Render("Components: ")+componentsValue)

	lines = append(lines, metadataRows...)
	lines = append(lines, "")

	// Description
	if d.issue.Description != "" {
		lines = append(lines, lipgloss.NewStyle().Bold(true).Foreground(styles.ColorRed).Render("Description"))
		lines = append(lines, "")

		// Render description with formatting
		maxWidth := contentMaxWidth(d.width, 6)
		descLines := renderFormattedText(d.issue.Description, maxWidth)
		lines = append(lines, descLines...)
		lines = append(lines, "")
	}

	// Comments section below description
	lines = append(lines, lipgloss.NewStyle().Bold(true).Foreground(styles.ColorRed).Render(fmt.Sprintf("Comments (%d)", len(d.comments))))
	lines = append(lines, "")

	if d.loadingComments {
		lines = append(lines, styles.Subtle.Render("Loading comments..."))
	} else if len(d.comments) == 0 {
		lines = append(lines, styles.Subtle.Render("No comments yet. Press 'c' to add one."))
	} else {
		// Render comments
		if d.commentLineStarts == nil {
			d.commentLineStarts = make(map[string]int, len(d.comments))
		}
		for i, comment := range d.comments {
			// Record where each comment starts so the inbox hand-off can scroll
			// straight to the one the user came from.
			d.commentLineStarts[comment.ID] = len(lines)

			// Author and time
			authorStyle := lipgloss.NewStyle().Foreground(styles.ColorTeal).Bold(true)
			timeAgo := formatTimeAgo(comment.Created)
			header := fmt.Sprintf("%s • %s", authorStyle.Render(comment.Author.DisplayName), timeAgo)

			// Comment body with formatting
			maxWidth := contentMaxWidth(d.width, 4)
			bodyLines := renderFormattedText(comment.Body, maxWidth)
			block := append([]string{header}, bodyLines...)

			// Mark the comment we were opened for with a teal bar until the
			// user scrolls away.
			if comment.ID == d.focusCommentID {
				bar := lipgloss.NewStyle().Foreground(styles.ColorTeal).Render("▌ ")
				for j := range block {
					block[j] = bar + block[j]
				}
			}
			lines = append(lines, block...)

			// Separator between comments
			if i < len(d.comments)-1 {
				lines = append(lines, "")
				lines = append(lines, styles.Subtle.Render(strings.Repeat("─", d.width-4)))
				lines = append(lines, "")
			}
		}
	}

	// Add extra spacing after comments before footer
	lines = append(lines, "")

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderTabHeader renders the tab navigation header with shortcuts
func (d *IssueDetail) renderTabHeader() string {
	tabs := []struct {
		key   string
		label string
		icon  string
		hint  string
	}{
		{"details", "Details", "󰈙", "1"},
		{"linked", "Linked", "󱦠", "2"},
		{"attachments", "Files", "󰏢", "3"},
	}

	var tabStrings []string
	for _, tab := range tabs {
		hintStyle := lipgloss.NewStyle().Foreground(styles.ColorSubtext)
		if d.activeTab == tab.key {
			hintStyle = lipgloss.NewStyle().Foreground(styles.ColorBase).Faint(true)
		}
		label := tab.icon + " " + tab.label + " " + hintStyle.Render(tab.hint)
		if d.activeTab == tab.key {
			activeTab := lipgloss.NewStyle().
				Background(styles.ColorBlue).
				Foreground(styles.ColorBase).
				Bold(true).
				Padding(0, 2).
				Render(label)
			tabStrings = append(tabStrings, activeTab)
		} else {
			inactiveTab := lipgloss.NewStyle().
				Foreground(styles.ColorSubtext).
				Background(styles.ColorMantle).
				Padding(0, 2).
				Render(label)
			tabStrings = append(tabStrings, inactiveTab)
		}
	}

	tabBar := strings.Join(tabStrings, "")
	return tabBar
}

// formatSummaryWithApp extracts app name from summary and returns both formatted
func formatSummaryWithApp(summary string) (string, string) {
	return utils.FormatSummaryWithAppGlobal(summary)
}
