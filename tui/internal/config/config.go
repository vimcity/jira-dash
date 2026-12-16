// Package config loads Jira and server settings from the environment.
package config

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds Jira credentials and project settings (from environment / .env).
type Config struct {
	JiraURL                  string
	JiraEmail                string
	JiraAPIToken             string
	JiraProjectKey           string
	JiraDefaultIssueType     string
	JiraSubtaskIssueType     string
	JiraEpicProjectKey       string
	JiraEpicIssueTypes       []string // issue type names treated as Epics (epic link targets); default Epic
	JiraAuthType             string   // bearer | basic
	JiraBoardID              string
	JiraEpicLinkField        string
	JiraSprintField          string
	JiraStoryPointsField     string
	JiraFoundInBuildField    string
	JiraFixedInBuildField    string
	JiraVerifiedInBuildField string
	JiraFlaggedField         string
}

// LoadDotEnv loads the configured env file, or .env from the current or parent directory.
// Existing process environment variables take precedence.
func LoadDotEnv() {
	if path := strings.TrimSpace(os.Getenv("JIRA_TUI_ENV_FILE")); path != "" {
		LoadDotEnvFile(path)
		return
	}
	for _, path := range []string{".env", "../.env"} {
		LoadDotEnvFile(path)
	}
}

// LoadDotEnvFile loads one .env-style file; only sets keys that are unset.
func LoadDotEnvFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	data = TrimBOM(data)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
			val = val[1 : len(val)-1]
		}
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}

// FromEnv builds Config from environment variables.
func FromEnv() (*Config, error) { return fromEnv(true) }

// FromEnvGlobal builds Config without requiring JIRA_PROJECT_KEY; for
// global-scope consumers like jira-notify that query across projects.
func FromEnvGlobal() (*Config, error) { return fromEnv(false) }

func fromEnv(requireProject bool) (*Config, error) {
	LoadDotEnv()
	url := strings.TrimRight(os.Getenv("JIRA_URL"), "/")
	if url == "" {
		return nil, fmt.Errorf("JIRA_URL is required")
	}
	email := os.Getenv("JIRA_EMAIL")
	if email == "" {
		return nil, fmt.Errorf("JIRA_EMAIL is required")
	}
	token := os.Getenv("JIRA_TOKEN")
	if token == "" {
		token = os.Getenv("JIRA_API_TOKEN")
	}
	if token == "" {
		return nil, fmt.Errorf("JIRA_TOKEN or JIRA_API_TOKEN is required")
	}
	project := strings.TrimSpace(os.Getenv("JIRA_PROJECT_KEY"))
	if project == "" && requireProject {
		return nil, fmt.Errorf("JIRA_PROJECT_KEY is required")
	}
	epicProj := os.Getenv("JIRA_EPIC_PROJECT_KEY")
	if epicProj == "" {
		epicProj = project
	}
	auth := strings.ToLower(strings.TrimSpace(os.Getenv("JIRA_AUTH_TYPE")))
	if auth == "" {
		auth = "auto"
	}

	epicTypes := parseCommaSeparated(os.Getenv("JIRA_EPIC_ISSUE_TYPES"))
	if len(epicTypes) == 0 {
		epicTypes = []string{"Epic"}
	}
	defaultIssueType := strings.TrimSpace(os.Getenv("JIRA_DEFAULT_ISSUE_TYPE"))
	if defaultIssueType == "" {
		defaultIssueType = "Task"
	}
	subtaskIssueType := strings.TrimSpace(os.Getenv("JIRA_SUBTASK_ISSUE_TYPE"))
	if subtaskIssueType == "" {
		subtaskIssueType = "Sub-task"
	}

	return &Config{
		JiraURL:                  url,
		JiraEmail:                email,
		JiraAPIToken:             token,
		JiraProjectKey:           project,
		JiraDefaultIssueType:     defaultIssueType,
		JiraSubtaskIssueType:     subtaskIssueType,
		JiraEpicProjectKey:       epicProj,
		JiraEpicIssueTypes:       epicTypes,
		JiraAuthType:             auth,
		JiraBoardID:              os.Getenv("JIRA_BOARD_ID"),
		JiraEpicLinkField:        os.Getenv("JIRA_EPIC_LINK_FIELD"),
		JiraSprintField:          os.Getenv("JIRA_SPRINT_FIELD"),
		JiraStoryPointsField:     os.Getenv("JIRA_STORY_POINTS_FIELD"),
		JiraFoundInBuildField:    os.Getenv("JIRA_FOUND_IN_BUILD_FIELD"),
		JiraFixedInBuildField:    os.Getenv("JIRA_FIXED_IN_BUILD_FIELD"),
		JiraVerifiedInBuildField: os.Getenv("JIRA_VERIFIED_IN_BUILD_FIELD"),
		JiraFlaggedField:         os.Getenv("JIRA_FLAGGED_FIELD"),
	}, nil
}

func envBool(name string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return value
}

func parseCommaSeparated(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		t := strings.TrimSpace(p)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

// EpicProjectKey returns the project used for epic listing JQL.
func (c *Config) EpicProjectKey() string {
	if c.JiraEpicProjectKey != "" {
		return c.JiraEpicProjectKey
	}
	return c.JiraProjectKey
}

// EpicIssueTypeNames returns issue type names used when listing epic-link targets.
func (c *Config) EpicIssueTypeNames() []string {
	if c != nil && len(c.JiraEpicIssueTypes) > 0 {
		return c.JiraEpicIssueTypes
	}
	return []string{"Epic"}
}

// MustQuoteJQLProject quotes a project key for JQL when it may contain special chars.
func MustQuoteJQLProject(key string) string {
	if key == "" {
		return key
	}
	if strings.ContainsAny(key, " -") || strings.Contains(key, ".") {
		return fmt.Sprintf("'%s'", key)
	}
	return key
}

// TrimBOM removes UTF-8 BOM if present (sometimes seen in .env files).
func TrimBOM(b []byte) []byte {
	return bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})
}
