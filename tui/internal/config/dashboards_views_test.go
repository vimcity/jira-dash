package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultDashboardProfilesArePinnedJQLViews(t *testing.T) {
	profiles := DefaultDashboardProfiles()
	if len(profiles) < 3 {
		t.Fatalf("got %d default profiles, want at least 3", len(profiles))
	}
	if profiles[0].ID != "project-issues" || !profiles[0].DefaultView || !profiles[0].Pinned {
		t.Fatalf("first profile should be the pinned default project view: %#v", profiles[0])
	}
	if profiles[1].ID != "assigned-current-sprints" || !profiles[1].Pinned || !strings.Contains(profiles[1].JQL, "{{sprint_scope}}") {
		t.Fatalf("second profile should query assigned issues in selected sprints: %#v", profiles[1])
	}
	if profiles[2].ID != "created-by-me" || !profiles[2].Pinned || strings.Contains(profiles[2].JQL, "{{sprint_scope}}") {
		t.Fatalf("created view should not be sprint-scoped: %#v", profiles[2])
	}
}

func TestSaveDashboardProfilesPersistsNamedViews(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jira-tui", "dashboards.json")
	t.Setenv("JIRA_TUI_DASHBOARDS_FILE", path)
	profiles := DefaultDashboardProfiles()
	profiles = append(profiles, DashboardProfile{
		ID: "saved-defects", Name: "My Defects", JQL: "issuetype = Defect", Enabled: true, Pinned: true,
	})
	if err := SaveDashboardProfiles(profiles); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadDashboardProfiles()
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, profile := range loaded {
		if profile.ID == "saved-defects" {
			found = true
			if profile.Name != "My Defects" || !profile.Pinned {
				t.Fatalf("saved profile was not restored: %#v", profile)
			}
		}
	}
	if !found {
		t.Fatal("saved profile missing from loaded views")
	}
}

func TestDashboardProfilesSortByPriority(t *testing.T) {
	priority := []DashboardProfile{
		{ID: "created-by-me", Name: "Created by Me", Priority: 2},
		{ID: "project-issues", Name: "All Issues", Priority: 0},
		{ID: "assigned-current-sprints", Name: "Assigned to Me", Priority: 1},
	}
	result := mergeDashboardProfiles(priority)

	// All three should be present and sorted by priority.
	wantIDs := []string{"project-issues", "assigned-current-sprints", "created-by-me"}
	for i, id := range wantIDs {
		if result[i].ID != id {
			t.Fatalf("profile[%d] = %q, want %q", i, result[i].ID, id)
		}
	}
}

func TestDashboardProfilesPreserveDefaultOrderWhenNoPriority(t *testing.T) {
	priority := []DashboardProfile{
		{ID: "created-by-me", Name: "Created by Me"},
	}
	result := mergeDashboardProfiles(priority)

	// Without explicit priority, default order should be preserved.
	wantIDs := []string{"project-issues", "assigned-current-sprints", "created-by-me"}
	for i, id := range wantIDs {
		if result[i].ID != id {
			t.Fatalf("profile[%d] = %q, want %q", i, result[i].ID, id)
		}
	}
}

func TestSaveDashboardProfilesRejectsMoreThanTenPinned(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dashboards.json")
	t.Setenv("JIRA_TUI_DASHBOARDS_FILE", path)
	profiles := make([]DashboardProfile, 11)
	for index := range profiles {
		profiles[index] = DashboardProfile{ID: string(rune('a' + index)), Name: "View", JQL: "project is not EMPTY", Enabled: true, Pinned: true}
	}
	if err := SaveDashboardProfiles(profiles); err == nil {
		t.Fatal("expected pin cap error")
	}
}
