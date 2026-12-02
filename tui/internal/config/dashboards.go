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
	ID          string `json:"id"`
	Name        string `json:"name"`
	JQL         string `json:"jql,omitempty"`
	Resolver    string `json:"resolver,omitempty"` // Deprecated; translated to JQL for older configs.
	Enabled     bool   `json:"enabled"`
	Pinned      bool   `json:"pinned,omitempty"`
	DefaultView bool   `json:"default_view,omitempty"`
	Priority    int    `json:"priority,omitempty"` // Lower = earlier in tab order. Omitted uses default order.
}

// DefaultDashboardProfiles returns generic views that work without a config file.
func DefaultDashboardProfiles() []DashboardProfile {
	issueTypeClause := "issuetype not in subTaskIssueTypes()"
	return []DashboardProfile{
		{
			ID:          "project-issues",
			Name:        "All Issues",
			JQL:         "project = {{project}} AND " + issueTypeClause + " ORDER BY updated DESC",
			Enabled:     true,
			Pinned:      true,
			DefaultView: true,
		},
		{
			ID:      "assigned-current-sprints",
			Name:    "Assigned to Me · Current Sprints",
			JQL:     "project = {{project}} AND assignee = currentUser() AND {{sprint_scope}} AND " + issueTypeClause + " ORDER BY updated DESC",
			Enabled: true,
			Pinned:  true,
		},
		{
			ID:      "created-by-me",
			Name:    "Created by Me",
			JQL:     "project = {{project}} AND reporter = currentUser() AND " + issueTypeClause + " ORDER BY updated DESC",
			Enabled: true,
			Pinned:  true,
		},
		{
			ID:      "code-review",
			Name:    "Code Review Tasks",
			JQL:     "assignee = currentUser() AND issuetype in subTaskIssueTypes() AND {{sprint_scope}} ORDER BY updated DESC",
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
	seenOverrides := make(map[string]bool)
	for _, override := range normalizeDashboardProfiles(overrides) {
		switch override.ID {
		case "assigned":
			override.ID = "assigned-current-sprints"
			override.Pinned = true
		case "created":
			override.ID = "created-by-me"
			override.Pinned = true
		}
		if seenOverrides[override.ID] {
			continue
		}
		seenOverrides[override.ID] = true
		if index, ok := byID[override.ID]; ok {
			defaults[index] = override
			continue
		}
		defaults = append(defaults, override)
	}
	sortDashboardProfiles(defaults)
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

// SaveDashboardProfiles persists named views under the user's Jira TUI config.
func SaveDashboardProfiles(profiles []DashboardProfile) error {
	path, err := dashboardConfigPathForWrite()
	if err != nil {
		return err
	}
	profiles = normalizeDashboardProfiles(profiles)
	pinned := 0
	for _, profile := range profiles {
		if profile.Pinned {
			pinned++
		}
	}
	if pinned > 10 {
		return fmt.Errorf("at most 10 dashboard views can be pinned")
	}
	data, err := json.MarshalIndent(struct {
		Dashboards []DashboardProfile `json:"dashboards"`
	}{Dashboards: profiles}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0600)
}

func dashboardConfigPathForWrite() (string, error) {
	if explicit := strings.TrimSpace(os.Getenv("JIRA_TUI_DASHBOARDS_FILE")); explicit != "" {
		return explicit, nil
	}
	if configHome := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); configHome != "" {
		return filepath.Join(configHome, "jira-tui", "dashboards.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "jira-tui", "dashboards.json"), nil
}

func sortDashboardProfiles(profiles []DashboardProfile) {
	byID := make(map[string]int, len(profiles))
	for i, p := range profiles {
		byID[p.ID] = i
	}
	priority := func(p DashboardProfile) int {
		if p.Priority != 0 {
			return p.Priority
		}
		return byID[p.ID]
	}
	for i := 1; i < len(profiles); i++ {
		j := i
		for j > 0 && priority(profiles[j-1]) > priority(profiles[j]) {
			profiles[j-1], profiles[j] = profiles[j], profiles[j-1]
			j--
		}
	}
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
