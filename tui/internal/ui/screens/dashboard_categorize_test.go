package screens

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
)

func TestDashboardProfileJQLExpandsProjectAndSelectedSprintScope(t *testing.T) {
	dashboard := NewDashboardWithClient(api.NewClient("http://example.test"))
	dashboard.apiClient.JiraProjectKey = "PAY"
	dashboard.sprintScopeIDs = []string{"101", "102"}
	profile := config.DashboardProfile{
		JQL: "project = {{project}} AND {{sprint_scope}} ORDER BY updated DESC",
	}

	got := dashboard.dashboardProfileJQL(profile)
	want := "project = PAY AND sprint in (101, 102) ORDER BY updated DESC"
	if got != want {
		t.Fatalf("dashboardProfileJQL() = %q, want %q", got, want)
	}
}
