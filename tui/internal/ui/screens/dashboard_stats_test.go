package screens

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
)

func TestDashboardQuerySummaryCountsAllIssues(t *testing.T) {
	pointsA := 3
	pointsB := 5
	issues := []api.Issue{
		{StoryPoints: &pointsA},
		{StoryPoints: &pointsB},
		{},
	}

	tickets, points := dashboardQuerySummary(issues)
	if tickets != 3 || points != 8 {
		t.Fatalf("summary = (%d tickets, %d points), want (3, 8)", tickets, points)
	}
}
