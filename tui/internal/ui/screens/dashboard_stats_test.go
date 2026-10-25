package screens

import (
	"testing"
	"time"

	"github.com/rgaur/jira-tui/internal/api"
)

func TestDashboardHasActiveModalIncludesIssueDetail(t *testing.T) {
	d := NewDashboardWithClient(nil)
	d.showIssueDetail = true
	if !d.HasActiveModal() {
		t.Fatal("expected issue detail view to count as an active modal")
	}
}

func TestPreviousFiscalYearUsesConfiguredStartMonth(t *testing.T) {
	t.Setenv("JIRA_TUI_FISCAL_YEAR_START_MONTH", "4")
	start, end := previousFiscalYear(time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC))
	if start.Format("2006-01-02") != "2025-04-01" || end.Format("2006-01-02") != "2026-04-01" {
		t.Fatalf("window = %s to %s, want 2025-04-01 to 2026-04-01", start.Format("2006-01-02"), end.Format("2006-01-02"))
	}
	start, end = previousFiscalYear(time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC))
	if start.Format("2006-01-02") != "2024-04-01" || end.Format("2006-01-02") != "2025-04-01" {
		t.Fatalf("March window = %s to %s, want 2024-04-01 to 2025-04-01", start.Format("2006-01-02"), end.Format("2006-01-02"))
	}
}

func TestCountSprintAssignStats(t *testing.T) {
	points1, points2, points3, teammatePoints := 3, 5, 2, 8
	currentUser := &api.User{Key: "me", DisplayName: "Example User"}
	issues := []api.Issue{
		{Key: "P-1", Assignee: currentUser, StoryPoints: &points1, IssueType: api.IssueType{Name: "Bug"}, Status: api.Status{Name: "Resolved", Category: "Done"}},
		{Key: "P-2", Assignee: currentUser, StoryPoints: &points2, IssueType: api.IssueType{Name: "Story"}, Status: api.Status{Name: "In Progress", Category: "In Progress"}},
		{Key: "P-3", Assignee: currentUser, Flagged: true, StoryPoints: &points3, IssueType: api.IssueType{Name: "Defect"}, Status: api.Status{Name: "To Do", Category: "To Do"}},
		{Key: "P-4", Assignee: &api.User{Key: "alex", DisplayName: "Alex Smith"}, StoryPoints: &teammatePoints, IssueType: api.IssueType{Name: "Story"}, Status: api.Status{Name: "In Progress", Category: "In Progress"}},
	}

	stats := countSprintAssignStats(issues, currentUser, configuredTeam{Members: []configuredTeamMember{{Username: "me", DisplayName: "Example User"}, {Username: "alex", DisplayName: "Alex Smith"}}})
	if stats.totalPoints != 10 {
		t.Fatalf("totalPoints = %d, want 10", stats.totalPoints)
	}
	if len(stats.byStatus) != 3 {
		t.Fatalf("status groups = %d, want 3", len(stats.byStatus))
	}
	if stats.byStatus[0].status != "In Progress" || stats.byStatus[0].points != 5 || stats.byStatus[0].tickets != 1 {
		t.Fatalf("first status group = %+v, want In Progress/1 ticket/5 points", stats.byStatus[0])
	}
	if stats.totalTickets != 3 {
		t.Fatalf("ticket total = %d, want 3", stats.totalTickets)
	}
	if len(stats.byType) != 3 {
		t.Fatalf("type groups = %d, want 3", len(stats.byType))
	}
	if len(stats.teamPoints) != 2 || !stats.teamPoints[0].isCurrentUser || stats.teamPoints[0].points != 10 ||
		stats.teamPoints[1].name != "Alex Smith" || stats.teamPoints[1].stories != 1 {
		t.Fatalf("team points = %+v, want current user then Alex Smith/1 story", stats.teamPoints)
	}
}
