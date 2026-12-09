package api

import (
	"encoding/json"
	"fmt"
	"net/url"
)

func (c *Client) GetEditableFields(issueKey string) ([]EditableField, error) {
	body, err := c.get("/api/issues/" + url.PathEscape(issueKey) + "/editable-fields")
	if err != nil {
		return nil, err
	}
	var fields []EditableField
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, fmt.Errorf("failed to unmarshal editable fields: %w", err)
	}
	return fields, nil
}

func (c *Client) UpdateIssueField(issueKey, fieldID string, value json.RawMessage) (*Issue, error) {
	body, err := c.put(fmt.Sprintf("/api/issues/%s/fields/%s", url.PathEscape(issueKey), url.PathEscape(fieldID)), map[string]json.RawMessage{"value": value})
	if err != nil {
		return nil, err
	}
	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal updated issue: %w", err)
	}
	return &issue, nil
}
