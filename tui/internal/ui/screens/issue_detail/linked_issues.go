package issue_detail

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/messages"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

// selectedLinkedIssue returns the highlighted link on the linked tab, if any.
func (d *IssueDetail) selectedLinkedIssue() (api.IssueLink, bool) {
	if d.activeTab != "linked" || d.issue == nil || len(d.linkedIssuesData) == 0 {
		return api.IssueLink{}, false
	}
	i := d.linkedIssuesCursor
	if i < 0 || i >= len(d.linkedIssuesData) {
		return api.IssueLink{}, false
	}
	return d.linkedIssuesData[i], true
}

// renderLinkedIssuesTab renders the linked issues tab
func (d *IssueDetail) renderLinkedIssuesTab() string {
	var lines []string

	// Show link modal if active
	if d.showLinkModal {
		return d.renderLinkModal()
	}

	lines = append(lines, lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render(
		fmt.Sprintf("Linked Issues (%d)", len(d.linkedIssuesData)),
	))
	lines = append(lines, "")

	// Show error if any
	if d.linkedIssuesErr != nil {
		lines = append(lines, styles.Error.Render(fmt.Sprintf("Error loading linked issues: %v", d.linkedIssuesErr)))
		lines = append(lines, "")
		return lipgloss.JoinVertical(lipgloss.Left, lines...)
	}

	// Show no issues state
	if len(d.linkedIssuesData) == 0 {
		lines = append(lines, styles.Subtle.Render("No linked issues. Press 'l' to create a link."))
		return lipgloss.JoinVertical(lipgloss.Left, lines...)
	}

	// Render linked issues
	for i, link := range d.linkedIssuesData {
		// Highlight selected issue
		isSelected := i == d.linkedIssuesCursor

		// Link type badge - always yellow/teal
		linkTypeBadge := fmt.Sprintf("[%s]", link.LinkType)
		linkTypeStyle := lipgloss.NewStyle().
			Foreground(styles.ColorTeal).
			Bold(true)

		// Issue key - highlight if selected
		keyStyle := lipgloss.NewStyle()
		if isSelected {
			keyStyle = keyStyle.Foreground(styles.ColorGreen).Bold(true)
		} else {
			keyStyle = keyStyle.Foreground(styles.ColorMauve)
		}

		// Status badge if available
		statusStr := ""
		if link.LinkedIssueStatus != nil {
			statusStyle := getStatusStyle(*link.LinkedIssueStatus)
			statusStr = " " + statusStyle.Render(fmt.Sprintf("(%s)", *link.LinkedIssueStatus))
		}

		// Summary if available
		summaryStr := ""
		if link.LinkedIssueSummary != nil {
			summaryStr = " " + *link.LinkedIssueSummary
		}

		// Build line with proper alignment
		line := fmt.Sprintf("%s %s%s%s",
			linkTypeStyle.Render(linkTypeBadge),
			keyStyle.Render(link.LinkedIssueKey),
			statusStr,
			summaryStr,
		)

		// Apply selection background
		if isSelected {
			line = lipgloss.NewStyle().
				Background(styles.ColorMantle).
				Padding(0, 1).
				Render(line)
		}

		lines = append(lines, line)

		// Separator
		if i < len(d.linkedIssuesData)-1 {
			lines = append(lines, "")
		}
	}

	lines = append(lines, "")
	lines = append(lines, styles.Subtle.Render("l create · j/k move · d unlink · enter browser · v open here · c copy key · C copy link"))

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderLinkModal renders the modal for creating a new link
func (d *IssueDetail) renderLinkModal() string {
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorGreen).
		Padding(1, 2).
		Width(70).
		Background(styles.ColorBase)

	var content strings.Builder
	content.WriteString(lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true).Render("Link Issue") + "\n\n")

	labelStyle := lipgloss.NewStyle().Foreground(styles.ColorYellow)

	content.WriteString(labelStyle.Render("Issue Key:") + "\n")
	content.WriteString(d.linkInput.View() + "\n\n")

	content.WriteString(labelStyle.Render("Link Type:") + "\n")
	content.WriteString(d.linkTypePicker.View())

	content.WriteString("\n")
	content.WriteString(styles.Subtle.Render("Tab: next field · ↑↓: pick type · Tab on type: fill · Enter: link · Esc: cancel"))

	return modalStyle.Render(content.String())
}

func (d *IssueDetail) resetLinkModal() {
	d.showLinkModal = false
	d.linkModalFocus = 0
	d.linkInput.Reset()
	d.linkTypePicker.Reset()
}

func (d *IssueDetail) loadLinkTypes() tea.Cmd {
	return func() tea.Msg {
		choices, err := d.apiClient.GetIssueLinkTypes()
		return linkTypesLoadedMsg{choices: choices, err: err}
	}
}

// loadLinkedIssues loads linked issues for the current issue
func (d *IssueDetail) loadLinkedIssues(issueKey string) tea.Cmd {
	return func() tea.Msg {
		linkedIssues, err := d.apiClient.GetLinkedIssues(issueKey)
		return messages.LinkedIssuesLoadedMsg{
			LinkedIssues: linkedIssues,
			Err:          err,
		}
	}
}

// linkIssues creates a link between two issues
func (d *IssueDetail) linkIssues(issueKey, linkedIssueKey, linkType string) tea.Cmd {
	return func() tea.Msg {
		issue, err := d.apiClient.LinkIssues(issueKey, linkedIssueKey, linkType)
		return messages.IssueLinkedMsg{
			Issue: issue,
			Err:   err,
		}
	}
}

// unlinkIssues removes a link between two issues
func (d *IssueDetail) unlinkIssues(issueKey, linkedIssueKey string) tea.Cmd {
	return func() tea.Msg {
		err := d.apiClient.UnlinkIssues(issueKey, linkedIssueKey)
		return messages.IssueUnlinkedMsg{
			IssueKey:       issueKey,
			LinkedIssueKey: linkedIssueKey,
			Err:            err,
		}
	}
}

func (d *IssueDetail) submitLinkModal() (tea.Model, tea.Cmd) {
	issueKey := strings.TrimSpace(d.linkInput.Value())
	if issueKey == "" || d.issue == nil {
		return d, nil
	}
	linkType, ok := d.linkTypePicker.ResolvedChoice()
	if !ok {
		return d, nil
	}
	d.resetLinkModal()
	return d, d.linkIssues(d.issue.Key, issueKey, linkType)
}

func (d *IssueDetail) focusLinkModalField(focus int) tea.Cmd {
	d.linkModalFocus = focus
	if focus == 0 {
		d.linkTypePicker.Blur()
		return d.linkInput.Focus()
	}
	d.linkInput.Blur()
	return d.linkTypePicker.Focus()
}

// handleLinkModalInput handles keyboard input in the link modal
func (d *IssueDetail) handleLinkModalInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			d.resetLinkModal()
			return d, nil

		case "tab":
			if d.linkModalFocus == 0 {
				if strings.TrimSpace(d.linkInput.Value()) == "" {
					return d, nil
				}
				return d, d.focusLinkModalField(1)
			}
			d.linkTypePicker.AcceptSuggestion()
			return d, nil

		case "shift+tab":
			if d.linkModalFocus == 1 {
				return d, d.focusLinkModalField(0)
			}
			return d, d.focusLinkModalField(1)

		case "enter":
			if d.linkModalFocus == 0 {
				if strings.TrimSpace(d.linkInput.Value()) == "" {
					return d, nil
				}
				return d, d.focusLinkModalField(1)
			}
			return d.submitLinkModal()

		case "up":
			if d.linkModalFocus == 1 {
				d.linkTypePicker.MoveUp()
			}
			return d, nil

		case "down":
			if d.linkModalFocus == 1 {
				d.linkTypePicker.MoveDown()
			}
			return d, nil

		default:
			if d.linkModalFocus == 0 {
				_, cmd := d.linkInput.Update(msg)
				return d, cmd
			}
			return d, d.linkTypePicker.Update(msg)
		}
	default:
		if d.linkModalFocus == 0 {
			_, cmd := d.linkInput.Update(msg)
			return d, cmd
		}
		return d, d.linkTypePicker.Update(msg)
	}
}

// getStatusStyle returns a style for the given status name.
func getStatusStyle(status string) lipgloss.Style {
	return widgets.StatusStyle(api.Status{Name: status})
}
