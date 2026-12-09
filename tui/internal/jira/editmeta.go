package jira

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/vimcity/jira-dash/internal/api"
)

type editMetaField struct {
	Name          string                   `json:"name"`
	Required      bool                     `json:"required"`
	Schema        map[string]interface{}   `json:"schema"`
	AllowedValues []map[string]interface{} `json:"allowedValues"`
}

func (client *Client) EditableFields(issueKey string) ([]api.EditableField, error) {
	body, _, err := client.doAPI("GET", "/issue/"+url.PathEscape(issueKey)+"/editmeta", nil, nil)
	if err != nil {
		return nil, err
	}
	var response struct {
		Fields map[string]editMetaField `json:"fields"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("parse Jira edit metadata: %w", err)
	}
	fields := make([]api.EditableField, 0, len(response.Fields))
	for id, field := range response.Fields {
		editable := api.EditableField{ID: id, Name: field.Name, Required: field.Required}
		if field.Schema != nil {
			editable.Type = stringField(field.Schema["type"])
			editable.Items = stringField(field.Schema["items"])
		}
		for _, option := range field.AllowedValues {
			editable.AllowedValues = append(editable.AllowedValues, api.EditableFieldValue{
				ID: stringField(option["id"]), Value: stringField(option["value"]), Name: stringField(option["name"]),
			})
		}
		fields = append(fields, editable)
	}
	return fields, nil
}
