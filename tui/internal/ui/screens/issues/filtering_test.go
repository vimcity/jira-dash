package issues

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

func TestMergeIssuesPreservesOrderAndRefreshesExisting(t *testing.T) {
	existing := []api.Issue{
		{Key: "PROJ-1", Summary: "old"},
		{Key: "PROJ-2", Summary: "second"},
	}
	incoming := []api.Issue{
		{Key: "PROJ-1", Summary: "updated"},
		{Key: "PROJ-3", Summary: "new"},
	}

	merged := mergeIssues(existing, incoming)
	if len(merged) != 3 {
		t.Fatalf("merged len = %d, want 3", len(merged))
	}
	if merged[0].Summary != "updated" || merged[1].Key != "PROJ-2" || merged[2].Key != "PROJ-3" {
		t.Fatalf("unexpected merged issues: %#v", merged)
	}
}

func TestSummaryFilterRanksIssuesMatchingMoreTerms(t *testing.T) {
	i := &Issues{
		issues: []api.Issue{
			{Key: "PROJ-1", Summary: "Payment retry flow", IssueType: api.IssueType{Name: "Story"}},
			{Key: "PROJ-2", Summary: "Payment processing", IssueType: api.IssueType{Name: "Story"}},
			{Key: "PROJ-3", Summary: "Retry flow", IssueType: api.IssueType{Name: "Story"}},
		},
		filterValue: "payment retry",
		issueTable:  widgets.NewBubbleIssueTable(100, 20),
	}

	i.applyFilters()
	if len(i.filtered) != 3 || i.filtered[0].Key != "PROJ-1" {
		t.Fatalf("filtered issues = %#v, want all matches with PROJ-1 first", i.filtered)
	}
}

func TestApplyFiltersIncludesSubtasksForJQL(t *testing.T) {
	i := &Issues{
		issues: []api.Issue{
			{Key: "PROJ-2", Summary: "Subtask work", IssueType: api.IssueType{Name: "Sub-task", Subtask: true}},
		},
		currentJQL: "project = PROJ AND issuetype = Sub-task",
		issueTable: widgets.NewBubbleIssueTable(100, 20),
	}

	i.applyFilters()

	if len(i.filtered) != 1 || i.filtered[0].Key != "PROJ-2" {
		t.Fatalf("filtered issues = %#v, want the JQL result", i.filtered)
	}
}

func TestApplyFiltersExcludesSubtasks(t *testing.T) {
	i := &Issues{
		issues: []api.Issue{
			{Key: "PROJ-1", Summary: "Story work", IssueType: api.IssueType{Name: "Story"}},
			{Key: "PROJ-2", Summary: "Subtask work", IssueType: api.IssueType{Name: "Sub-task", Subtask: true}},
		},
		issueTable: widgets.NewBubbleIssueTable(100, 20),
	}

	i.applyFilters()

	if len(i.filtered) != 1 {
		t.Fatalf("filtered len = %d, want 1", len(i.filtered))
	}
	if i.filtered[0].Key != "PROJ-1" {
		t.Fatalf("filtered key = %q, want PROJ-1", i.filtered[0].Key)
	}
}
