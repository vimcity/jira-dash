package sprintscope

import (
	"strings"

	"github.com/vimcity/jira-dash/internal/api"
)

// ResolveCurrentScope returns the first active sprint and IDs for every active sprint.
func ResolveCurrentScope(client *api.Client) (primary *api.Sprint, sprintIDs []string, err error) {
	if client == nil {
		return nil, nil, nil
	}

	active, err := client.ListSprints("active")
	if err != nil {
		return nil, nil, err
	}
	if len(active) == 0 {
		return nil, nil, nil
	}
	primary = &active[0]
	sprintIDs = make([]string, 0, len(active))
	for _, sprint := range active {
		sprintIDs = append(sprintIDs, sprint.ID)
	}
	return primary, sprintIDs, nil
}

// SprintInClause returns JQL for an explicit sprint scope.
func SprintInClause(sprintIDs []string) string {
	if len(sprintIDs) == 0 {
		return "sprint in openSprints()"
	}
	return "sprint in (" + strings.Join(sprintIDs, ", ") + ")"
}
