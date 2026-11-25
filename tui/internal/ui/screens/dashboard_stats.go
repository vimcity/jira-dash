package screens

import "github.com/vimcity/jira-dash/internal/api"

func dashboardQuerySummary(issues []api.Issue) (tickets, points int) {
	for _, issue := range issues {
		tickets++
		points += issue.EffectiveStoryPoints()
	}
	return tickets, points
}
