package screens

import (
	"fmt"

	"github.com/rgaur/jira-tui/internal/api"
	"github.com/rgaur/jira-tui/internal/config"
)

// FindTransitionForm returns the configured form for an issue transition.
func FindTransitionForm(issue *api.Issue, transitionName, toStatusName string) (config.TransitionFormProfile, bool) {
	if issue == nil {
		return config.TransitionFormProfile{}, false
	}
	forms, err := config.LoadTransitionForms()
	if err != nil {
		return config.TransitionFormProfile{}, false
	}
	for _, form := range forms {
		if form.Matches(issue.IssueType.Name, transitionName, toStatusName) {
			return form, true
		}
	}
	return config.TransitionFormProfile{}, false
}

// CanResolveDefect remains as a compatibility helper for callers using the old name.
func CanResolveDefect(issue *api.Issue) bool {
	_, ok := FindTransitionForm(issue, "resolve", "done")
	return ok
}

// IsResolveLikeTransition reports whether a transition resembles a configured resolve action.
func IsResolveLikeTransition(transitionName, toStatusName string) bool {
	return api.Transition{Name: transitionName, To: api.Status{Name: toStatusName}}.IsResolveLike()
}

// FormatTransitionLabel renders a transition for display in pickers.
func FormatTransitionLabel(transitionName, toStatusName string) string {
	return fmt.Sprintf("%s -> %s", transitionName, toStatusName)
}
