package issue_detail

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
)

func TestGenericNumberEditorFocusesAndSavesTypedValue(t *testing.T) {
	for _, entry := range []string{"field list", "field shortcut"} {
		t.Run(entry, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			values := make(chan json.RawMessage, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPut || r.URL.Path != "/api/issues/DEMO-1/fields/customfield_10016" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				var body struct {
					Value json.RawMessage `json:"value"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				values <- body.Value
				points := 8
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(api.Issue{Key: "DEMO-1", StoryPoints: &points})
			}))
			defer server.Close()
			d := NewIssueDetailWithClient(api.NewClient(server.URL))
			d.issue = &api.Issue{Key: "DEMO-1"}
			field := api.EditableField{ID: "customfield_10016", Name: "Story Points", Type: "number", Value: json.RawMessage("5")}
			if entry == "field shortcut" {
				d.requestedField = "Story Points"
				d.Update(editableFieldsLoadedMsg{fields: []api.EditableField{field}})
			} else {
				d.fieldsVisible = true
				d.editableFields = []api.EditableField{field}
				d.handleEditableFieldsKey(tea.KeyMsg{Type: tea.KeyEnter})
			}
			if !d.fieldInput.Focused() {
				t.Fatal("field input was not focused")
			}
			d.handleEditableFieldsKey(tea.KeyMsg{Type: tea.KeyCtrlE})
			d.handleEditableFieldsKey(tea.KeyMsg{Type: tea.KeyBackspace})
			d.handleEditableFieldsKey(runeMsg('8'))
			if got := d.fieldInput.Value(); got != "8" {
				t.Fatalf("typed value = %q, want 8", got)
			}
			_, cmd := d.handleEditableFieldsKey(tea.KeyMsg{Type: tea.KeyEnter})
			if cmd == nil {
				t.Fatal("save command missing")
			}
			result := cmd()
			value := <-values
			if string(value) != "8" {
				t.Fatalf("saved JSON value = %s, want numeric 8", value)
			}
			if d.fieldInput.Focused() {
				t.Fatal("saved editor retained focus")
			}
			d.Update(result)
			if d.issue.StoryPoints == nil || *d.issue.StoryPoints != 8 {
				t.Fatal("updated issue did not retain saved story points")
			}
		})
	}
}

func TestGenericFieldEscapeBlursEditorWithoutSaving(t *testing.T) {
	d := NewIssueDetailWithClient(nil)
	d.fieldsVisible = true
	d.editableFields = []api.EditableField{{ID: "summary", Name: "Summary", Type: "string", Value: json.RawMessage(`"Before"`)}}
	d.handleEditableFieldsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if !d.fieldInput.Focused() {
		t.Fatal("field input was not focused")
	}
	_, cmd := d.handleEditableFieldsKey(escMsg())
	if cmd != nil || d.fieldInput.Focused() || d.fieldEditing || !d.fieldsVisible {
		t.Fatal("Escape should blur the editor and return to the field list without saving")
	}
}
