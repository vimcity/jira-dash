package screens

import (
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/ui/screens/issue_detail"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
	"testing"
)

func TestDashboardThemePickerFocusPolicy(t *testing.T) {
	for _, test := range []struct {
		name string
		open func(*Dashboard)
	}{
		{"find editing", func(d *Dashboard) { d.findModal.Show() }},
		{"transition", func(d *Dashboard) { d.transitionModal.Show("DEMO-1") }},
		{"resolve", func(d *Dashboard) { d.resolveDefectModal.Show(nil, "done", "Done", config.TransitionFormProfile{}) }},
		{"subtasks", func(d *Dashboard) { d.subtasksModal.Show("DEMO-1", "Example") }},
		{"inbox", func(d *Dashboard) { d.inboxModal.Show() }},
		{"saved views", func(d *Dashboard) { d.dashboardSelector.Show("views", []widgets.SelectorItem{}) }},
		{"sprint", func(d *Dashboard) { d.sprintScopeModal.Show(nil, "") }},
		{"JQL editing", func(d *Dashboard) { d.jqlModal.Show("query") }},
		{"view name editing", func(d *Dashboard) { d.viewNameModal.Show("name") }},
		{"assign autocomplete", func(d *Dashboard) { d.assignAutocomplete.Show() }},
		{"JQL history", func(d *Dashboard) { d.jqlHistoryDropdown.Open([]string{"query"}) }},
		{"delete confirmation", func(d *Dashboard) { d.confirmDeleteView = true }},
		{"issue viewer", func(d *Dashboard) {
			d.showIssueDetail = true
			d.issueDetail = issue_detail.NewIssueDetailWithClient(&api.Client{})
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			dashboard := NewDashboardWithClient(&api.Client{})
			if !dashboard.CanOpenThemePicker() {
				t.Fatal("plain dashboard did not permit theme picker")
			}
			test.open(dashboard)
			if dashboard.CanOpenThemePicker() {
				t.Fatalf("theme picker allowed during %s", test.name)
			}
		})
	}
}

func TestThemeHelpIsSearchableInEveryScope(t *testing.T) {
	for _, scope := range []HelpScope{HelpScopeDashboard, HelpScopeIssueDetail, HelpScopeAll} {
		found := false
		for _, section := range helpSections(scope) {
			for _, item := range filterShortcutItems(section.Items, "theme") {
				if item.Desc != "" {
					found = true
				}
			}
		}
		if !found {
			t.Fatalf("theme search missing in %s help", scope)
		}
	}
}
