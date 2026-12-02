package screens

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

func TestDashboardInitStartsEveryEnabledViewQuery(t *testing.T) {
	profiles := []config.DashboardProfile{
		{ID: "one", Name: "One", JQL: "project = ONE", Enabled: true},
		{ID: "two", Name: "Two", JQL: "project = TWO", Enabled: true},
		{ID: "disabled", Name: "Disabled", JQL: "project = HIDDEN", Enabled: false},
	}
	dashboard := &Dashboard{
		viewMode:          "one",
		dashboardProfiles: profiles,
		apiClient:         &api.Client{JiraProjectKey: "ONE"},
		profileLoading:    make(map[string]bool),
		profileGeneration: make(map[string]int),
		profileIssues:     make(map[string][]api.Issue),
		profileFresh:      make(map[string]bool),
		issuesTable:       widgets.NewBubbleDashboardTable(80, 10),
		spinner:           spinner.New(),
	}

	dashboard.Init()
	if len(dashboard.profileLoading) != 2 || !dashboard.profileLoading["one"] || !dashboard.profileLoading["two"] {
		t.Fatalf("startup loading profiles = %#v, want both enabled views", dashboard.profileLoading)
	}
	if dashboard.profileLoading["disabled"] {
		t.Fatal("disabled view query should not start at startup")
	}

	dashboard.Update(dashboardProfileLoadedMsg{id: "one", generation: dashboard.profileGeneration["one"]})
	if dashboard.IsTabLoading() {
		t.Fatal("completed active query should stop its spinner")
	}
	dashboard.viewMode = "two"
	if !dashboard.IsTabLoading() {
		t.Fatal("another pending view should keep its own spinner active")
	}
	dashboard.Update(dashboardProfileLoadedMsg{id: "two", generation: dashboard.profileGeneration["two"]})
	if dashboard.IsTabLoading() {
		t.Fatal("spinner remained active after all startup queries completed")
	}
}

func TestDashboardTabsAlwaysIncludeEnabledUnpinnedViews(t *testing.T) {
	profiles := []config.DashboardProfile{
		{ID: "issues", Name: "All Issues", Enabled: true, Pinned: true},
		{ID: "assigned", Name: "Currently Assigned", Enabled: true, Pinned: true},
		{ID: "created", Name: "Created by Me", Enabled: true},
		{ID: "disabled", Name: "Hidden", Enabled: false},
	}

	tabs := dashboardTabProfiles(profiles)
	if len(tabs) != 3 || tabs[2].ID != "created" {
		t.Fatalf("tabs = %#v, want all enabled views including unpinned", tabs)
	}
}

func TestDashboardTabsShowLoadingSpinnerOnActiveView(t *testing.T) {
	profiles := []config.DashboardProfile{{ID: "issues", Name: "Issues"}}
	view := renderDashboardTabsWithSpinner(profiles, "issues", "", 80, "⠋")
	if !strings.Contains(view, "⠋ Issues") {
		t.Fatalf("active tab does not show loading spinner: %q", view)
	}
}

func TestDeleteSavedViewRemovesItAndSelectsFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dashboards.json")
	t.Setenv("JIRA_TUI_DASHBOARDS_FILE", path)
	dashboard := &Dashboard{
		viewMode:     "saved-extra",
		deleteViewID: "saved-extra",
		dashboardProfiles: []config.DashboardProfile{
			{ID: "project-issues", Name: "Issues", Enabled: true, DefaultView: true},
			{ID: "saved-extra", Name: "Extra", JQL: "project = DEMO", Enabled: true},
		},
		profileIssues:     map[string][]api.Issue{},
		profileLoading:    map[string]bool{},
		profileGeneration: map[string]int{},
		notification:      widgets.NewNotification(),
		issuesTable:       widgets.NewBubbleDashboardTable(80, 10),
		findModal:         widgets.NewFindModal(),
		apiClient:         &api.Client{},
	}
	dashboard.deleteCurrentSavedView()
	if dashboard.viewMode != "project-issues" {
		t.Fatalf("active view = %q, want fallback project-issues", dashboard.viewMode)
	}
	for _, profile := range dashboard.dashboardProfiles {
		if profile.ID == "saved-extra" {
			t.Fatal("deleted view remains in dashboard profiles")
		}
	}
}

func TestLoadingIndicatorTracksOnlyActiveView(t *testing.T) {
	dashboard := &Dashboard{
		viewMode: "old-view",
		dashboardProfiles: []config.DashboardProfile{
			{ID: "old-view", Name: "Old", JQL: "project = OLD", Enabled: true},
			{ID: "cached-view", Name: "Cached", JQL: "project = CACHED", Enabled: true},
		},
		profileIssues: map[string][]api.Issue{"cached-view": {{Key: "CACHED-1"}}},
		profileLoading: map[string]bool{
			"old-view": true,
		},
		issuesTable: widgets.NewBubbleDashboardTable(80, 10),
		findModal:   widgets.NewFindModal(),
	}

	dashboard.selectDashboard("cached-view")
	if dashboard.IsTabLoading() {
		t.Fatal("cached active view should not inherit another view's loading state")
	}

	dashboard.viewMode = "active-view"
	dashboard.profileLoading["active-view"] = true
	dashboard.adhocLoading = true
	if !dashboard.IsTabLoading() {
		t.Fatal("active saved view should show loading while its own query is pending")
	}
}

func TestLateAdhocResponseDoesNotHideSavedViewSpinner(t *testing.T) {
	dashboard := &Dashboard{
		viewMode:        "saved-view",
		profileLoading:  map[string]bool{"saved-view": true},
		adhocLoading:    true,
		adhocGeneration: 1,
		profileIssues:   map[string][]api.Issue{},
		findModal:       widgets.NewFindModal(),
	}
	dashboard.Update(dashboardAdhocLoadedMsg{generation: 1, err: errors.New("query failed")})
	if !dashboard.IsTabLoading() {
		t.Fatal("late ad-hoc response hid the active saved-view spinner")
	}
}

func TestDashboardTabsKeepAdhocAndSavedViewsOnOneLine(t *testing.T) {
	profiles := []config.DashboardProfile{
		{ID: "issues", Name: "All Issues"},
		{ID: "assigned", Name: "Currently Assigned"},
		{ID: "created", Name: "Created by Me"},
	}

	view := renderDashboardTabs(profiles, "adhoc", "Ad hoc JQL", 80)
	if height := lipgloss.Height(view); height != 1 {
		t.Fatalf("tab bar height = %d, want one line", height)
	}
	if width := lipgloss.Width(view); width > 80 {
		t.Fatalf("tab bar width = %d, exceeds terminal width 80", width)
	}
}
