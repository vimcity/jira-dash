package screens

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
)

func TestMaybeMergeIssuesWaitsForAssignedFetch(t *testing.T) {
	d := NewDashboardWithClient(nil)
	d.partialCreated = []api.Issue{{Key: "P-1", IssueType: api.IssueType{Name: "Story"}}}
	d.createdFetchDone = true

	d.maybeMergeIssues()
	if len(d.myIssues) != 0 {
		t.Fatalf("merge ran early with myIssues=%d, want 0", len(d.myIssues))
	}

	d.partialAssigned = []api.Issue{{Key: "P-2", IssueType: api.IssueType{Name: "Story"}}}
	d.assignedFetchDone = true
	d.maybeMergeIssues()

	if len(d.myIssues) != 2 {
		t.Fatalf("myIssues len = %d, want 2 after both fetches complete", len(d.myIssues))
	}
}
