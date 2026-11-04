package screens

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

func renderDashboardStatsPanel(width int, sprintNames []string, stats sprintAssignStats) string {
	panelWidth := dashboardPanelWidth(width)
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(styles.ColorMauve)
	sprintStyle := lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue)
	labelStyle := lipgloss.NewStyle().Foreground(styles.ColorSubtext).Bold(true)
	valueStyle := lipgloss.NewStyle().Foreground(styles.ColorText).Bold(true)
	header := titleStyle.Render("󰓎 Sprint")
	for _, sprintName := range sprintNames {
		header += "\n" + sprintStyle.Render("  "+sprintName)
	}

	statusColumn := lipgloss.NewStyle().Width(31)
	typeColumn := lipgloss.NewStyle().Width(19)
	sectionLabel := lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true)
	rows := []string{
		"",
		dashboardStatRow("󰀄", styles.ColorBlue, labelStyle, valueStyle, "Assigned", fmt.Sprintf("%d tickets · %d points", stats.totalTickets, stats.totalPoints)),
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			statusColumn.Render(sectionLabel.Render("STATUS")),
			typeColumn.Render(sectionLabel.Render("TYPE")),
		),
	}

	rowCount := len(stats.byStatus)
	if len(stats.byType) > rowCount {
		rowCount = len(stats.byType)
	}
	for index := 0; index < rowCount; index++ {
		statusLine := ""
		if index < len(stats.byStatus) {
			status := stats.byStatus[index]
			statusStyle := lipgloss.NewStyle().Foreground(dashboardStatusColor(status.status)).Bold(true)
			statusLine = statusStyle.Render(fmt.Sprintf("%-13s %2d · %3dpt", truncateDashboardText(status.status, 12), status.tickets, status.points))
		}
		typeLine := ""
		if index < len(stats.byType) {
			issueType := stats.byType[index]
			typeLine = lipgloss.NewStyle().Foreground(dashboardIssueTypeColor(issueType.issueType)).Bold(true).Render(fmt.Sprintf("%s %-9s %2d", dashboardIssueTypeIcon(issueType.issueType), truncateDashboardText(issueType.issueType, 9), issueType.tickets))
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Left,
			statusColumn.Render(statusLine),
			typeColumn.Render(typeLine),
		))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, append([]string{header}, rows...)...)

	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorSapphire).
		Padding(0, 1).
		Width(panelWidth)
	return panel.Render(content)
}

func dashboardStatusColor(status string) lipgloss.Color {
	status = strings.ToLower(status)
	switch {
	case strings.Contains(status, "done"), strings.Contains(status, "complete"), strings.Contains(status, "accepted"):
		return styles.ColorGreen
	case strings.Contains(status, "progress"):
		return styles.ColorYellow
	case strings.Contains(status, "review"):
		return styles.ColorBlue
	case strings.Contains(status, "new"), strings.Contains(status, "defined"), strings.Contains(status, "to do"):
		return styles.ColorSubtext
	default:
		return styles.ColorText
	}
}

func dashboardIssueTypeIcon(issueType string) string {
	switch strings.ToLower(issueType) {
	case "story", "task":
		return string(rune(0xf02e))
	case "bug", "defect":
		return string(rune(0xf00e4))
	case "spike":
		return string(rune(0xf0e84))
	case "epic":
		return string(rune(0xf0241))
	default:
		return "●"
	}
}

func dashboardIssueTypeColor(issueType string) lipgloss.Color {
	switch strings.ToLower(issueType) {
	case "story":
		return styles.ColorGreenIcon
	case "bug", "defect":
		return styles.ColorRed
	case "spike":
		return styles.ColorText
	case "task":
		return styles.ColorYellow
	case "epic":
		return styles.ColorMauve
	default:
		return styles.ColorSubtext
	}
}

func dashboardPanelWidth(terminalWidth int) int {
	if terminalWidth <= 0 {
		return 46
	}
	w := terminalWidth - 12
	if w < 38 {
		w = 38
	}
	if w > 52 {
		w = 52
	}
	return w
}

func dashboardStatRow(icon string, iconColor lipgloss.Color, labelStyle, valueStyle lipgloss.Style, label, value string) string {
	return dashboardStatRowRaw(icon, iconColor, labelStyle, label, valueStyle.Render(value))
}

func dashboardStatRowRaw(icon string, iconColor lipgloss.Color, labelStyle lipgloss.Style, label, value string) string {
	iconStyle := lipgloss.NewStyle().Foreground(iconColor).Bold(true)
	return lipgloss.NewStyle().Render(
		iconStyle.Render(icon) + " " + labelStyle.Render(padDashboardLabel(label, 9)) + " " + value,
	)
}

func padDashboardLabel(label string, width int) string {
	if len(label) >= width {
		return label
	}
	return label + strings.Repeat(" ", width-len(label))
}

func truncateDashboardText(text string, maxWidth int) string {
	if maxWidth <= 1 || lipgloss.Width(text) <= maxWidth {
		return text
	}

	var out strings.Builder
	for _, r := range text {
		next := out.String() + string(r)
		if lipgloss.Width(next+"…") > maxWidth {
			break
		}
		out.WriteRune(r)
	}
	return out.String() + "…"
}
