package screens

import (
	"fmt"

	"github.com/rgaur/jira-tui/internal/api"
)

// CanResolveDefect reports whether the issue type supports the resolve-defect flow.
func CanResolveDefect(issue *api.Issue) bool {
	return issue != nil && issue.IssueType.IsBugLike()
}

// IsResolveLikeTransition reports whether a transition should open the resolve-defect modal.
func IsResolveLikeTransition(transitionName, toStatusName string) bool {
	return api.Transition{Name: transitionName, To: api.Status{Name: toStatusName}}.IsResolveLike()
}

// FormatTransitionLabel renders a transition for display in pickers.
func FormatTransitionLabel(transitionName, toStatusName string) string {
	return fmt.Sprintf("%s -> %s", transitionName, toStatusName)
}
