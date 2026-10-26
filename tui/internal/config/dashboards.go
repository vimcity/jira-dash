package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DashboardProfile defines a named issue view. JQL profiles are executed as-is;
// resolver profiles use built-in post-processing for workflows that need more
// than a single Jira query.
type DashboardProfile struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	JQL      string `json:"jql,omitempty"`
	Resolver string `json:"resolver,omitempty"`
	Enabled  bool   `json:"enabled"`
}

// DefaultDashboardProfiles returns generic views that work without a config file.
func DefaultDashboardProfiles() []DashboardProfile {
	createdJQL := "reporter = currentUser() AND issuetype not in subTaskIssueTypes() ORDER BY updated DESC"
	if lookback := CreatedIssueLookbackDays(); lookback > 0 {
		createdJQL = fmt.Sprintf("reporter = currentUser() AND created >= -%dd AND issuetype not in subTaskIssueTypes() ORDER BY updated DESC", lookback)
	}
	return []DashboardProfile{
		{
			ID:       "assigned",
			Name:     "Assigned to Me",
			Resolver: "assigned_sprint",
			Enabled:  true,
		},
		{
			ID:       "created",
			Name:     "Created by Me",
			Resolver: "created",
			JQL:      createdJQL,
			Enabled:  true,
		},
		{
			ID:      "code-review",
			Name:    "Code Review Tasks",
			JQL:     "assignee = currentUser() AND issuetype in subTaskIssueTypes() AND sprint in openSprints() ORDER BY updated DESC",
			Enabled: false,
		},
	}
}

// LoadDashboardProfiles loads a user dashboard file, falling back to defaults.
func LoadDashboardProfiles() ([]DashboardProfile, error) {
	for _, path := range dashboardConfigPaths() {
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		var document struct {
			Dashboards []DashboardProfile `json:"dashboards"`
		}
		if err := json.Unmarshal(data, &document); err != nil {
			return nil, fmt.Errorf("parse dashboard config %s: %w", path, err)
		}
		return mergeDashboardProfiles(document.Dashboards), nil
	}
	return DefaultDashboardProfiles(), nil
}

func dashboardConfigPaths() []string {
	paths := []string{}
	if explicit := strings.TrimSpace(os.Getenv("JIRA_TUI_DASHBOARDS_FILE")); explicit != "" {
		paths = append(paths, explicit)
	}
	if configHome := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); configHome != "" {
		paths = append(paths, filepath.Join(configHome, "jira-tui", "dashboards.json"))
	} else if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "jira-tui", "dashboards.json"))
	}
	return paths
}

func mergeDashboardProfiles(overrides []DashboardProfile) []DashboardProfile {
	defaults := DefaultDashboardProfiles()
	byID := make(map[string]int, len(defaults))
	for index, profile := range defaults {
		byID[profile.ID] = index
	}
	for _, override := range normalizeDashboardProfiles(overrides) {
		if index, ok := byID[override.ID]; ok {
			defaults[index] = override
			continue
		}
		defaults = append(defaults, override)
	}
	return defaults
}

func normalizeDashboardProfiles(profiles []DashboardProfile) []DashboardProfile {
	seen := make(map[string]struct{}, len(profiles))
	out := make([]DashboardProfile, 0, len(profiles))
	for _, profile := range profiles {
		profile.ID = strings.TrimSpace(profile.ID)
		profile.Name = strings.TrimSpace(profile.Name)
		profile.JQL = strings.TrimSpace(profile.JQL)
		profile.Resolver = strings.TrimSpace(profile.Resolver)
		if profile.ID == "" || profile.Name == "" {
			continue
		}
		if _, exists := seen[profile.ID]; exists {
			continue
		}
		seen[profile.ID] = struct{}{}
		out = append(out, profile)
	}
	return out
}

// ExpandDashboardJQL expands dashboard placeholders using open sprints.
func ExpandDashboardJQL(jql, projectKey string) string {
	return ExpandDashboardJQLWithScope(jql, projectKey, "sprint in openSprints()")
}

// ExpandDashboardJQLWithScope expands dashboard placeholders with an explicit sprint clause.
func ExpandDashboardJQLWithScope(jql, projectKey, sprintScope string) string {
	jql = strings.ReplaceAll(jql, "{{project}}", MustQuoteJQLProject(projectKey))
	return strings.ReplaceAll(jql, "{{sprint_scope}}", sprintScope)
}
