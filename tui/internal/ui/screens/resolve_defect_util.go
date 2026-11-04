package screens

import (
	"fmt"
	"strings"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
)

// FindTransitionForm returns a configured form or one synthesized from Jira's transition metadata.
func FindTransitionForm(issue *api.Issue, transition api.Transition) (config.TransitionFormProfile, bool) {
	if issue == nil {
		return config.TransitionFormProfile{}, false
	}
	if forms, err := config.LoadTransitionForms(); err == nil {
		for _, form := range forms {
			if form.Matches(issue.IssueType.Name, transition.Name, transition.To.Name) {
				return form, true
			}
		}
	}
	return transitionFormFromMetadata(transition)
}

func transitionFormFromMetadata(transition api.Transition) (config.TransitionFormProfile, bool) {
	if len(transition.Fields) == 0 {
		return config.TransitionFormProfile{}, false
	}
	fields := make([]config.TransitionFormField, 0, len(transition.Fields))
	for key, metadata := range transition.Fields {
		name := strings.ToLower(strings.TrimSpace(key + " " + metadata.Name))
		field := ""
		switch {
		case strings.Contains(name, "resolution"):
			field = "resolution"
		case strings.Contains(name, "fixversion") || strings.Contains(name, "fix version"):
			field = "fix_versions"
		case strings.Contains(name, "comment"):
			field = "comment"
		default:
			if metadata.Required {
				return config.TransitionFormProfile{}, false
			}
			continue
		}
		fields = append(fields, config.TransitionFormField{Name: field, Required: metadata.Required})
	}
	if len(fields) == 0 {
		return config.TransitionFormProfile{}, false
	}
	return config.TransitionFormProfile{
		ID:      "jira-metadata-" + transition.ID,
		Name:    "Complete transition",
		Enabled: true,
		Fields:  fields,
	}, true
}

// CanResolveDefect remains as a compatibility helper for callers using the old name.
func CanResolveDefect(issue *api.Issue) bool {
	_, ok := FindTransitionForm(issue, api.Transition{Name: "resolve", To: api.Status{Name: "done"}})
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
