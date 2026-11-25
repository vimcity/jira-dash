package config

import "testing"

func TestDefaultResolveFormSupportsBugAndDefect(t *testing.T) {
	var form TransitionFormProfile
	for _, candidate := range DefaultTransitionForms() {
		if candidate.ID == "resolve" {
			form = candidate
		}
	}
	if !form.Enabled {
		t.Fatal("default resolve form should be enabled")
	}
	for _, issueType := range []string{"Bug", "Defect"} {
		if !form.Matches(issueType, "Resolve", "Done") {
			t.Errorf("default resolve form should match %s", issueType)
		}
	}
	for _, field := range []string{"resolution", "fix_versions", "fixed_in_build", "comment"} {
		if !form.HasField(field) {
			t.Errorf("default resolve form missing %q", field)
		}
	}
}
