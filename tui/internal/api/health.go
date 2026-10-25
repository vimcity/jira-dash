package api

import (
	"encoding/json"
)

func (c *Client) HealthCheck() (bool, error) {
	body, err := c.get("/health")
	if err != nil {
		return false, err
	}

	var health map[string]interface{}
	if err := json.Unmarshal(body, &health); err != nil {
		return false, err
	}

	jiraStatus, ok := health["jira"].(string)
	if !ok || jiraStatus != "connected" {
		return false, nil
	}

	return true, nil
}

// Epic represents a Jira epic
