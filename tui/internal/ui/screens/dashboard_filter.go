package screens

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/utils"
)

// handleFilterModalInput processes keyboard input when the dashboard filter modal is open.
// Returns a Cmd to execute (may be nil).
func (d *Dashboard) handleFilterModalInput(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		d.showFilterModal = false
		d.filterMode = ""
		d.filterInputValue = ""
		return nil

	case "tab", "shift+tab", "down", "up":
		direction := 1
		if msg.String() == "shift+tab" || msg.String() == "up" {
			direction = -1
		}

		modes := []string{"summary", "status", "issueType", "assignee", "reporter", "labels"}
		currentIdx := 0
		for idx, mode := range modes {
			if mode == d.filterMode {
				currentIdx = idx
				break
			}
		}

		nextIdx := (currentIdx + direction + len(modes)) % len(modes)
		d.filterMode = modes[nextIdx]

		// Load the current applied value into the input box
		switch d.filterMode {
		case "summary":
			d.filterInputValue = d.filterValue
		case "status":
			d.filterInputValue = d.statusFilter
		case "issueType":
			d.filterInputValue = d.issueTypeFilter
		case "assignee":
			d.filterInputValue = d.assigneeFilter
		case "reporter":
			d.filterInputValue = d.reporterFilter
		case "labels":
			d.filterInputValue = d.labelsFilter
		}
		return nil

	case "enter":
		// Apply filter for the current mode
		switch d.filterMode {
		case "summary":
			d.filterValue = d.filterInputValue
		case "status":
			d.statusFilter = d.filterInputValue
		case "issueType":
			d.issueTypeFilter = d.filterInputValue
		case "assignee":
			d.assigneeFilter = d.filterInputValue
		case "reporter":
			d.reporterFilter = d.filterInputValue
		case "labels":
			d.labelsFilter = d.filterInputValue
		}
		d.refreshCombinedIssuesTable()
		d.showFilterModal = false
		d.filterInputValue = ""
		d.filterMode = ""
		return nil

	case "backspace":
		if len(d.filterInputValue) > 0 {
			// Remove last rune (safe for multi-byte chars)
			runes := []rune(d.filterInputValue)
			d.filterInputValue = string(runes[:len(runes)-1])
		}
		return nil

	default:
		// Append single printable character
		if len(msg.String()) == 1 {
			d.filterInputValue += msg.String()
		}
		return nil
	}
}

// issueMatchesFilters returns true when an issue passes all active dashboard filters.
func (d *Dashboard) issueMatchesFilters(issue api.Issue) bool {
	// Summary / key filter
	if d.filterValue != "" {
		if !utils.FuzzyMatch(issue.Summary, d.filterValue) &&
			!utils.FuzzyMatch(issue.Key, d.filterValue) {
			return false
		}
	}

	// Status filter
	if d.statusFilter != "" {
		if !utils.FuzzyMatch(issue.Status.Name, d.statusFilter) {
			return false
		}
	}

	// Issue type filter
	if d.issueTypeFilter != "" && !utils.FuzzyMatch(issue.IssueType.Name, d.issueTypeFilter) {
		return false
	}
	if d.assigneeFilter != "" {
		assignee := "unassigned"
		if issue.Assignee != nil {
			assignee = issue.Assignee.DisplayName
		}
		if !utils.FuzzyMatch(assignee, d.assigneeFilter) {
			return false
		}
	}
	if d.reporterFilter != "" && !utils.FuzzyMatch(issue.Reporter.DisplayName, d.reporterFilter) {
		return false
	}
	if d.labelsFilter != "" {
		matched := false
		for _, label := range issue.Labels {
			if utils.FuzzyMatch(label, d.labelsFilter) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	return true
}

// renderFilterModal renders the dashboard filter modal overlay.
func (d *Dashboard) renderFilterModal() string {
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(50).
		Background(styles.ColorBase)

	var content string
	content += lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render("Filter Issues") + "\n\n"

	type modeRow struct {
		label   string
		mode    string
		current string
	}

	rows := []modeRow{
		{"Summary/Key", "summary", d.filterValue},
		{"Status", "status", d.statusFilter},
		{"Issue Type", "issueType", d.issueTypeFilter},
		{"Assignee", "assignee", d.assigneeFilter},
		{"Reporter", "reporter", d.reporterFilter},
		{"Labels", "labels", d.labelsFilter},
	}

	for _, row := range rows {
		displayText := row.label
		if row.current != "" && row.mode != d.filterMode {
			displayText += fmt.Sprintf(": \"%s\"", row.current)
		}

		if row.mode == d.filterMode {
			content += lipgloss.NewStyle().
				Background(styles.ColorMantle).
				Bold(true).
				Padding(0, 1).
				Render("→ "+displayText) + "\n"
		} else {
			style := lipgloss.NewStyle().Padding(0, 1)
			if row.current != "" {
				style = style.Foreground(styles.ColorGreen)
			}
			content += style.Render("  "+displayText) + "\n"
		}
	}

	content += "\n"

	// Input label
	var inputLabel string
	switch d.filterMode {
	case "issueType":
		inputLabel = "Issue Type"
	case "assignee":
		inputLabel = "Assignee"
	case "reporter":
		inputLabel = "Reporter"
	case "labels":
		inputLabel = "Labels"
	default:
		inputLabel = strings.Title(d.filterMode) //nolint:staticcheck
	}
	content += lipgloss.NewStyle().Foreground(styles.ColorYellow).Render(
		fmt.Sprintf("Enter %s: ", inputLabel),
	) + "\n"
	content += fmt.Sprintf("> %s_\n", d.filterInputValue)
	content += "\n"
	content += styles.Subtle.Render("↑↓/Tab: Switch • Enter: Apply • Esc: Cancel • x: Clear all")

	return modalStyle.Render(content)
}
