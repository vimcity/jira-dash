package issues

import (
	"fmt"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rgaur/jira-tui/internal/api"
	"github.com/rgaur/jira-tui/internal/config"
	"github.com/rgaur/jira-tui/internal/sprintscope"
)

// openSprintJQL scopes issues to the logical current sprint, including numbered
// sibling lanes when they are active for the same window.
func openSprintJQL(projectKey string, sprintIDs []string) string {
	clauses := []string{sprintscope.SprintInClause(sprintIDs), api.ExcludeSubtasksJQLClause}
	if pk := projectKey; pk != "" {
		clauses = append([]string{"project = " + config.MustQuoteJQLProject(pk)}, clauses...)
	}
	return fmt.Sprintf("%s ORDER BY updated DESC", strings.Join(clauses, " AND "))
}

// snapshotIssuesForSprintFilter saves the current issue list before replacing it with
// open-sprint JQL results so the toggle can be turned off without a reload.
func (i *Issues) snapshotIssuesForSprintFilter() {
	if len(i.preSprintFilterIssues) > 0 {
		return
	}
	i.preSprintFilterIssues = make([]api.Issue, len(i.issues))
	copy(i.preSprintFilterIssues, i.issues)
}

// restorePreSprintIssues puts back the issue list from before the sprint filter was enabled.
func (i *Issues) restorePreSprintIssues() {
	if len(i.preSprintFilterIssues) == 0 {
		if len(i.cachedStartupIssues) > 0 {
			i.issues = make([]api.Issue, len(i.cachedStartupIssues))
			copy(i.issues, i.cachedStartupIssues)
		}
		return
	}
	i.issues = make([]api.Issue, len(i.preSprintFilterIssues))
	copy(i.issues, i.preSprintFilterIssues)
}

type sprintScopeLoadedMsg struct {
	sprints    []api.Sprint
	currentIDs []string
	quick      bool
	err        error
}

func (i *Issues) loadSprintScopeOptions(quick bool) tea.Cmd {
	return func() tea.Msg {
		all, err := i.apiClient.ListSprints("")
		if err != nil {
			return sprintScopeLoadedMsg{quick: quick, err: err}
		}
		_, _, currentIDs, scopeErr := sprintscope.ResolveCurrentScope(i.apiClient)
		if scopeErr != nil {
			return sprintScopeLoadedMsg{quick: quick, err: scopeErr}
		}
		return sprintScopeLoadedMsg{sprints: nearbySprints(all, currentIDs), currentIDs: currentIDs, quick: quick}
	}
}

func nearbySprints(all []api.Sprint, currentIDs []string) []api.Sprint {
	current := make(map[string]bool, len(currentIDs))
	for _, id := range currentIDs {
		current[id] = true
	}
	var currentStart, currentEnd *time.Time
	for _, sprint := range all {
		if !current[sprint.ID] {
			continue
		}
		if sprint.StartDate != nil && (currentStart == nil || sprint.StartDate.Before(*currentStart)) {
			currentStart = sprint.StartDate
		}
		if sprint.EndDate != nil && (currentEnd == nil || sprint.EndDate.After(*currentEnd)) {
			currentEnd = sprint.EndDate
		}
	}
	selected := make(map[string]bool, len(currentIDs))
	for _, id := range currentIDs {
		selected[id] = true
	}
	var previousEnd, nextStart *time.Time
	for _, sprint := range all {
		if sprint.StartDate == nil || sprint.EndDate == nil || current[sprint.ID] {
			continue
		}
		if currentStart != nil && sprint.EndDate.Before(*currentStart) && (previousEnd == nil || sprint.EndDate.After(*previousEnd)) {
			previousEnd = sprint.EndDate
		}
		if currentEnd != nil && sprint.StartDate.After(*currentEnd) && (nextStart == nil || sprint.StartDate.Before(*nextStart)) {
			nextStart = sprint.StartDate
		}
	}
	for _, sprint := range all {
		if previousEnd != nil && sprint.EndDate != nil && sprint.EndDate.Equal(*previousEnd) {
			selected[sprint.ID] = true
		}
		if nextStart != nil && sprint.StartDate != nil && sprint.StartDate.Equal(*nextStart) {
			selected[sprint.ID] = true
		}
	}
	result := make([]api.Sprint, 0, len(selected))
	for _, sprint := range all {
		if selected[sprint.ID] {
			result = append(result, sprint)
		}
	}
	sort.SliceStable(result, func(a, b int) bool {
		if result[a].StartDate == nil || result[b].StartDate == nil {
			return result[a].Name < result[b].Name
		}
		return result[a].StartDate.Before(*result[b].StartDate)
	})
	return result
}

// toggleOpenSprintFilter enables or disables the selected sprint scope.
func (i *Issues) toggleOpenSprintFilter() (tea.Model, tea.Cmd) {
	if i.openSprintsOnly {
		return i.clearSprintScope()
	}
	return i, i.loadSprintScopeOptions(true)
}

func (i *Issues) applySprintScope(sprints []api.Sprint) (tea.Model, tea.Cmd) {
	if len(sprints) == 0 {
		return i.clearSprintScope()
	}
	if !i.openSprintsOnly {
		i.snapshotIssuesForSprintFilter()
	}
	i.sprintScopeIDs = make([]string, 0, len(sprints))
	for _, sprint := range sprints {
		i.sprintScopeIDs = append(i.sprintScopeIDs, sprint.ID)
	}
	i.openSprintsOnly = true
	i.loading = true
	return i, tea.Batch(i.spinner.Tick, i.loadOpenSprintIssues())
}

func (i *Issues) clearSprintScope() (tea.Model, tea.Cmd) {
	i.openSprintsOnly = false
	i.sprintScopeIDs = nil
	i.restorePreSprintIssues()
	i.applyFilters()
	i.preSprintFilterIssues = nil
	return i, nil
}
