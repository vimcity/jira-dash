package jira

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
)

// MapEpic maps a Jira issue that is an Epic to api.Epic (matches TUI expectations).
func (client *Client) MapEpic(data []byte) (*api.Epic, error) {
	iss, err := client.MapIssue(data)
	if err != nil {
		return nil, err
	}
	idSet, err := client.getEpicIssueTypeIDSet()
	if err != nil {
		return nil, err
	}
	if !client.issueMatchesResolvedEpicIDs(iss, idSet) {
		return nil, fmt.Errorf("issue %s is issuetype %q (id=%s), not the Epic issuetype for project %q",
			iss.Key, iss.IssueType.Name, iss.IssueType.ID, client.cfg.EpicProjectKey())
	}
	st := iss.Status
	return &api.Epic{
		Key:         iss.Key,
		ID:          iss.ID,
		Summary:     iss.Summary,
		Description: iss.Description,
		Status:      st,
		StatusName:  st.Name,
		IssueCount:  0,
		Created:     iss.Created,
		Updated:     iss.Updated,
	}, nil
}

// ListEpics lists epic-link targets: issues in the epic project whose issuetype ID matches the project's
// configured Epic type(s). Filtering uses Jira's numeric/string issuetype IDs from GET /project/{key},
// not display names in JQL, so Stories/Tasks never leak into the picker when names collide.
func (client *Client) ListEpics() ([]api.Epic, error) {
	idSet, err := client.getEpicIssueTypeIDSet()
	if err != nil {
		return nil, err
	}
	pk := config.MustQuoteJQLProject(client.cfg.EpicProjectKey())
	typeClause := jqlIssueTypeIDsIn(idSet)
	jql := fmt.Sprintf(`project = %s AND issuetype in (%s) ORDER BY created DESC`, pk, typeClause)
	issues, err := client.SearchIssues(jql, 100)
	if err != nil {
		return nil, err
	}
	out := make([]api.Epic, 0, len(issues))
	for _, iss := range issues {
		if !client.issueMatchesResolvedEpicIDs(&iss, idSet) {
			continue
		}
		st := iss.Status
		out = append(out, api.Epic{
			Key:         iss.Key,
			ID:          iss.ID,
			Summary:     iss.Summary,
			Description: iss.Description,
			Status:      st,
			StatusName:  st.Name,
			IssueCount:  0,
			Created:     iss.Created,
			Updated:     iss.Updated,
		})
	}
	return out, nil
}

func jqlIssueTypeIDsIn(idSet map[string]struct{}) string {
	ids := make([]string, 0, len(idSet))
	for id := range idSet {
		id = strings.TrimSpace(id)
		if id != "" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return strings.Join(ids, ",")
}

// getEpicIssueTypeIDSet resolves issuetype IDs from project metadata (cached on success).
func (client *Client) getEpicIssueTypeIDSet() (map[string]struct{}, error) {
	client.mutex.Lock()
	if client.epicIssueTypeIDSet != nil {
		m := client.epicIssueTypeIDSet
		client.mutex.Unlock()
		return m, nil
	}
	client.mutex.Unlock()

	set, err := client.fetchEpicIssueTypeIDsFromProject()
	if err != nil {
		return nil, err
	}
	if len(set) == 0 {
		return nil, fmt.Errorf("no issue types matching %v in Jira project %q — set JIRA_EPIC_ISSUE_TYPES to your Epic type name(s)",
			client.cfg.EpicIssueTypeNames(), client.cfg.EpicProjectKey())
	}

	client.mutex.Lock()
	defer client.mutex.Unlock()
	if client.epicIssueTypeIDSet != nil {
		return client.epicIssueTypeIDSet, nil
	}
	client.epicIssueTypeIDSet = set
	return client.epicIssueTypeIDSet, nil
}

func (client *Client) fetchEpicIssueTypeIDsFromProject() (map[string]struct{}, error) {
	pk := strings.TrimSpace(client.cfg.EpicProjectKey())
	if pk == "" {
		return nil, fmt.Errorf("epic project key is empty")
	}
	body, _, err := client.doAPI("GET", "/project/"+url.PathEscape(pk), nil, nil)
	if err != nil {
		return nil, fmt.Errorf("load project %q for epic issuetype IDs: %w", pk, err)
	}
	var doc struct {
		IssueTypes []struct {
			ID      interface{} `json:"id"`
			Name    string      `json:"name"`
			Subtask bool        `json:"subtask"`
		} `json:"issueTypes"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("parse project %q JSON: %w", pk, err)
	}
	want := client.cfg.EpicIssueTypeNames()
	set := make(map[string]struct{})
	for _, it := range doc.IssueTypes {
		if it.Subtask {
			continue
		}
		name := strings.TrimSpace(it.Name)
		id := normalizeJiraID(it.ID)
		if id == "" || name == "" {
			continue
		}
		for _, w := range want {
			if strings.EqualFold(name, strings.TrimSpace(w)) {
				set[id] = struct{}{}
				break
			}
		}
	}
	return set, nil
}

func normalizeJiraID(v interface{}) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(x)
	case float64:
		return fmt.Sprintf("%.0f", x)
	case json.Number:
		return strings.TrimSpace(x.String())
	default:
		return strings.TrimSpace(fmt.Sprint(x))
	}
}

func (client *Client) issueMatchesResolvedEpicIDs(iss *api.Issue, idSet map[string]struct{}) bool {
	if iss == nil || iss.IssueType.Subtask || len(idSet) == 0 {
		return false
	}
	id := strings.TrimSpace(iss.IssueType.ID)
	if id == "" {
		return false
	}
	_, ok := idSet[id]
	return ok
}

// GetEpic loads one epic by key.
func (client *Client) GetEpic(key string) (*api.Epic, error) {
	body, _, err := client.doAPI("GET", "/issue/"+key, nil, nil)
	if err != nil {
		return nil, err
	}
	return client.MapEpic(body)
}

// EpicIssues returns issues linked to an epic (tries common JQL patterns).
func (client *Client) EpicIssues(epicKey string) ([]api.Issue, error) {
	pk := config.MustQuoteJQLProject(client.projectKey)
	queries := []string{
		fmt.Sprintf(`%s AND %s = %s`, baseProjectJQL(pk), client.epicLinkJQLField(), epicKey),
		fmt.Sprintf(`%s AND parent = %s`, baseProjectJQL(pk), epicKey),
	}
	for _, jql := range queries {
		issues, err := client.SearchIssues(jql, 200)
		if err == nil && len(issues) > 0 {
			return issues, nil
		}
	}
	return nil, nil
}

func (client *Client) epicLinkJQLField() string {
	field := strings.TrimSpace(client.cfg.JiraEpicLinkField)
	if field == "" {
		return `"Epic Link"`
	}
	if strings.HasPrefix(field, "customfield_") {
		return "cf[" + strings.TrimPrefix(field, "customfield_") + "]"
	}
	return `"` + strings.ReplaceAll(field, `"`, `\"`) + `"`
}

func baseProjectJQL(projectTok string) string {
	return fmt.Sprintf("project = %s", projectTok)
}
