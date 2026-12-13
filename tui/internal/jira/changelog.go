package jira

import (
	"encoding/json"
	"net/url"

	"github.com/vimcity/jira-dash/internal/api"
)

// GetChangelog returns the recent field-change history for an issue. The
// /issue/{key} endpoint with expand=changelog carries author, field,
// from/to values, and timestamps per change — enough to say who moved an
// issue and where it moved from.
func (client *Client) GetChangelog(issueKey string) ([]api.ChangelogItem, error) {
	body, _, err := client.doAPI("GET", "/issue/"+url.PathEscape(issueKey),
		url.Values{"expand": {"changelog"}}, nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Changelog struct {
			Histories []struct {
				Author  map[string]interface{} `json:"author"`
				Created string                 `json:"created"`
				Items   []struct {
					Field      string `json:"field"`
					FromString string `json:"fromString"`
					ToString   string `json:"toString"`
				} `json:"items"`
			} `json:"histories"`
		} `json:"changelog"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	out := make([]api.ChangelogItem, 0)
	for _, history := range resp.Changelog.Histories {
		author := mapUserField(history.Author)
		if author == nil {
			author = &api.User{}
		}
		created := parseJiraTime(history.Created)
		for _, item := range history.Items {
			out = append(out, api.ChangelogItem{
				ID:       history.Created + ":" + item.Field,
				Author:   *author,
				Field:    item.Field,
				FromText: item.FromString,
				ToText:   item.ToString,
				Created:  created,
			})
		}
	}
	return out, nil
}
