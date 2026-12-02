package screens

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

func newCacheTestDashboard() *Dashboard {
	return &Dashboard{
		apiClient:         &api.Client{JiraBaseURL: "https://jira.example", JiraProjectKey: "EXAMPLE"},
		viewMode:          "project-issues",
		dashboardProfiles: []config.DashboardProfile{{ID: "project-issues", Name: "All Issues", JQL: "project = {{project}}", Enabled: true}},
		profileIssues:     make(map[string][]api.Issue),
		profileFresh:      make(map[string]bool),
		issuesTable:       widgets.NewBubbleDashboardTable(80, 10),
		findModal:         widgets.NewFindModal(),
	}
}

func TestDashboardCacheRestoresMatchingQueryResults(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	issue := api.Issue{Key: "EXAMPLE-123", Summary: "Cached issue"}
	source := newCacheTestDashboard()
	source.profileIssues["project-issues"] = []api.Issue{issue}

	if msg := source.saveToCache()(); msg.(dashboardCacheSavedMsg).err != nil {
		t.Fatalf("save cache: %v", msg.(dashboardCacheSavedMsg).err)
	}
	loaded := newCacheTestDashboard()
	msg := loaded.loadCache()().(dashboardCacheLoadedMsg)
	if msg.err != nil {
		t.Fatalf("load cache: %v", msg.err)
	}
	loaded.applyCache(msg.cache)
	if got := loaded.issuesTable.GetTotalRows(); got != 1 {
		t.Fatalf("cached issue rows = %d, want 1", got)
	}
	if got := loaded.issuesTable.GetSelectedIssue(); got == nil || got.Key != issue.Key {
		t.Fatalf("cached selected issue = %#v, want %s", got, issue.Key)
	}
}

func TestDashboardCacheDoesNotReplaceFreshResultsOrDifferentQuery(t *testing.T) {
	dashboard := newCacheTestDashboard()
	dashboard.profileFresh["project-issues"] = true
	fresh := api.Issue{Key: "EXAMPLE-NEW"}
	dashboard.profileIssues["project-issues"] = []api.Issue{fresh}
	cached := dashboardCache{
		SchemaVersion: dashboardCacheSchemaVersion,
		JiraBaseURL:   dashboard.apiClient.JiraBaseURL,
		ProjectKey:    dashboard.apiClient.JiraProjectKey,
		Profiles: map[string]cachedDashboardProfile{
			"project-issues": {JQL: "project = OTHER", Issues: []api.Issue{{Key: "EXAMPLE-OLD"}}},
		},
	}
	dashboard.applyCache(cached)
	if got := dashboard.issuesTable.GetSelectedIssue(); got == nil || got.Key != fresh.Key {
		t.Fatalf("fresh result overwritten by cache: %#v", got)
	}

	uncached := newCacheTestDashboard()
	uncached.applyCache(cached)
	if got := uncached.issuesTable.GetTotalRows(); got != 0 {
		t.Fatalf("different query restored %d cached rows, want 0", got)
	}
}
