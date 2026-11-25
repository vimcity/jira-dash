package screens

import (
	"strings"

	"github.com/vimcity/jira-dash/internal/api"
)

var dashboardJQLFields = []string{
	"project", "assignee", "reporter", "issuetype", "status", "statusCategory",
	"priority", "labels", "sprint", "summary", "description", "created", "updated",
}

var dashboardJQLValues = []string{"currentUser()", "openSprints()", "EMPTY", "Bug", "Defect", "Story"}

var dashboardJQLTokens = append(append([]string{}, dashboardJQLFields...), "AND", "OR", "NOT", "ORDER", "BY", "in", "not in", "is EMPTY", "=", "!=", "~", ">=", "<=")

func dashboardJQLCompletions(query string) []string {
	return dashboardJQLCompletionsWithUsers(query, nil)
}

func dashboardJQLCompletionsWithUsers(query string, users []api.TeamMember) []string {
	trimmed := strings.TrimRight(query, " ")
	if strings.TrimSpace(trimmed) == "" {
		return nil
	}
	prefix := trimmed
	if split := strings.LastIndexAny(trimmed, " (,) =~!<>"); split >= 0 {
		prefix = trimmed[split+1:]
	}
	upper := strings.ToUpper(trimmed)
	if strings.Contains(upper, " ORDER BY ") {
		return nil
	}
	candidates := dashboardJQLTokens
	if jqlUserValueExpected(upper) {
		candidates = matchingJQLUsers(prefix, users)
		if prefix == "" {
			candidates = append(candidates, dashboardJQLValues...)
		}
		prefix = ""
	} else if strings.HasSuffix(upper, "=") || strings.HasSuffix(upper, " IN") || strings.HasSuffix(upper, "~") {
		candidates = dashboardJQLValues
		prefix = ""
	} else if strings.HasSuffix(upper, "AND") || strings.HasSuffix(upper, "OR") || strings.HasSuffix(upper, "NOT") {
		candidates = dashboardJQLFields
		prefix = ""
	} else if len(trimmed) != len(query) {
		candidates = dashboardJQLFields
		prefix = ""
	}
	lowerPrefix := strings.ToLower(prefix)
	matches := make([]string, 0, 8)
	for _, token := range candidates {
		if lowerPrefix == "" || strings.HasPrefix(strings.ToLower(token), lowerPrefix) {
			matches = append(matches, token)
			if len(matches) == 8 {
				break
			}
		}
	}
	return matches
}

func jqlUserValueExpected(upperQuery string) bool {
	for _, field := range []string{"ASSIGNEE", "REPORTER"} {
		index := strings.LastIndex(upperQuery, field)
		if index < 0 {
			continue
		}
		suffix := strings.TrimSpace(upperQuery[index+len(field):])
		if strings.HasPrefix(suffix, "=") || strings.HasPrefix(suffix, "IN ") || suffix == "IN" {
			return true
		}
	}
	return false
}

func matchingJQLUsers(prefix string, users []api.TeamMember) []string {
	prefix = strings.ToLower(strings.Trim(strings.TrimSpace(prefix), `"'`))
	matches := make([]string, 0, 8)
	for _, user := range users {
		username := strings.TrimSpace(user.Username)
		if username == "" {
			continue
		}
		if prefix != "" && !strings.Contains(strings.ToLower(username), prefix) && !strings.Contains(strings.ToLower(user.DisplayName), prefix) {
			continue
		}
		matches = append(matches, username)
		if len(matches) == 8 {
			break
		}
	}
	return matches
}

func completeDashboardJQL(query, completion string) string {
	trimmed := strings.TrimRight(query, " \t")
	if len(trimmed) != len(query) {
		return trimmed + " " + completion + " "
	}
	start := len(trimmed)
	for start > 0 {
		ch := trimmed[start-1]
		if strings.ContainsRune(" (),=~!<>", rune(ch)) {
			break
		}
		start--
	}
	return trimmed[:start] + completion + " "
}
