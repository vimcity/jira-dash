package api

import (
	"encoding/json"
	"fmt"
)

// GetAvailableEpics fetches available epics for an issue
func (c *Client) GetAvailableEpics(issueKey string) ([]struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Status string `json:"status"`
}, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/available-epics", issueKey)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var response struct {
		Epics []struct {
			Key    string `json:"key"`
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"epics"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal epics response: %w", err)
	}

	return response.Epics, nil
}

// UpdateEpicLink updates the epic link for an issue
func (c *Client) UpdateEpicLink(issueKey string, epicKey string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/epic-link", issueKey)

	payload := map[string]interface{}{
		"epic_key": epicKey,
	}

	// If epicKey is empty, send null to clear the epic link
	if epicKey == "" {
		payload["epic_key"] = nil
	}

	body, err := c.put(endpoint, payload)
	if err != nil {
		return nil, fmt.Errorf("failed to update epic link: %w", err)
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal updated issue: %w", err)
	}

	return &issue, nil
}
