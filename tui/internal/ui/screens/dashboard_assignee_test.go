package screens

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/messages"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

func TestDashboardAutocompleteSelectionAssignsIssueAfterPickerHides(t *testing.T) {
	var gotIssueKey string
	var gotAssignee string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s, want PUT", r.Method)
		}
		gotIssueKey = r.URL.Path
		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode request: %v", err)
		}
		gotAssignee = payload["assignee"]
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"key":"ABC-123"}`))
	}))
	defer server.Close()

	d := NewDashboardWithClient(api.NewClient(server.URL))
	d.assignIssueKey = "ABC-123"
	// The autocomplete hides itself before sending this selection message.
	selected := widgets.AutocompleteSelectedMsg{Username: "jdoe", DisplayName: "Jane Doe"}
	_, cmd := d.Update(selected)
	if cmd == nil {
		t.Fatal("selection did not start an assignment")
	}
	result := cmd()
	assigned, ok := result.(messages.IssueAssignedMsg)
	if !ok || assigned.Err != nil || assigned.Issue == nil {
		t.Fatalf("assignment result = %#v", result)
	}
	if gotIssueKey != "/api/issues/ABC-123" || gotAssignee != "jdoe" {
		t.Fatalf("request = %s assignee=%q", gotIssueKey, gotAssignee)
	}
	_, _ = d.Update(result)
	if !d.notification.IsVisible() {
		t.Fatal("successful assignment should show confirmation")
	}
}
