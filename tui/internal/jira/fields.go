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

func isMissingFieldError(err error) bool {
	return err != nil && strings.HasPrefix(err.Error(), "jira field not found:")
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
	needle := normalizeFieldName(name)
	client.mutex.Lock()
	if client.jiraFieldsLoaded {
		id := client.jiraFields[needle]
		loadErr := client.jiraFieldsErr
		client.mutex.Unlock()
		if id != "" {
			return id, nil
		}
		if loadErr != nil {
			return "", loadErr
		}
		return "", fmt.Errorf("jira field not found: %s", name)
	}
	client.mutex.Unlock()

	body, _, err := client.doAPI("GET", "/field", nil, nil)
	if err != nil {
		client.mutex.Lock()
		client.jiraFieldsLoaded = true
		client.jiraFieldsErr = err
		client.mutex.Unlock()
		return "", err
	}
	var fields []jiraField
	if err := json.Unmarshal(body, &fields); err != nil {
		return "", fmt.Errorf("parse jira fields: %w", err)
	}
	fieldMap := make(map[string]string, len(fields))
	for _, field := range fields {
		fieldMap[normalizeFieldName(field.Name)] = field.ID
	}
	client.mutex.Lock()
	client.jiraFields = fieldMap
	client.jiraFieldsLoaded = true
	client.mutex.Unlock()
	if id := fieldMap[needle]; id != "" {
		return id, nil
	}
	return "", fmt.Errorf("jira field not found: %s", name)
}

func (client *Client) fieldID(configured, fallback string) (string, error) {
	if strings.TrimSpace(configured) != "" {
		return client.resolveFieldID(configured)
	}
	return client.lookupFieldIDByName(fallback)
}

func (client *Client) FoundInBuildFieldID() (string, error) {
	client.mutex.Lock()
	if client.foundInBuildField != "" {
		id := client.foundInBuildField
		client.mutex.Unlock()
		return id, nil
	}
	configured := client.cfg.JiraFoundInBuildField
	client.mutex.Unlock()

	id, err := client.fieldID(configured, "Found in Build")
	if err != nil {
		return "", err
	}
	client.mutex.Lock()
	client.foundInBuildField = id
	client.mutex.Unlock()
	return id, nil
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

	id, err := client.fieldID(configured, "Fixed in Build")
	if err != nil {
		return "", err
	}
	client.mutex.Lock()
	client.fixedInBuildField = id
	client.mutex.Unlock()
	return id, nil
}

func (client *Client) VerifiedInBuildFieldID() (string, error) {
	client.mutex.Lock()
	if client.verifiedInBuildField != "" {
		id := client.verifiedInBuildField
		client.mutex.Unlock()
		return id, nil
	}
	configured := client.cfg.JiraVerifiedInBuildField
	client.mutex.Unlock()

	id, err := client.fieldID(configured, "Verified in Build")
	if err != nil {
		return "", err
	}
	client.mutex.Lock()
	client.verifiedInBuildField = id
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

	id, err := client.fieldID(configured, "Flagged")
	if err != nil {
		return "", err
	}
	client.mutex.Lock()
	client.flaggedField = id
	client.mutex.Unlock()
	return id, nil
}
