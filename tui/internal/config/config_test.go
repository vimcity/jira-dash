package config

import "testing"

func TestBehaviorOverrides(t *testing.T) {
	t.Setenv("JIRA_TUI_PAIR_SPRINT_LANES", "true")
	t.Setenv("JIRA_TUI_ENABLE_CODE_REVIEW", "true")
	t.Setenv("JIRA_TUI_DEFECT_ISSUE_TYPES", "Bug,Defect")
	t.Setenv("JIRA_TUI_CREATED_LOOKBACK_DAYS", "42")

	if !PairSprintLanesEnabled() || !CodeReviewEnabled() {
		t.Fatal("expected sprint pairing and code review overrides to be enabled")
	}
	if got := DefectIssueTypes(); len(got) != 2 || got[1] != "Defect" {
		t.Fatalf("DefectIssueTypes() = %v, want [Bug Defect]", got)
	}
	if got := CreatedIssueLookbackDays(); got != 42 {
		t.Fatalf("CreatedIssueLookbackDays() = %d, want 42", got)
	}
}

func TestBehaviorDefaults(t *testing.T) {
	t.Setenv("JIRA_TUI_PAIR_SPRINT_LANES", "")
	t.Setenv("JIRA_TUI_ENABLE_CODE_REVIEW", "")
	t.Setenv("JIRA_TUI_DEFECT_ISSUE_TYPES", "")
	t.Setenv("JIRA_TUI_CREATED_LOOKBACK_DAYS", "")

	if PairSprintLanesEnabled() || CodeReviewEnabled() {
		t.Fatal("expected optional workflow features to be disabled by default")
	}
	if got := DefectIssueTypes(); len(got) != 1 || got[0] != "Bug" {
		t.Fatalf("DefectIssueTypes() = %v, want [Bug]", got)
	}
	if got := CreatedIssueLookbackDays(); got != 30 {
		t.Fatalf("CreatedIssueLookbackDays() = %d, want 30", got)
	}
}
