package screens

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

func renderDashboardStatsPanel(viewName string, issues []api.Issue) string {
	tickets, points := dashboardQuerySummary(issues)
	return lipgloss.NewStyle().Foreground(styles.ColorSubtext).Render(
		fmt.Sprintf("%s · %d issues · %d points", viewName, tickets, points),
	)
}
