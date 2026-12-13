package api

import (
	"encoding/json"
	"fmt"
)

// GetChangelog fetches an issue's changelog history (field changes).
func (c *Client) GetChangelog(issueKey string) ([]ChangelogItem, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/changelog", issueKey)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var items []ChangelogItem
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("failed to unmarshal changelog: %w", err)
	}

	return items, nil
}
