package screens

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
)

func TestRefreshCombinedIssuesTableUsesActiveViewQueryResults(t *testing.T) {
	dashboard := NewDashboardWithClient(api.NewClient("http://example.test"))
	profile := config.DashboardProfile{ID: "test-view", Name: "Test View", Enabled: true}
	dashboard.dashboardProfiles = append(dashboard.dashboardProfiles, profile)
	dashboard.viewMode = profile.ID
	dashboard.profileIssues[profile.ID] = []api.Issue{
		{Key: "PAY-1", Summary: "Show this", IssueType: api.IssueType{Name: "Story"}},
		{Key: "PAY-2", Summary: "Hide this", IssueType: api.IssueType{Name: "Bug"}},
	}
	dashboard.findModal.SetQuery("show")

	dashboard.refreshCombinedIssuesTable()
	if got := dashboard.issuesTable.GetTotalRows(); got != 1 {
		t.Fatalf("table rows = %d, want 1", got)
	}
	issue := dashboard.issuesTable.GetSelectedIssue()
	if issue == nil || issue.Key != "PAY-1" {
		t.Fatalf("selected issue = %#v, want PAY-1", issue)
	}
}
