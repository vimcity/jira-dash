package jira

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/rgaur/jira-tui/internal/api"
	"github.com/rgaur/jira-tui/internal/config"
)

// SearchIssues runs a JQL search (adds ORDER BY updated DESC when missing).
func (client *Client) SearchIssues(jql string, maxResults int) ([]api.Issue, error) {
	if maxResults <= 0 {
		maxResults = 100
	}
	if !strings.Contains(strings.ToLower(jql), "order by") {
		jql = strings.TrimSpace(jql) + " ORDER BY updated DESC"
	}
	q := url.Values{}
	q.Set("jql", jql)
	q.Set("maxResults", fmt.Sprintf("%d", maxResults))
	_, _ = client.FlaggedFieldID()
	q.Set("fields", strings.Join(client.searchFieldNames(), ","))
	body, _, err := client.doAPI("GET", "/search", q, nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Issues []json.RawMessage `json:"issues"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	out := make([]api.Issue, 0, len(resp.Issues))
	for _, raw := range resp.Issues {
		iss, err := client.MapIssue(raw)
		if err != nil {
			continue
		}
		out = append(out, *iss)
	}
	return out, nil
}

func (client *Client) searchFieldNames() []string {
	fields := []string{
		"summary",
		"status",
		"priority",
		"issuetype",
		"assignee",
		"reporter",
		"created",
		"updated",
		"labels",
		"parent",
		"subtasks",
	}

	client.mutex.Lock()
	defer client.mutex.Unlock()

	customFields := []string{
		client.cfg.JiraStoryPointsField,
		client.storyPointsField,
		"customfield_10016",
		"customfield_10142",
		client.cfg.JiraFlaggedField,
		client.flaggedField,
		"customfield_10021",
		client.cfg.JiraEpicLinkField,
		client.epicLinkField,
		"customfield_10014",
		"customfield_10008",
		"customfield_10100",
		"customfield_10014_summary",
		"customfield_10008_summary",
		"customfield_10100_summary",
		"customfield_10240",
		"customfield_10020",
		"customfield_10104",
	}

	seen := make(map[string]struct{}, len(fields)+len(customFields))
	out := make([]string, 0, len(fields)+len(customFields))
	for _, field := range fields {
		if field == "" {
			continue
		}
		if _, ok := seen[field]; ok {
			continue
		}
		seen[field] = struct{}{}
		out = append(out, field)
	}
	for _, field := range customFields {
		if field == "" {
			continue
		}
		if _, ok := seen[field]; ok {
			continue
		}
		seen[field] = struct{}{}
		out = append(out, field)
	}
	return out
}

// SearchIssuesSimple builds JQL from filters, excluding sub-task issue types.
func (client *Client) SearchIssuesSimple(status, assignee, sprintID, reporter, priority string, maxResults int) ([]api.Issue, error) {
	parts := []string{fmt.Sprintf("project = %s", config.MustQuoteJQLProject(client.projectKey))}
	parts = append(parts, api.ExcludeSubtasksJQLClause)
	if status != "" {
		parts = append(parts, fmt.Sprintf(`status = "%s"`, escapeJQLString(status)))
	}
	if assignee != "" {
		if strings.EqualFold(assignee, "unassigned") {
			parts = append(parts, "assignee is EMPTY")
		} else {
			parts = append(parts, fmt.Sprintf(`assignee = "%s"`, escapeJQLString(assignee)))
		}
	}
	if sprintID != "" {
		parts = append(parts, fmt.Sprintf("sprint = %s", sprintID))
	}
	if reporter != "" {
		parts = append(parts, fmt.Sprintf(`reporter = "%s"`, escapeJQLString(reporter)))
	}
	if priority != "" {
		parts = append(parts, fmt.Sprintf("priority = %s", priority))
	}
	jql := strings.Join(parts, " AND ") + " ORDER BY updated DESC"
	return client.SearchIssues(jql, maxResults)
}

func escapeJQLString(s string) string {
	return strings.ReplaceAll(s, `"`, `\"`)
}

// GetIssue fetches one issue by key.
func (client *Client) GetIssue(key string) (*api.Issue, error) {
	body, _, err := client.doAPI("GET", "/issue/"+url.PathEscape(key), nil, nil)
	if err != nil {
		return nil, err
	}
	return client.MapIssue(body)
}

// KeywordsToJQL builds JQL from keyword list (AND, summary/description contains).
func KeywordsToJQL(projectKey string, keywords []string) string {
	if len(keywords) == 0 {
		return ""
	}
	var parts []string
	for _, kw := range keywords {
		escaped := strings.ReplaceAll(kw, `"`, `\"`)
		parts = append(parts, fmt.Sprintf(`(summary ~ "%s" OR description ~ "%s")`, escaped, escaped))
	}
	jql := strings.Join(parts, " AND ")
	if projectKey != "" {
		jql = fmt.Sprintf("project = %s AND %s", config.MustQuoteJQLProject(projectKey), jql)
	}
	return jql + " ORDER BY updated DESC"
}
