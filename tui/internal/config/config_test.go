package config

import (
	"os"
	"path/filepath"
	"testing"
)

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
	var foundAssigned, foundCustom, foundLegacyAssigned bool
	for _, profile := range profiles {
		switch profile.ID {
		case "assigned-current-sprints":
			foundAssigned = profile.Name == "My Work"
		case "assigned":
			foundLegacyAssigned = true
		case "custom":
			foundCustom = profile.JQL != ""
		}
	}
	if !foundAssigned || !foundCustom || foundLegacyAssigned {
		t.Fatalf("profiles = %#v, want migrated assigned and custom profiles only", profiles)
	}
	if got := ExpandDashboardJQL("project = {{project}}", "MY PROJECT"); got != "project = 'MY PROJECT'" {
		t.Fatalf("ExpandDashboardJQL() = %q", got)
	}
}
