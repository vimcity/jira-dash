package jira

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/config"
)

func TestMapIssueBuildFields(t *testing.T) {
	client := NewClient(&config.Config{
		JiraFoundInBuildField:    "customfield_101",
		JiraFixedInBuildField:    "customfield_102",
		JiraVerifiedInBuildField: "customfield_103",
	})
	issue, err := client.MapIssue([]byte(`{
		"key":"PAY-1",
		"id":"1",
		"fields":{
			"issuetype":{"name":"Defect"},
			"customfield_101":{"value":"Build 10"},
			"customfield_102":"Build 11",
			"customfield_103":[{"name":"Verified 12"}]
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if issue.FoundInBuild != "Build 10" || issue.FixedInBuild != "Build 11" || issue.VerifiedInBuild != "Verified 12" {
		t.Fatalf("build fields = (%q, %q, %q)", issue.FoundInBuild, issue.FixedInBuild, issue.VerifiedInBuild)
	}
}
