package jira

import (
	"encoding/json"
	"fmt"
	"strings"
)

type jiraField struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func normalizeFieldName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func (client *Client) resolveFieldID(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", nil
	}
	if strings.HasPrefix(trimmed, "customfield_") || !strings.ContainsRune(trimmed, ' ') {
		return trimmed, nil
	}
	return client.lookupFieldIDByName(trimmed)
}

func (client *Client) lookupFieldIDByName(name string) (string, error) {
	body, _, err := client.doAPI("GET", "/field", nil, nil)
	if err != nil {
		return "", err
	}
	var fields []jiraField
	if err := json.Unmarshal(body, &fields); err != nil {
		return "", fmt.Errorf("parse jira fields: %w", err)
	}
	needle := normalizeFieldName(name)
	for _, field := range fields {
		if normalizeFieldName(field.Name) == needle {
			return field.ID, nil
		}
	}
	return "", fmt.Errorf("jira field not found: %s", name)
}

func (client *Client) FixedInBuildFieldID() (string, error) {
	client.mutex.Lock()
	if client.fixedInBuildField != "" {
		id := client.fixedInBuildField
		client.mutex.Unlock()
		return id, nil
	}
	configured := client.cfg.JiraFixedInBuildField
	client.mutex.Unlock()

	if configured != "" {
		id, err := client.resolveFieldID(configured)
		if err != nil {
			return "", err
		}
		client.mutex.Lock()
		client.fixedInBuildField = id
		client.mutex.Unlock()
		return id, nil
	}

	id, err := client.lookupFieldIDByName("Fixed in Build")
	if err != nil {
		return "", err
	}
	client.mutex.Lock()
	client.fixedInBuildField = id
	client.mutex.Unlock()
	return id, nil
}

func (client *Client) FlaggedFieldID() (string, error) {
	client.mutex.Lock()
	if client.flaggedField != "" {
		id := client.flaggedField
		client.mutex.Unlock()
		return id, nil
	}
	configured := client.cfg.JiraFlaggedField
	client.mutex.Unlock()

	if configured != "" {
		id, err := client.resolveFieldID(configured)
		if err != nil {
			return "", err
		}
		client.mutex.Lock()
		client.flaggedField = id
		client.mutex.Unlock()
		return id, nil
	}

	id, err := client.lookupFieldIDByName("Flagged")
	if err != nil {
		return "", err
	}
	client.mutex.Lock()
	client.flaggedField = id
	client.mutex.Unlock()
	return id, nil
}
