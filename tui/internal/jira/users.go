package jira

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/vimcity/jira-dash/internal/api"
)

// CurrentUser returns the authenticated Jira user (credentials from config).
// Prefer GET /myself — Jira Cloud often has no "username" matching the local-part of email.
func (client *Client) CurrentUser() (*api.User, error) {
	body, _, err := client.doAPI("GET", "/myself", nil, nil)
	if err == nil {
		var raw map[string]interface{}
		if err := json.Unmarshal(body, &raw); err != nil {
			return nil, err
		}
		u := mapUserField(raw)
		if u == nil {
			return nil, fmt.Errorf("jira /myself: empty user payload")
		}
		return u, nil
	}
	// Fallbacks for older servers or unusual auth where /myself is unavailable
	email := strings.TrimSpace(client.cfg.JiraEmail)
	if email != "" {
		if u, err2 := client.GetUser(email); err2 == nil {
			return u, nil
		}
	}
	user := email
	if i := strings.IndexByte(email, '@'); i > 0 {
		user = email[:i]
	}
	return client.GetUser(user)
}

// GetUser loads a user; tries assignable search when /user?username fails (Jira Cloud).
func (client *Client) GetUser(username string) (*api.User, error) {
	q := url.Values{}
	q.Set("username", username)
	body, _, err := client.doAPI("GET", "/user", q, nil)
	if err != nil {
		// Fallback: search assignable users
		q2 := url.Values{}
		q2.Set("query", username)
		q2.Set("maxResults", "10")
		body2, _, err2 := client.doAPI("GET", "/user/search", q2, nil)
		if err2 != nil {
			return nil, err
		}
		var users []map[string]interface{}
		if json.Unmarshal(body2, &users) != nil || len(users) == 0 {
			return nil, err
		}
		for _, u := range users {
			if strings.EqualFold(stringField(u["name"]), username) {
				return mapUserField(u), nil
			}
		}
		return mapUserField(users[0]), nil
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	return mapUserField(raw), nil
}

// AssignableUsers returns users that can be assigned issues in the project.
func (client *Client) AssignableUsers() ([]api.User, error) {
	q := url.Values{}
	q.Set("project", client.projectKey)
	q.Set("maxResults", "1000")
	body, _, err := client.doAPI("GET", "/user/assignable/search", q, nil)
	if err != nil {
		return nil, err
	}
	var raw []map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	out := make([]api.User, 0, len(raw))
	for _, m := range raw {
		if u := mapUserField(m); u != nil {
			out = append(out, *u)
		}
	}
	return out, nil
}
