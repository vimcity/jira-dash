package screens

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
)

func TestDashboardHasActiveModalIncludesIssueDetail(t *testing.T) {
	d := NewDashboardWithClient(nil)
	d.showIssueDetail = true
	if !d.HasActiveModal() {
		t.Fatal("expected issue detail view to count as an active modal")
	}
}

func TestCountSprintAssignStats(t *testing.T) {
	points1, points2, points3 := 3, 5, 2
	currentUser := &api.User{Key: "me", DisplayName: "Example User"}
	issues := []api.Issue{
		{Key: "P-1", Assignee: currentUser, StoryPoints: &points1, IssueType: api.IssueType{Name: "Bug"}, Status: api.Status{Name: "Resolved", Category: "Done"}},
		{Key: "P-2", Assignee: currentUser, StoryPoints: &points2, IssueType: api.IssueType{Name: "Story"}, Status: api.Status{Name: "In Progress", Category: "In Progress"}},
		{Key: "P-3", Assignee: currentUser, Flagged: true, StoryPoints: &points3, IssueType: api.IssueType{Name: "Defect"}, Status: api.Status{Name: "To Do", Category: "To Do"}},
	}

	stats := countSprintAssignStats(issues, currentUser)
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
}
