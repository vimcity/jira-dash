package jira

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vimcity/jira-dash/internal/config"
)

func TestEditableFieldsMapsJiraEditMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/rest/api/2/issue/PAY-1/editmeta" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"fields":{"customfield_10142":{"name":"Story Points","required":false,"schema":{"type":"number"}},"customfield_9":{"name":"Severity","required":true,"schema":{"type":"option"},"allowedValues":[{"id":"10","value":"Major"}]}}}`))
	}))
	defer server.Close()

	fields, err := NewClient(&config.Config{JiraURL: server.URL}).EditableFields("PAY-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) != 2 {
		t.Fatalf("got %d fields, want 2", len(fields))
	}
	found := map[string]bool{}
	for _, field := range fields {
		found[field.ID] = true
		if field.ID == "customfield_9" && (!field.Required || field.Type != "option" || len(field.AllowedValues) != 1 || field.AllowedValues[0].ID != "10") {
			t.Fatalf("incorrect option field metadata: %#v", field)
		}
	}
	if !found["customfield_10142"] {
		t.Fatal("Story Points metadata missing")
	}
}
