package screens

import (
	"fmt"
	"strings"

	"github.com/rgaur/jira-tui/internal/api"
	"github.com/rgaur/jira-tui/internal/config"
)

// CanResolveDefect reports whether the issue type supports the resolve-defect flow.
func CanResolveDefect(issue *api.Issue) bool {
	if !config.ResolveDefectEnabled() || issue == nil {
		return false
	}
	name := strings.TrimSpace(issue.IssueType.Name)
	for _, configured := range config.DefectIssueTypes() {
		if strings.EqualFold(name, strings.TrimSpace(configured)) {
			return true
		}
	}
	return false
}

// IsResolveLikeTransition reports whether a transition should open the resolve-defect modal.
func IsResolveLikeTransition(transitionName, toStatusName string) bool {
	return api.Transition{Name: transitionName, To: api.Status{Name: toStatusName}}.IsResolveLike()
}

// FormatTransitionLabel renders a transition for display in pickers.
func FormatTransitionLabel(transitionName, toStatusName string) string {
	return fmt.Sprintf("%s -> %s", transitionName, toStatusName)
}
