package issue_detail

import (
	"encoding/json"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
)

func keyMsg(s string) tea.KeyMsg {
	switch s {
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
}

func TestRenderEditableFieldsList(t *testing.T) {
	d := NewIssueDetail()
	d.width = 100
	d.height = 40
	d.fieldsVisible = true
	d.editableFields = []api.EditableField{
		{ID: "story_points", Name: "Story Points", Type: "number", Value: json.RawMessage(`3`)},
		{ID: "labels", Name: "Labels", Type: "array", Items: "string", Value: json.RawMessage(`["bug","urgent"]`)},
		{ID: "priority", Name: "Priority", Type: "string", AllowedValues: []api.EditableFieldValue{{ID: "1", Value: "Blocker"}, {ID: "2", Value: "High"}}, Value: json.RawMessage(`{"id":"2"}`)},
		{ID: "assignee", Name: "Assignee", Type: "string", Items: "user", Value: json.RawMessage(`{"name":"jdoe"}`)},
		{ID: "due", Name: "Due Date", Type: "date", Value: json.RawMessage(`"2026-02-01"`), Required: true},
	}
	out := d.renderEditableFields()
	t.Log("\n" + out)
	if len(out) == 0 {
		t.Fatal("empty render")
	}
}

func TestRenderEditableFieldsEditing(t *testing.T) {
	d := NewIssueDetail()
	d.width = 100
	d.height = 40
	d.fieldsVisible = true
	d.fieldEditing = true
	d.selectedField = &api.EditableField{
		ID: "priority", Name: "Priority", Type: "string",
		AllowedValues: []api.EditableFieldValue{{ID: "1", Value: "Blocker"}, {ID: "2", Value: "High"}, {ID: "3", Value: "Medium"}},
	}
	out := d.renderEditableFields()
	t.Log("\n" + out)

	d.fieldEditing = true
	d.selectedField = &api.EditableField{
		ID: "labels", Name: "Labels", Type: "array", Items: "string",
		AllowedValues: []api.EditableFieldValue{{ID: "bug", Value: "bug"}, {ID: "urgent", Value: "urgent"}},
	}
	d.fieldSelectedOptions = map[string]bool{"bug": true}
	d.fieldOptionCursor = 1
	out = d.renderEditableFields()
	t.Log("\n" + out)
}

func TestBackspaceClosesEmptySearch(t *testing.T) {
	d := NewIssueDetail()
	d.fieldsVisible = true
	d.fieldSearch = ""
	_, _ = d.handleEditableFieldsKey(keyMsg("backspace"))
	if d.fieldsVisible {
		t.Fatal("backspace on empty search should close the menu")
	}

	d.fieldsVisible = true
	d.fieldSearch = "abc"
	_, _ = d.handleEditableFieldsKey(keyMsg("backspace"))
	if d.fieldSearch != "ab" || !d.fieldsVisible {
		t.Fatalf("unexpected state: search=%q visible=%v", d.fieldSearch, d.fieldsVisible)
	}
}
