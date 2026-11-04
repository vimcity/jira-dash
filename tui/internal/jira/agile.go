package jira

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
)

// BoardID resolves agile board id for the configured project.
func (client *Client) BoardID() (string, error) {
	if client.cfg.JiraBoardID != "" {
		return client.cfg.JiraBoardID, nil
	}
	body, _, err := client.doAgile("GET", "/board", url.Values{"projectKeyOrId": {client.projectKey}}, nil)
	if err != nil {
		return "", err
	}
	var resp struct {
		Values []struct {
			ID interface{} `json:"id"`
		} `json:"values"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", err
	}
	if len(resp.Values) == 0 {
		return "", fmt.Errorf("no boards for project %s", client.projectKey)
	}
	for _, b := range resp.Values {
		bid := sprintIDString(b.ID)
		q := url.Values{"state": {"active"}}
		sb, _, err := client.doAgile("GET", "/board/"+bid+"/sprint", q, nil)
		if err != nil {
			continue
		}
		var sprints struct {
			Values []interface{} `json:"values"`
		}
		if json.Unmarshal(sb, &sprints) == nil && len(sprints.Values) > 0 {
			return bid, nil
		}
	}
	return sprintIDString(resp.Values[0].ID), nil
}

func sprintIDString(v interface{}) string {
	switch x := v.(type) {
	case float64:
		return strconv.FormatInt(int64(x), 10)
	case string:
		return x
	default:
		return fmt.Sprint(x)
	}
}

func mapSprintFromMap(m map[string]interface{}) api.Sprint {
	t0 := parseJiraTime(stringField(m["startDate"]))
	t1 := parseJiraTime(stringField(m["endDate"]))
	var sp, ep *time.Time
	if !t0.IsZero() {
		sp = &t0
	}
	if !t1.IsZero() {
		ep = &t1
	}
	return api.Sprint{
		ID:        sprintIDString(m["id"]),
		Name:      stringField(m["name"]),
		State:     stringField(m["state"]),
		Goal:      stringField(m["goal"]),
		StartDate: sp,
		EndDate:   ep,
	}
}

// GetActiveSprint returns the active sprint, or the soonest future sprint if none active.
func (client *Client) GetActiveSprint() (*api.Sprint, error) {
	bid, err := client.BoardID()
	if err != nil {
		return nil, err
	}
	body, _, err := client.doAgile("GET", "/board/"+bid+"/sprint", url.Values{"state": {"active"}}, nil)
	if err == nil {
		var resp struct {
			Values []map[string]interface{} `json:"values"`
		}
		if json.Unmarshal(body, &resp) == nil && len(resp.Values) > 0 {
			s := mapSprintFromMap(resp.Values[0])
			return &s, nil
		}
	}
	// Future sprints
	body, _, err = client.doAgile("GET", "/board/"+bid+"/sprint", url.Values{"state": {"future"}}, nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Values []map[string]interface{} `json:"values"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Values) == 0 {
		return nil, nil
	}
	s := mapSprintFromMap(resp.Values[0])
	return &s, nil
}

// ListSprints returns sprints for the board, optionally filtered by state (comma-separated).
func (client *Client) ListSprints(stateFilter string) ([]api.Sprint, error) {
	bid, err := client.BoardID()
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if stateFilter != "" {
		q.Set("state", stateFilter)
	}
	var all []api.Sprint
	start := 0
	page := 50
	for {
		q.Set("startAt", fmt.Sprintf("%d", start))
		q.Set("maxResults", fmt.Sprintf("%d", page))
		body, _, err := client.doAgile("GET", "/board/"+bid+"/sprint", q, nil)
		if err != nil {
			return nil, err
		}
		var resp struct {
			Values []map[string]interface{} `json:"values"`
			IsLast bool                     `json:"isLast"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, err
		}
		for _, v := range resp.Values {
			s := mapSprintFromMap(v)
			all = append(all, s)
		}
		if resp.IsLast || len(resp.Values) == 0 {
			break
		}
		start += page
	}
	return all, nil
}

// GetSprint fetches sprint metadata by id.
func (client *Client) GetSprint(sprintID string) (*api.Sprint, error) {
	body, _, err := client.doAgile("GET", "/sprint/"+url.PathEscape(sprintID), nil, nil)
	if err != nil {
		return nil, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, err
	}
	s := mapSprintFromMap(m)
	return &s, nil
}

// SprintIssues returns issues in a sprint (project-scoped JQL).
func (client *Client) SprintIssues(sprintID string) ([]api.Issue, error) {
	jql := fmt.Sprintf("project = %s AND sprint = %s ORDER BY updated DESC", config.MustQuoteJQLProject(client.projectKey), sprintID)
	return client.SearchIssues(jql, 500)
}

// AddIssuesToSprint moves issues into a sprint.
func (client *Client) AddIssuesToSprint(sprintID string, issueKeys []string) error {
	payload := map[string]interface{}{"issues": issueKeys}
	b, _ := json.Marshal(payload)
	_, _, err := client.doAgile("POST", "/sprint/"+url.PathEscape(sprintID)+"/issue", nil, b)
	return err
}
