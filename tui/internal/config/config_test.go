package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBehaviorOverrides(t *testing.T) {
	t.Setenv("JIRA_TUI_PAIR_SPRINT_LANES", "true")
	t.Setenv("JIRA_TUI_DEFECT_ISSUE_TYPES", "Bug,Defect")
	t.Setenv("JIRA_TUI_CREATED_LOOKBACK_DAYS", "42")

	if !PairSprintLanesEnabled() {
		t.Fatal("expected sprint pairing override to be enabled")
	}
	if got := DefectIssueTypes(); len(got) != 2 || got[1] != "Defect" {
		t.Fatalf("DefectIssueTypes() = %v, want [Bug Defect]", got)
	}
	if got := CreatedIssueLookbackDays(); got != 42 {
		t.Fatalf("CreatedIssueLookbackDays() = %d, want 42", got)
	}
}

func TestBehaviorDefaults(t *testing.T) {
	t.Setenv("JIRA_TUI_PAIR_SPRINT_LANES", "")
	t.Setenv("JIRA_TUI_DEFECT_ISSUE_TYPES", "")
	t.Setenv("JIRA_TUI_CREATED_LOOKBACK_DAYS", "")

	if PairSprintLanesEnabled() {
		t.Fatal("expected sprint pairing to be disabled by default")
	}
	if got := DefectIssueTypes(); len(got) != 1 || got[0] != "Bug" {
		t.Fatalf("DefectIssueTypes() = %v, want [Bug]", got)
	}
	if got := CreatedIssueLookbackDays(); got != 30 {
		t.Fatalf("CreatedIssueLookbackDays() = %d, want 30", got)
	}
}

func TestLoadDashboardProfilesMergesExplicitOverrides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dashboards.json")
	data := []byte(`{"dashboards":[{"id":"assigned","name":"My Work","resolver":"assigned_sprint","enabled":true},{"id":"custom","name":"Open Work","jql":"project = {{project}} AND statusCategory != Done","enabled":true}]}`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JIRA_TUI_DASHBOARDS_FILE", path)

	profiles, err := LoadDashboardProfiles()
	if err != nil {
		t.Fatal(err)
	}
	var foundAssigned, foundCustom bool
	for _, profile := range profiles {
		switch profile.ID {
		case "assigned":
			foundAssigned = profile.Name == "My Work"
		case "custom":
			foundCustom = profile.JQL != ""
		}
	}
	if !foundAssigned || !foundCustom {
		t.Fatalf("profiles = %#v, want overridden assigned and custom profiles", profiles)
	}
	if got := ExpandDashboardJQL("project = {{project}}", "MY PROJECT"); got != "project = 'MY PROJECT'" {
		t.Fatalf("ExpandDashboardJQL() = %q", got)
	}
}
