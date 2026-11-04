package jira

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
)

// GetComments returns issue comments.
func (client *Client) GetComments(issueKey string) ([]api.Comment, error) {
	body, _, err := client.doAPI("GET", "/issue/"+url.PathEscape(issueKey)+"/comment", nil, nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Comments []struct {
			ID      string                 `json:"id"`
			Body    string                 `json:"body"`
			Created string                 `json:"created"`
			Updated string                 `json:"updated"`
			Author  map[string]interface{} `json:"author"`
		} `json:"comments"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	out := make([]api.Comment, 0, len(resp.Comments))
	for _, co := range resp.Comments {
		author := mapUserField(co.Author)
		if author == nil {
			author = &api.User{}
		}
		out = append(out, api.Comment{
			ID:      co.ID,
			Author:  *author,
			Body:    co.Body,
			Created: parseJiraTime(co.Created),
			Updated: parseJiraTime(co.Updated),
		})
	}
	return out, nil
}

// AddComment posts a plain-text comment (Jira may store as wiki depending on instance).
func (client *Client) AddComment(issueKey, text string) (*api.Comment, error) {
	payload := map[string]string{"body": text}
	b, _ := json.Marshal(payload)
	body, _, err := client.doAPI("POST", "/issue/"+url.PathEscape(issueKey)+"/comment", nil, b)
	if err != nil {
		return nil, err
	}
	var co struct {
		ID      string                 `json:"id"`
		Body    string                 `json:"body"`
		Created string                 `json:"created"`
		Updated string                 `json:"updated"`
		Author  map[string]interface{} `json:"author"`
	}
	if err := json.Unmarshal(body, &co); err != nil {
		return nil, err
	}
	auth := mapUserField(co.Author)
	if auth == nil {
		auth = &api.User{}
	}
	cmt := &api.Comment{
		ID:      co.ID,
		Author:  *auth,
		Body:    co.Body,
		Created: parseJiraTime(co.Created),
		Updated: parseJiraTime(co.Updated),
	}
	return cmt, nil
}

// GetTransitions lists workflow transitions.
func (client *Client) GetTransitions(issueKey string) ([]api.Transition, error) {
	body, _, err := client.doAPI("GET", "/issue/"+url.PathEscape(issueKey)+"/transitions", url.Values{"expand": {"fields"}}, nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Transitions []struct {
			ID     string                         `json:"id"`
			Name   string                         `json:"name"`
			Fields map[string]api.TransitionField `json:"fields"`
			To     struct {
				ID             string `json:"id"`
				Name           string `json:"name"`
				StatusCategory struct {
					Name string `json:"name"`
				} `json:"statusCategory"`
			} `json:"to"`
		} `json:"transitions"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	var out []api.Transition
	for _, tr := range resp.Transitions {
		toName := tr.To.Name
		out = append(out, api.Transition{
			ID:   tr.ID,
			Name: tr.Name,
			To: api.Status{
				ID:       tr.To.ID,
				Name:     toName,
				Category: tr.To.StatusCategory.Name,
			},
			Fields: tr.Fields,
		})
	}
	return out, nil
}

// TransitionIssue applies a transition id.
func (client *Client) TransitionIssue(issueKey, transitionID string) (*api.Issue, error) {
	return client.TransitionIssueWithFields(issueKey, transitionID, nil)
}

// TransitionIssueWithFields applies transition and optional transition-screen fields.
func (client *Client) TransitionIssueWithFields(issueKey, transitionID string, fields map[string]interface{}) (*api.Issue, error) {
	payload := map[string]interface{}{
		"transition": map[string]string{"id": transitionID},
	}
	if len(fields) > 0 {
		payload["fields"] = fields
	}
	b, _ := json.Marshal(payload)
	if _, _, err := client.doAPI("POST", "/issue/"+url.PathEscape(issueKey)+"/transitions", nil, b); err != nil {
		return nil, err
	}
	return client.GetIssue(issueKey)
}

// UpdateIssue applies partial fields to Jira.
func (client *Client) UpdateIssue(issueKey string, fields map[string]interface{}) (*api.Issue, error) {
	if len(fields) > 0 {
		payload := map[string]interface{}{"fields": fields}
		b, _ := json.Marshal(payload)
		if _, _, err := client.doAPI("PUT", "/issue/"+url.PathEscape(issueKey), nil, b); err != nil {
			return nil, err
		}
	}
	return client.GetIssue(issueKey)
}

// DeleteIssue deletes an issue or subtask.
func (client *Client) DeleteIssue(issueKey string) error {
	_, _, err := client.doAPI("DELETE", "/issue/"+url.PathEscape(issueKey), nil, nil)
	return err
}

// GetSubtasks fetches subtasks in parallel.
func (client *Client) GetSubtasks(parentKey string) ([]api.Issue, error) {
	parent, err := client.GetIssue(parentKey)
	if err != nil {
		return nil, err
	}
	if len(parent.Subtasks) == 0 {
		return nil, nil
	}
	var wg sync.WaitGroup
	mu := sync.Mutex{}
	var out []api.Issue
	var firstErr error
	for _, sk := range parent.Subtasks {
		wg.Add(1)
		go func(key string) {
			defer wg.Done()
			iss, err := client.GetIssue(key)
			mu.Lock()
			defer mu.Unlock()
			if err != nil && firstErr == nil {
				firstErr = err
			}
			if iss != nil {
				out = append(out, *iss)
			}
		}(sk)
	}
	wg.Wait()
	return out, firstErr
}

// CreateSubtask creates a sub-task under parent.
func (client *Client) CreateSubtask(parentKey, summary string) (*api.Issue, error) {
	fields := map[string]interface{}{
		"project":   map[string]string{"key": client.projectKey},
		"summary":   summary,
		"issuetype": map[string]string{"name": client.cfg.JiraSubtaskIssueType},
		"parent":    map[string]string{"key": parentKey},
	}
	payload := map[string]interface{}{"fields": fields}
	b, _ := json.Marshal(payload)
	body, _, err := client.doAPI("POST", "/issue", nil, b)
	if err != nil {
		return nil, err
	}
	var created struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(body, &created); err != nil {
		return nil, err
	}
	return client.GetIssue(created.Key)
}

// CreateIssue creates a top-level issue.
func (client *Client) CreateIssue(summary, description, issueType string, assignee *string, priority *string, labels []string, storyPoints *int, epicKey, parentKey *string) (*api.Issue, error) {
	return client.createIssueInProject(client.projectKey, summary, description, issueType, assignee, priority, labels, storyPoints, epicKey, parentKey)
}

func (client *Client) createIssueInProject(projectKey, summary, description, issueType string, assignee *string, priority *string, labels []string, storyPoints *int, epicKey, parentKey *string) (*api.Issue, error) {
	fields := map[string]interface{}{
		"project":   map[string]string{"key": projectKey},
		"summary":   summary,
		"issuetype": map[string]string{"name": issueType},
	}
	if description != "" {
		fields["description"] = description
	}
	if assignee != nil && *assignee != "" {
		fields["assignee"] = map[string]string{"name": *assignee}
	}
	if priority != nil && *priority != "" {
		fields["priority"] = map[string]string{"name": *priority}
	}
	if len(labels) > 0 {
		fields["labels"] = labels
	}
	if storyPoints != nil {
		fieldID := client.StoryPointsFieldID()
		if fieldID == "" {
			return nil, fmt.Errorf("story points field is not configured; set JIRA_STORY_POINTS_FIELD")
		}
		fields[fieldID] = *storyPoints
	}
	if epicKey != nil && *epicKey != "" {
		fieldID := client.EpicLinkFieldID()
		if fieldID == "" {
			return nil, fmt.Errorf("epic link field is not configured; set JIRA_EPIC_LINK_FIELD")
		}
		fields[fieldID] = *epicKey
	}
	if parentKey != nil && *parentKey != "" {
		fields["parent"] = map[string]string{"key": *parentKey}
	}
	b, _ := json.Marshal(map[string]interface{}{"fields": fields})
	body, _, err := client.doAPI("POST", "/issue", nil, b)
	if err != nil {
		return nil, err
	}
	var created struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(body, &created); err != nil {
		return nil, err
	}
	return client.GetIssue(created.Key)
}

// CloneIssue duplicates an issue with optional summary override.
func (client *Client) CloneIssue(issueKey string, newSummary *string) (*api.Issue, error) {
	src, err := client.GetIssue(issueKey)
	if err != nil {
		return nil, err
	}
	summary := src.Summary + " (Clone)"
	if newSummary != nil && *newSummary != "" {
		summary = *newSummary
	}
	var prio *string
	if src.Priority != nil {
		p := src.Priority.Name
		prio = &p
	}
	projectKey := strings.SplitN(issueKey, "-", 2)[0]
	return client.createIssueInProject(projectKey, summary, src.Description, src.IssueType.Name, nil, prio, src.Labels, src.StoryPoints, nil, nil)
}

// LinkIssues creates an issue link (outward=issueKey, inward=linkedKey) matching Python.
func (client *Client) LinkIssues(outwardKey, inwardKey, linkType string) error {
	outwardKey = strings.TrimSpace(outwardKey)
	inwardKey = strings.TrimSpace(inwardKey)
	if outwardKey == "" || inwardKey == "" {
		return fmt.Errorf("issue key is empty")
	}

	lt, reverseDirection, err := client.resolveIssueLinkType(linkType)
	if err != nil {
		return err
	}
	if reverseDirection {
		outwardKey, inwardKey = inwardKey, outwardKey
	}
	payload := map[string]interface{}{
		"type":         map[string]string{"name": lt},
		"inwardIssue":  map[string]string{"key": inwardKey},
		"outwardIssue": map[string]string{"key": outwardKey},
	}
	b, _ := json.Marshal(payload)
	_, _, err = client.doAPI("POST", "/issueLink", nil, b)
	return err
}

type issueLinkType struct {
	Name    string
	Inward  string
	Outward string
}

func (client *Client) fetchIssueLinkTypes() ([]issueLinkType, error) {
	body, _, err := client.doAPI("GET", "/issueLinkType", nil, nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		IssueLinkTypes []struct {
			Name    string `json:"name"`
			Inward  string `json:"inward"`
			Outward string `json:"outward"`
		} `json:"issueLinkTypes"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	out := make([]issueLinkType, 0, len(resp.IssueLinkTypes))
	for _, lt := range resp.IssueLinkTypes {
		out = append(out, issueLinkType{
			Name:    strings.TrimSpace(lt.Name),
			Inward:  strings.TrimSpace(lt.Inward),
			Outward: strings.TrimSpace(lt.Outward),
		})
	}
	return out, nil
}

// LinkTypeChoices returns user-facing link labels (outward/inward descriptions) for this Jira instance.
func (client *Client) LinkTypeChoices() ([]string, error) {
	types, err := client.fetchIssueLinkTypes()
	if err != nil {
		return nil, err
	}
	return linkTypeChoiceLabels(types), nil
}

func linkTypeChoiceLabels(types []issueLinkType) []string {
	seen := make(map[string]bool)
	var choices []string
	for _, lt := range types {
		for _, label := range []string{lt.Outward, lt.Inward, lt.Name} {
			if label == "" {
				continue
			}
			key := strings.ToLower(label)
			if seen[key] {
				continue
			}
			seen[key] = true
			choices = append(choices, label)
		}
	}
	return choices
}

func matchIssueLinkType(types []issueLinkType, requested string) (name string, reverseDirection bool, ok bool) {
	requested = strings.TrimSpace(requested)
	if requested == "" {
		requested = "Relates"
	}
	for _, lt := range types {
		if strings.EqualFold(requested, lt.Name) || strings.EqualFold(requested, lt.Outward) {
			return lt.Name, false, true
		}
		if strings.EqualFold(requested, lt.Inward) {
			return lt.Name, true, true
		}
	}
	return "", false, false
}

func (client *Client) resolveIssueLinkType(linkType string) (name string, reverseDirection bool, err error) {
	types, err := client.fetchIssueLinkTypes()
	if err != nil {
		return "", false, err
	}
	name, reverseDirection, ok := matchIssueLinkType(types, linkType)
	if !ok {
		return "", false, fmt.Errorf("no issue link type found matching %q", strings.TrimSpace(linkType))
	}
	return name, reverseDirection, nil
}

// UnlinkIssues removes a link between two issues.
func (client *Client) UnlinkIssues(issueKey, linkedKey string) error {
	body, _, err := client.doAPI("GET", "/issue/"+url.PathEscape(issueKey), nil, nil)
	if err != nil {
		return err
	}
	var top map[string]interface{}
	if err := json.Unmarshal(body, &top); err != nil {
		return err
	}
	fields, _ := top["fields"].(map[string]interface{})
	if fields == nil {
		return fmt.Errorf("link not found")
	}
	rawLinks, _ := fields["issuelinks"].([]interface{})
	for _, e := range rawLinks {
		link, ok := e.(map[string]interface{})
		if !ok {
			continue
		}
		var target string
		if out, ok := link["outwardIssue"].(map[string]interface{}); ok {
			target = stringField(out["key"])
		} else if inw, ok := link["inwardIssue"].(map[string]interface{}); ok {
			target = stringField(inw["key"])
		}
		if target != linkedKey {
			continue
		}
		var linkID string
		switch v := link["id"].(type) {
		case string:
			linkID = v
		case float64:
			linkID = fmt.Sprintf("%.0f", v)
		}
		if linkID == "" {
			continue
		}
		_, _, err := client.doAPI("DELETE", "/issueLink/"+url.PathEscape(linkID), nil, nil)
		return err
	}
	return fmt.Errorf("link not found")
}

// CreateProjectVersion creates a new unreleased fix version on a project.
func (client *Client) CreateProjectVersion(projectKey, name string) (*api.Version, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("version name required")
	}
	payload := map[string]string{
		"name":    name,
		"project": projectKey,
	}
	b, _ := json.Marshal(payload)
	body, _, err := client.doAPI("POST", "/version", nil, b)
	if err != nil {
		return nil, err
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	return &api.Version{
		ID:       stringField(raw["id"]),
		Name:     stringField(raw["name"]),
		Released: boolField(raw["released"]),
		Archived: boolField(raw["archived"]),
	}, nil
}

// ProjectVersions returns fix versions for a project.
func (client *Client) ProjectVersions(projectKey string) ([]api.Version, error) {
	body, _, err := client.doAPI("GET", "/project/"+url.PathEscape(projectKey)+"/versions", nil, nil)
	if err != nil {
		return nil, err
	}
	var raw []map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	var out []api.Version
	for _, m := range raw {
		out = append(out, api.Version{
			ID:       stringField(m["id"]),
			Name:     stringField(m["name"]),
			Released: boolField(m["released"]),
			Archived: boolField(m["archived"]),
		})
	}
	return out, nil
}

// Resolutions returns available Jira resolutions.
func (client *Client) Resolutions() ([]api.Resolution, error) {
	body, _, err := client.doAPI("GET", "/resolution", nil, nil)
	if err != nil {
		return nil, err
	}
	var raw []map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	out := make([]api.Resolution, 0, len(raw))
	for _, m := range raw {
		out = append(out, api.Resolution{
			ID:   stringField(m["id"]),
			Name: stringField(m["name"]),
		})
	}
	return out, nil
}

// ProjectComponents returns components.
func (client *Client) ProjectComponents(projectKey string) ([]api.Component, error) {
	body, _, err := client.doAPI("GET", "/project/"+url.PathEscape(projectKey)+"/components", nil, nil)
	if err != nil {
		return nil, err
	}
	var raw []map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	var out []api.Component
	for _, m := range raw {
		out = append(out, api.Component{
			ID:          stringField(m["id"]),
			Name:        stringField(m["name"]),
			Description: stringField(m["description"]),
		})
	}
	return out, nil
}

// ProjectLabels returns distinct labels used in the project (best-effort via search).
func (client *Client) ProjectLabels() ([]string, error) {
	jql := fmt.Sprintf("project = %s ORDER BY updated DESC", config.MustQuoteJQLProject(client.projectKey))
	issues, err := client.SearchIssues(jql, 200)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	var out []string
	for _, iss := range issues {
		for _, l := range iss.Labels {
			if _, ok := seen[l]; !ok {
				seen[l] = struct{}{}
				out = append(out, l)
			}
		}
	}
	return out, nil
}
