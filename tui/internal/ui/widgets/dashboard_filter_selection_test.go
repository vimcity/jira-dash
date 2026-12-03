package widgets

import (
	"github.com/vimcity/jira-dash/internal/api"
	"testing"
)

func TestDashboardTableFilterSelection(t *testing.T) {
	table := NewBubbleDashboardTable(150, 20)
	issues := []DashboardIssue{{Issue: api.Issue{Key: "TEST-1"}}, {Issue: api.Issue{Key: "TEST-2"}}}
	table.SetIssues(issues)
	table.SetCurrentRow(1)
	table.SetIssues(nil)
	table.View()
	if table.GetSelectedIssue() != nil {
		t.Fatal("empty results must have no selection")
	}
	if len(table.table.GetVisibleRows()) != 0 {
		t.Fatal("empty results still display stale issues")
	}
	table.SetIssues(issues[:1])
	table.View()
	if issue := table.GetSelectedIssue(); issue == nil || issue.Key != "TEST-1" {
		t.Fatalf("missing filtered selection: %v", issue)
	}
}
