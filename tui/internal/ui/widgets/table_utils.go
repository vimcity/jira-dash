package widgets

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	table "github.com/evertras/bubble-table/table"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// tablePeopleNameMaxLen matches fixed assignee/reporter column width in the issues table.
const tablePeopleNameMaxLen = 20

var displayNameOrgSuffix = regexp.MustCompile(`\s+\([^)]*\)$`)

// FormatTableDisplayName strips trailing org tags such as organization suffixes for compact table cells.
func FormatTableDisplayName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return name
	}
	return strings.TrimSpace(displayNameOrgSuffix.ReplaceAllString(name, ""))
}

func truncateTablePersonName(name string) string {
	name = FormatTableDisplayName(name)
	if len(name) > tablePeopleNameMaxLen {
		return name[:tablePeopleNameMaxLen-3] + "..."
	}
	return name
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// ================ SHARED CELL RENDERING UTILITIES ================
// These functions are used by both issue_table_bubble.go and dashboard_table_bubble.go
// to ensure consistent styling across all tables

// FormatRelativeTime formats a time relative to now (e.g., "2h ago", "3d ago")
func FormatRelativeTime(t time.Time, now time.Time) string {
	if t.IsZero() {
		return "-"
	}

	diff := now.Sub(t)

	if diff < time.Minute {
		return "just now"
	} else if diff < time.Hour {
		mins := int(diff.Minutes())
		return fmt.Sprintf("%dm ago", mins)
	} else if diff < 24*time.Hour {
		hours := int(diff.Hours())
		return fmt.Sprintf("%dh ago", hours)
	} else if diff < 7*24*time.Hour {
		days := int(diff.Hours() / 24)
		return fmt.Sprintf("%dd ago", days)
	} else if diff < 30*24*time.Hour {
		weeks := int(diff.Hours() / 24 / 7)
		return fmt.Sprintf("%dw ago", weeks)
	} else if diff < 365*24*time.Hour {
		months := int(diff.Hours() / 24 / 30)
		return fmt.Sprintf("%dmo ago", months)
	}
	years := int(diff.Hours() / 24 / 365)
	return fmt.Sprintf("%dy ago", years)
}

// tableSummaryBaseStyle returns the base lipgloss style for summary text in a table row.
func tableSummaryBaseStyle(highlighted bool) lipgloss.Style {
	if highlighted {
		return lipgloss.NewStyle().
			Background(styles.ColorHighlight).
			Foreground(styles.ColorText)
	}
	return lipgloss.NewStyle().Foreground(styles.ColorText)
}

// TableKeyCell returns a key cell with a type-colored icon and highlighted key.
func TableKeyCell(key string, flagged bool, issueType api.IssueType) table.StyledCell {
	icon, iconColor := issueTypeIconStyle(issueType)
	keyText := key
	if flagged {
		keyText += " ⚑"
	}

	iconANSI := lipgloss.NewStyle().Foreground(iconColor).Render(icon)
	iconANSI = strings.ReplaceAll(iconANSI, "\x1b[0m", "\x1b[39m")
	keyANSI := lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true).Render(keyText)
	keyANSI = strings.ReplaceAll(keyANSI, "\x1b[0m", "\x1b[22;39m")

	return table.NewStyledCell(iconANSI+" "+keyANSI, lipgloss.NewStyle())
}

// TableStatusCell returns a status cell that inherits row highlight from bubble-table.
func TableStatusCell(status api.Status) table.StyledCell {
	return table.NewStyledCell(status.Name, StatusStyle(status))
}

// TableAssigneeCell returns an assignee cell that inherits row highlight from bubble-table.
func TableAssigneeCell(assignee *api.User) table.StyledCell {
	if assignee == nil {
		return table.NewStyledCell("Unassigned", styles.Subtle)
	}
	return table.NewStyledCell(
		truncateTablePersonName(assignee.DisplayName),
		lipgloss.NewStyle().Foreground(styles.ColorTeal),
	)
}

// TableReporterCell returns a reporter cell that inherits row highlight from bubble-table.
func TableReporterCell(reporter api.User) table.StyledCell {
	return table.NewStyledCell(
		truncateTablePersonName(reporter.DisplayName),
		lipgloss.NewStyle().Foreground(styles.ColorPink),
	)
}

// TablePointsCell returns a points cell that inherits row highlight from bubble-table.
func TablePointsCell(issue api.Issue) table.StyledCell {
	pointsNum := issue.EffectiveStoryPoints()
	if pointsNum == 0 {
		return table.NewStyledCell("-", styles.Subtle)
	}
	pointsText := fmt.Sprintf("%d", pointsNum)

	var pointsStyle lipgloss.Style
	switch {
	case pointsNum >= 8:
		pointsStyle = lipgloss.NewStyle().Foreground(styles.ColorRed)
	case pointsNum >= 3:
		pointsStyle = lipgloss.NewStyle().Foreground(styles.ColorYellow)
	case pointsNum >= 1:
		pointsStyle = lipgloss.NewStyle().Foreground(styles.ColorBlue)
	default:
		pointsStyle = styles.Subtle
	}
	return table.NewStyledCell(pointsText, pointsStyle)
}

// TableUpdatedCell returns an updated cell that inherits row highlight from bubble-table.
func TableUpdatedCell(updated time.Time, now time.Time) table.StyledCell {
	duration := now.Sub(updated)
	updatedText := FormatRelativeTime(updated, now)

	var timeStyle lipgloss.Style
	switch {
	case duration.Hours() < 24:
		timeStyle = lipgloss.NewStyle().Foreground(styles.ColorRed)
	case duration.Hours() < 168:
		timeStyle = lipgloss.NewStyle().Foreground(styles.ColorYellow)
	default:
		timeStyle = lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	}
	return table.NewStyledCell(updatedText, timeStyle)
}

// RenderKeyCell renders a styled KEY cell (Mauve, Bold)
func RenderKeyCell(key string) string {
	return lipgloss.NewStyle().
		Foreground(styles.ColorMauve).
		Bold(true).
		Render(key)
}

func RenderFlaggedKeyCell(key string, flagged bool) string {
	rendered := RenderKeyCell(key)
	if !flagged {
		return rendered
	}
	return rendered + " " + lipgloss.NewStyle().
		Foreground(styles.ColorRed).
		Bold(true).
		Render("⚑")
}

// StatusStyle returns lipgloss styling for a Jira status.
func StatusStyle(status api.Status) lipgloss.Style {
	switch {
	case status.IsDoneLike():
		return styles.StatusDone
	case status.IsInReviewLike():
		return styles.StatusInReview
	case status.IsInProgressLike():
		return styles.StatusInProgress
	default:
		return styles.StatusTodo
	}
}

// RenderStatusCell renders a styled STATUS cell
// In Progress → Yellow, In Review → Blue, done-like statuses → Green
func RenderStatusCell(status api.Status) string {
	return StatusStyle(status).Render(status.Name)
}

// RenderUpdatedCell renders a styled UPDATED cell with time-based coloring
// Red: updated today (< 24h), Yellow: updated this week (< 7d), Gray: older
func RenderUpdatedCell(updated time.Time, now time.Time) string {
	duration := now.Sub(updated)
	updatedText := FormatRelativeTime(updated, now)

	var timeStyle lipgloss.Style
	if duration.Hours() < 24 {
		// Updated today - red (urgent/recent)
		timeStyle = lipgloss.NewStyle().Foreground(styles.ColorRed)
	} else if duration.Hours() < 168 { // 7 days = 168 hours
		// Updated this week - yellow (moderately recent)
		timeStyle = lipgloss.NewStyle().Foreground(styles.ColorYellow)
	} else {
		// Older than a week - gray (not recent)
		timeStyle = lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	}
	return timeStyle.Render(updatedText)
}

// RenderAssigneeCell renders a styled ASSIGNEE cell (Teal if assigned, Subtle if unassigned)
func RenderAssigneeCell(assignee *api.User) string {
	if assignee != nil {
		assigneeName := truncateTablePersonName(assignee.DisplayName)
		return lipgloss.NewStyle().
			Foreground(styles.ColorTeal).
			Render(assigneeName)
	}
	return styles.Subtle.Render("Unassigned")
}

// RenderReporterCell renders a styled REPORTER cell (Pink)
func RenderReporterCell(reporter api.User) string {
	reporterName := truncateTablePersonName(reporter.DisplayName)
	return lipgloss.NewStyle().
		Foreground(styles.ColorPink).
		Render(reporterName)
}

// RenderPointsCell renders a styled POINTS cell (Blue 1-2, Yellow 3-5, Red 8+)
func RenderPointsCell(storyPoints *int) string {
	if storyPoints != nil {
		pointsNum := *storyPoints
		pointsText := fmt.Sprintf("%d", pointsNum)

		var pointsStyle lipgloss.Style
		switch {
		case pointsNum >= 8:
			pointsStyle = lipgloss.NewStyle().Foreground(styles.ColorRed)
		case pointsNum >= 3:
			pointsStyle = lipgloss.NewStyle().Foreground(styles.ColorYellow)
		case pointsNum >= 1:
			pointsStyle = lipgloss.NewStyle().Foreground(styles.ColorBlue)
		default:
			pointsStyle = styles.Subtle
		}
		return pointsStyle.Render(pointsText)
	}
	return styles.Subtle.Render("-")
}

// issueTypeIconStyle returns the Nerd Font icon and color for a Jira issue type.
// Story: green f02e, Bug: red f00e4, Spike: white f0e84, Epic: purple f0241, Subtask: f061d
func issueTypeIconStyle(issueType api.IssueType) (icon string, color lipgloss.Color) {
	if issueType.IsSubtask() {
		return string(rune(0xf061d)), styles.ColorSapphire // subdirectory-arrow-right
	}

	switch issueType.Name {
	case "Story":
		return string(rune(0xf02e)), styles.ColorGreenIcon
	case "Bug":
		return string(rune(0xf00e4)), styles.ColorRed
	case "Spike":
		return string(rune(0xf0e84)), styles.ColorText
	case "Task":
		return string(rune(0xf02e)), styles.ColorYellow
	case "Epic":
		return string(rune(0xf0241)), styles.ColorMauve // lightning-bolt
	default:
		return "●", styles.ColorSubtext
	}
}

// RenderTypeIconCell renders a styled TYPE ICON cell with Nerd Font icons.
func RenderTypeIconCell(issueType api.IssueType) string {
	icon, color := issueTypeIconStyle(issueType)
	return lipgloss.NewStyle().Foreground(color).Render(icon)
}

// RenderTypeBadge renders a pill badge with the issue type icon and name.
func RenderTypeBadge(issueType api.IssueType) string {
	icon, color := issueTypeIconStyle(issueType)
	name := issueType.Name
	if name == "" {
		name = "Unknown"
	}
	return lipgloss.NewStyle().
		Foreground(color).
		Background(styles.ColorMantle).
		Padding(0, 1).
		Render(fmt.Sprintf("%s %s", icon, name))
}
