package screens

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
)

func TestCategorizeIssuesTrustsJQLWithoutCurrentUser(t *testing.T) {
	d := NewDashboardWithClient(nil)
	d.sprintAssignTrustsJQL = true
	d.currentUser = &api.User{Key: "me"}
	d.assignedSprintJQL = []api.Issue{
		{
			Key:       "PROJ-1",
			Summary:   "Assigned in sprint",
			Assignee:  &api.User{Key: "me"},
			IssueType: api.IssueType{Name: "Story"},
		},
	}

	d.categorizeIssues()

	if len(d.sprintIssues) != 1 {
		t.Fatalf("sprintIssues len = %d, want 1", len(d.sprintIssues))
	}
	if d.sprintIssues[0].Key != "PROJ-1" {
		t.Fatalf("sprintIssues[0].Key = %q, want PROJ-1", d.sprintIssues[0].Key)
	}
}
