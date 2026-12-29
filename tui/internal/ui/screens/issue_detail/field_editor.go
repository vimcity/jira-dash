package issue_detail

import (
	"encoding/json"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/logging"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

func (d *IssueDetail) handleEditableFieldsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "esc" {
		if d.fieldEditing {
			d.fieldInput.Blur()
			d.fieldEditing = false
			d.selectedField = nil
			return d, nil
		}
		d.fieldsVisible = false
		d.fieldSearch = ""
		return d, nil
	}
	if d.fieldEditing {
		field := d.selectedField
		if field != nil && (field.Type == "user" || field.Items == "user") {
			d.fieldEditing = false
			d.fieldsVisible = true
			d.selectedField = nil
			return d, nil
		}
		if field == nil {
			d.fieldEditing = false
			return d, nil
		}
		if len(field.AllowedValues) > 0 {
			switch msg.String() {
			case "space":
				if field.Type == "array" && d.fieldOptionCursor < len(field.AllowedValues) {
					id := field.AllowedValues[d.fieldOptionCursor].ID
					d.fieldSelectedOptions[id] = !d.fieldSelectedOptions[id]
				}
			case "up", "k":
				if d.fieldOptionCursor > 0 {
					d.fieldOptionCursor--
				}
			case "down", "j":
				if d.fieldOptionCursor < len(field.AllowedValues)-1 {
					d.fieldOptionCursor++
				}
			case "enter":
				option := field.AllowedValues[d.fieldOptionCursor]
				var value interface{} = map[string]string{"id": option.ID}
				if field.Type == "array" {
					values := make([]interface{}, 0, len(d.fieldSelectedOptions))
					for _, candidate := range field.AllowedValues {
						if d.fieldSelectedOptions[candidate.ID] {
							values = append(values, map[string]string{"id": candidate.ID})
						}
					}
					value = values
				}
				return d.saveGenericField(field, value)
			}
			return d, nil
		}
		switch msg.String() {
		case "enter":
			value := d.fieldInput.Value()
			var typed interface{} = value
			if field.Type == "number" {
				number := json.Number(value)
				typed = number
			}
			return d.saveGenericField(field, typed)
		case "backspace":
			var cmd tea.Cmd
			d.fieldInput, cmd = d.fieldInput.Update(msg)
			return d, cmd
		default:
			var cmd tea.Cmd
			d.fieldInput, cmd = d.fieldInput.Update(msg)
			return d, cmd
		}
	}
	switch msg.String() {
	case "up", "k":
		if d.fieldsCursor > 0 {
			d.fieldsCursor--
		}
	case "down", "j":
		if d.fieldsCursor < len(d.matchingEditableFields())-1 {
			d.fieldsCursor++
		}
	case "backspace":
		// Backspace with an empty filter acts as "back": close the panel.
		if d.fieldSearch == "" {
			d.fieldsVisible = false
			return d, nil
		}
		runes := []rune(d.fieldSearch)
		d.fieldSearch = string(runes[:len(runes)-1])
		d.fieldsCursor = 0
		if d.fieldsCursor >= len(d.matchingEditableFields()) {
			d.fieldsCursor = 0
		}
	case "enter":
		fields := d.matchingEditableFields()
		if len(fields) == 0 || d.fieldsCursor >= len(fields) {
			return d, nil
		}
		field := fields[d.fieldsCursor]
		d.selectedField = &field
		d.fieldEditing = true
		d.fieldOptionCursor = 0
		if field.Type == "user" || field.Items == "user" {
			d.fieldsVisible = false
			return d, d.autocomplete.Show()
		}
		if len(field.AllowedValues) > 0 {
			d.fieldSelectedOptions = make(map[string]bool)
			if field.Type == "array" {
				var selected []struct {
					ID string `json:"id"`
				}
				_ = json.Unmarshal(field.Value, &selected)
				for _, option := range selected {
					d.fieldSelectedOptions[option.ID] = true
				}
			}
			for index, option := range field.AllowedValues {
				if strings.Contains(string(field.Value), option.ID) {
					d.fieldOptionCursor = index
					if field.Type != "array" {
						break
					}
				}
			}
		} else {
			value := ""
			if len(field.Value) > 0 {
				_ = json.Unmarshal(field.Value, &value)
				if value == "" {
					value = strings.Trim(string(field.Value), `"`)
				}
			}
			d.fieldInput.SetValue(value)
			return d, d.fieldInput.Focus()
		}
	default:
		if len(msg.String()) == 1 {
			d.fieldSearch += msg.String()
			d.fieldsCursor = 0
			if d.fieldsCursor >= len(d.matchingEditableFields()) {
				d.fieldsCursor = 0
			}
		}
	}
	return d, nil
}

func (d *IssueDetail) matchingEditableFields() []api.EditableField {
	query := strings.ToLower(strings.TrimSpace(d.fieldSearch))
	matched := make([]api.EditableField, 0, len(d.editableFields))
	for _, field := range d.editableFields {
		if query == "" || strings.Contains(strings.ToLower(field.Name), query) || strings.Contains(strings.ToLower(field.ID), query) {
			matched = append(matched, field)
		}
	}
	return matched
}

func (d *IssueDetail) saveGenericField(field *api.EditableField, value interface{}) (tea.Model, tea.Cmd) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return d, d.notification.Show("Could not encode field value: "+err.Error(), widgets.NotificationError)
	}
	d.fieldsVisible = false
	d.fieldEditing = false
	d.fieldInput.Blur()
	d.fieldSaving = true
	d.pendingFieldName = field.Name
	logging.DebugLog("generic field update started field_id=%s field_name=%q", field.ID, field.Name)
	issueKey := d.issue.Key
	return d, func() tea.Msg {
		issue, err := d.apiClient.UpdateIssueField(issueKey, field.ID, encoded)
		if err != nil {
			logging.DebugLog("generic field update failed issue=%s field_id=%s error=%q", issueKey, field.ID, err.Error())
		} else {
			logging.DebugLog("generic field update succeeded issue=%s field_id=%s", issueKey, field.ID)
		}
		return issueUpdatedMsg{issue: issue, err: err}
	}
}

func fieldCurrentLabel(field api.EditableField) string {
	if len(field.AllowedValues) > 0 {
		var current []map[string]interface{}
		if json.Unmarshal(field.Value, &current) == nil && len(current) > 0 {
			labels := make([]string, 0, len(current))
			for _, value := range current {
				for _, option := range field.AllowedValues {
					if fmt.Sprint(value["id"]) == option.ID {
						labels = append(labels, option.Value)
						break
					}
				}
			}
			return strings.Join(labels, ", ")
		}
		var single map[string]interface{}
		if json.Unmarshal(field.Value, &single) == nil {
			for _, option := range field.AllowedValues {
				if fmt.Sprint(single["id"]) == option.ID {
					return option.Value
				}
			}
		}
	}
	var text string
	if json.Unmarshal(field.Value, &text) == nil {
		return text
	}
	// Plain string arrays (e.g. labels without allowed-value metadata).
	var textList []string
	if json.Unmarshal(field.Value, &textList) == nil && len(textList) > 0 {
		return strings.Join(textList, ", ")
	}
	// User objects: prefer displayName, then name.
	var user map[string]interface{}
	if json.Unmarshal(field.Value, &user) == nil {
		for _, key := range []string{"displayName", "name"} {
			if value, ok := user[key].(string); ok && value != "" {
				return value
			}
		}
	}
	return strings.Trim(string(field.Value), `\"`)
}
