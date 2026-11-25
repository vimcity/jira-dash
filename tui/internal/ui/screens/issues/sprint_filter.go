package issues

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/sprintscope"
)

// openSprintJQL scopes issues to the selected sprint IDs, or open sprints by default.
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
		_, currentIDs, scopeErr := sprintscope.ResolveCurrentScope(i.apiClient)
		if scopeErr != nil {
			return sprintScopeLoadedMsg{quick: quick, err: scopeErr}
		}
		return sprintScopeLoadedMsg{sprints: sprintscope.NearbySprints(all, currentIDs), currentIDs: currentIDs, quick: quick}
	}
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
