package jira

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vimcity/jira-dash/internal/config"
)

func TestSearchIssuesIncludesAutoDiscoveredBuildFields(t *testing.T) {
	fieldReads := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rest/api/2/field":
			fieldReads++
			_ = json.NewEncoder(w).Encode([]jiraField{
				{ID: "customfield_101", Name: "Found in Build"},
				{ID: "customfield_102", Name: "Fixed in Build"},
				{ID: "customfield_103", Name: "Verified in Build"},
			})
		case "/rest/api/2/search":
			for _, field := range []string{"customfield_101", "customfield_102", "customfield_103"} {
				if !containsField(strings.Split(r.URL.Query().Get("fields"), ","), field) {
					t.Errorf("search fields %q do not include %s", r.URL.Query().Get("fields"), field)
				}
			}
			w.Write([]byte(`{"issues":[]}`))
		default:
			t.Errorf("unexpected Jira path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient(&config.Config{JiraURL: server.URL, JiraProjectKey: "PAY"})
	if _, err := client.SearchIssues("project = PAY", 10); err != nil {
		t.Fatal(err)
	}
	if fieldReads != 1 {
		t.Fatalf("field metadata read %d times, want once", fieldReads)
	}
}

func containsField(fields []string, field string) bool {
	for _, candidate := range fields {
		if candidate == field {
			return true
		}
	}
	return false
}
