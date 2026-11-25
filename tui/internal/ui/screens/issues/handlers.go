package issues

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/keybindings"
	"github.com/vimcity/jira-dash/internal/ui/messages"
	"github.com/vimcity/jira-dash/internal/ui/screens"
	"github.com/vimcity/jira-dash/internal/ui/screens/issue_detail"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

// Update handles all messages and updates the Issues screen state
// This is the main message handler that implements tea.Model interface
func (i *Issues) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if i.showIssueDetail && i.issueDetail != nil {
		if cmd, handled := i.issueDetail.HandleSubtasksMessage(msg); handled {
			return i, cmd
		}
	}

	switch msg := msg.(type) {
	case issuesCacheLoadedMsg:
		if msg.err == nil && !i.dataLoaded {
			i.applyCache(msg.cache)
		}
		return i, nil

	case sprintScopeLoadedMsg:
		if msg.err != nil {
			i.sprintScopeModal.ShowError(msg.err.Error())
			return i, i.notification.Show("Sprint scope failed: "+msg.err.Error(), widgets.NotificationError)
		}
		if msg.quick {
			return i.applySprintScope(msg.sprints)
		}
		selectedIDs := i.sprintScopeIDs
		if len(selectedIDs) == 0 {
			selectedIDs = msg.currentIDs
		}
		i.sprintScopeModal.ShowMulti(msg.sprints, selectedIDs)
		return i, nil

	case widgets.SelectSprintsCmd:
		return i.applySprintScope(msg.Sprints)

	case tea.WindowSizeMsg:
		return i.handleWindowResize(msg)

	case messages.IssuesLoadedMsg:
		return i.handleIssuesLoaded(msg)

	case messages.SubtasksLoadedMsg:
		return i.handleSubtasksLoaded(msg)

	case messages.TransitionsLoadedMsg:
		return i.handleTransitionsLoaded(msg)

	case messages.IssueTransitionedMsg:
		return i.handleIssueTransitioned(msg)

	case messages.IssueResolvedMsg:
		return i.handleIssueResolved(msg)

	case widgets.NotificationMsg:
		if i.showIssueDetail && i.issueDetail != nil {
			_, cmd := i.issueDetail.Update(msg)
			return i, cmd
		}
		cmd := i.notification.Update(msg)
		return i, cmd

	case widgets.AutocompleteSelectedMsg:
		return i.handleAutocompleteSelected(msg)

	case widgets.AutocompleteCancelledMsg:
		return i.handleAutocompleteCancelled(msg)

	case messages.SubtaskCreatedMsg:
		return i.handleSubtaskCreated(msg)

	case messages.SubtaskAssignedMsg:
		return i.handleSubtaskAssigned(msg)

	case messages.SubtaskDeletedMsg:
		return i.handleSubtaskDeleted(msg)

	case messages.SubtaskRenamedMsg:
		return i.handleSubtaskRenamed(msg)

	case messages.IssueSearchedMsg:
		return i.handleIssueSearched(msg)

	case messages.IssueAssignedMsg:
		return i.handleIssueAssigned(msg)

	case messages.IssueClonedMsg:
		return i.handleIssueCloned(msg)

	case messages.IssueUpdatedMsg:
		return i.handleIssueUpdated(msg)

	case messages.IssueFlaggedMsg:
		return i.handleIssueFlagged(msg)

	case messages.JQLSearchedMsg:
		return i.handleJQLSearched(msg)

	case messages.ScheduledRefreshMsg:
		// Scheduled refresh at the configured weekday refresh time - reload all data
		return i.handleScheduledRefresh()

	// Widget command messages - delegate to API then update widget
	case widgets.LoadSubtasksCmd:
		return i.handleLoadSubtasksCmd(msg)

	case widgets.CreateSubtaskCmd:
		return i.handleCreateSubtaskCmd(msg)

	case widgets.AssignSubtaskCmd:
		return i.handleAssignSubtaskCmd(msg)

	case widgets.DeleteSubtaskCmd:
		return i.handleDeleteSubtaskCmd(msg)

	case widgets.RenameSubtaskCmd:
		return i.handleRenameSubtaskCmd(msg)

	case widgets.LoadTransitionsCmd:
		return i.handleLoadTransitionsCmd(msg)

	case widgets.TransitionIssueCmd:
		return i.handleTransitionIssueCmd(msg)

	case widgets.LoadTransitionsForModalCmd:
		return i.handleLoadTransitionsForModalCmd(msg)

	case widgets.TransitionIssueFromModalCmd:
		return i.handleTransitionIssueFromModalCmd(msg)

	case widgets.LoadResolveDefectMetadataCmd:
		return i.handleLoadResolveDefectMetadataCmd(msg)

	case screens.ResolveDefectVersionsLoadedMsg:
		return i, screens.HandleResolveDefectVersionsLoaded(i.resolveDefectModal, i.notification, msg)

	case screens.ResolveDefectResolutionsLoadedMsg:
		return i, screens.HandleResolveDefectResolutionsLoaded(i.resolveDefectModal, i.notification, msg)

	case widgets.ResolveDefectFromModalCmd:
		return i.handleResolveDefectFromModalCmd(msg)

	case tea.KeyMsg:
		return i.handleKeyboard(msg)

	case tea.MouseMsg:
		return i.handleMouse(msg)

	default:
		return i.handleDefault(msg)
	}
}

// Message Handlers

func (i *Issues) handleWindowResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	i.width = msg.Width
	i.height = msg.Height
	// Update bubble-table size
	i.issueTable.SetWidth(msg.Width)
	i.issueTable.SetPageSize(i.getVisibleRowCount())
	// Update modal screen sizes
	i.searchModal.SetScreenSize(msg.Width, msg.Height)
	// Forward to issue detail view if active
	if i.showIssueDetail && i.issueDetail != nil {
		_, cmd := i.issueDetail.Update(msg)
		return i, cmd
	}
	return i, nil
}

func (i *Issues) handleIssuesLoaded(msg messages.IssuesLoadedMsg) (tea.Model, tea.Cmd) {
	i.loading = false
	i.dataLoaded = true // Mark data as loaded
	if msg.Err != nil {
		i.isLoadingMore = false
		i.err = msg.Err
		if i.openSprintsOnly {
			i.openSprintsOnly = false
			i.sprintScopeIDs = nil
			i.restorePreSprintIssues()
			i.applyFilters()
			return i, i.notification.Show("Sprint filter failed: "+msg.Err.Error(), widgets.NotificationError)
		}
	} else {
		if i.isLoadingMore {
			i.issues = mergeIssues(i.issues, msg.Issues)
		} else {
			i.issues = msg.Issues
		}
		i.applyFilters()

		// Cache startup issues for restoration after JQL/sprint searches.
		// Do not overwrite with sprint-filtered results.
		if !i.openSprintsOnly && (len(i.cachedStartupIssues) == 0 || i.currentPage == 1) {
			i.cachedStartupIssues = make([]api.Issue, len(msg.Issues))
			copy(i.cachedStartupIssues, msg.Issues)
		}

		// Reset loading more flag after applying filters
		i.isLoadingMore = false

		// Save fresh data to cache for next startup
		i.saveToCache()
	}
	return i, nil
}

func (i *Issues) handleSubtasksLoaded(msg messages.SubtasksLoadedMsg) (tea.Model, tea.Cmd) {
	screens.HandleSubtasksLoaded(i.subtasksModal, msg)
	return i, nil
}

func (i *Issues) handleTransitionsLoaded(msg messages.TransitionsLoadedMsg) (tea.Model, tea.Cmd) {
	screens.HandleTransitionsLoaded(i.subtasksModal, i.transitionModal, msg)
	return i, nil
}

func (i *Issues) handleIssueTransitioned(msg messages.IssueTransitionedMsg) (tea.Model, tea.Cmd) {
	// Clear loading state
	i.subtasksModal.ClearOperationLoading()

	if msg.Err != nil {
		return i, i.notification.Show("Failed to transition Issue: "+msg.Err.Error(), widgets.NotificationError)
	}
	if msg.Issue != nil {
		// Update the issue in filtered list
		i.updateIssueInLists(msg.Issue)
		// Re-sort by current sort column to maintain user's sort preference
		if i.sortColumn != widgets.ColUpdated || !i.sortDesc {
			widgets.SortAPIIssuesByColumn(i.filtered, i.sortColumn, i.sortDesc)
		}
		// Refresh table widget to show updated status
		i.issueTable.SetIssues(i.filtered)

		// Reload subtasks modal if open to refresh the UI
		if i.subtasksModal.IsVisible() {
			parentKey := i.subtasksModal.GetParentKey()
			reloadCmd := func() tea.Msg {
				return widgets.LoadSubtasksCmd{ParentKey: parentKey}
			}
			return i, tea.Batch(
				i.notification.Show("Issue status updated", widgets.NotificationSuccess),
				reloadCmd,
			)
		}
		return i, i.notification.Show("Issue status updated", widgets.NotificationSuccess)
	}
	return i, nil
}

func (i *Issues) handleAutocompleteSelected(msg widgets.AutocompleteSelectedMsg) (tea.Model, tea.Cmd) {
	// Forward to subtasks modal if visible (for subtask assignment)
	if i.subtasksModal.IsVisible() {
		cmd := i.subtasksModal.UpdateWithMsg(msg)
		if cmd != nil {
			return i, cmd
		}
	}

	// User selected a team member from autocomplete for main issues list assignment
	if i.assignIssueKey != "" {
		i.assignmentInProgress = true
		return i, tea.Batch(
			i.assignmentSpinner.Tick,
			i.assignIssue(i.assignIssueKey, msg.Username),
		)
	}
	return i, nil
}

func (i *Issues) handleAutocompleteCancelled(msg widgets.AutocompleteCancelledMsg) (tea.Model, tea.Cmd) {
	// Forward to subtasks modal if visible
	if i.subtasksModal.IsVisible() {
		cmd := i.subtasksModal.UpdateWithMsg(msg)
		if cmd != nil {
			return i, cmd
		}
	}

	// User cancelled autocomplete for main issues list (ESC)
	i.assignIssueKey = ""
	return i, nil
}

func (i *Issues) handleSubtaskCreated(msg messages.SubtaskCreatedMsg) (tea.Model, tea.Cmd) {
	return i, screens.HandleSubtaskCreated(i.subtasksModal, i.notification, msg)
}

func (i *Issues) handleSubtaskAssigned(msg messages.SubtaskAssignedMsg) (tea.Model, tea.Cmd) {
	return i, screens.HandleSubtaskAssigned(i.subtasksModal, i.notification, msg, true)
}

func (i *Issues) handleSubtaskDeleted(msg messages.SubtaskDeletedMsg) (tea.Model, tea.Cmd) {
	return i, screens.HandleSubtaskDeleted(i.subtasksModal, i.notification, msg)
}

func (i *Issues) handleSubtaskRenamed(msg messages.SubtaskRenamedMsg) (tea.Model, tea.Cmd) {
	return i, screens.HandleSubtaskRenamed(i.subtasksModal, i.notification, msg)
}

func (i *Issues) handleIssueSearched(msg messages.IssueSearchedMsg) (tea.Model, tea.Cmd) {
	i.searchModal.SetLoading(false)
	if msg.Err != nil {
		// Show error notification but keep modal open
		return i, i.notification.Show("Search failed: "+msg.Err.Error(), widgets.NotificationError)
	} else if msg.Issue != nil {
		// Close modal
		i.searchModal.Hide()

		// Filter to show ONLY this issue (exact match)
		i.filtered = []api.Issue{*msg.Issue}
		i.issueTable.SetIssues(i.filtered)

		// Show notification
		return i, i.notification.Show(fmt.Sprintf("Found %s (showing only this issue)", msg.Issue.Key), widgets.NotificationSuccess)
	}
	return i, nil
}

func (i *Issues) handleIssueAssigned(msg messages.IssueAssignedMsg) (tea.Model, tea.Cmd) {
	// Clear assignment loading state
	i.assignmentInProgress = false

	if msg.Err != nil {
		// Show error notification
		return i, i.notification.Show("Assign failed: "+msg.Err.Error(), widgets.NotificationError)
	}
	if msg.Issue != nil {
		// Autocomplete already closed when user selected
		i.assignIssueKey = ""

		i.updateIssueInLists(msg.Issue)
		// Re-sort by current sort column to maintain user's sort preference
		if i.sortColumn != widgets.ColUpdated || !i.sortDesc {
			widgets.SortAPIIssuesByColumn(i.filtered, i.sortColumn, i.sortDesc)
		}
		// Refresh table widget to show updated assignee
		i.issueTable.SetIssues(i.filtered)

		return i, i.notification.Show("Issue assigned successfully", widgets.NotificationSuccess)
	}
	return i, nil
}

func (i *Issues) handleIssueCloned(msg messages.IssueClonedMsg) (tea.Model, tea.Cmd) {
	if msg.Err != nil {
		// Show error notification
		return i, i.notification.Show("Clone failed: "+msg.Err.Error(), widgets.NotificationError)
	}
	if msg.Issue != nil {
		// Add cloned issue to the filtered list
		i.filtered = append(i.filtered, *msg.Issue)
		// Also add to main issues list to keep them in sync
		i.issues = append(i.issues, *msg.Issue)
		// Refresh table widget to show new issue
		i.issueTable.SetIssues(i.filtered)

		return i, i.notification.Show(fmt.Sprintf("Issue cloned: %s", msg.Issue.Key), widgets.NotificationSuccess)
	}
	return i, nil
}

func (i *Issues) handleIssueUpdated(msg messages.IssueUpdatedMsg) (tea.Model, tea.Cmd) {
	if msg.Issue == nil {
		return i, nil
	}
	i.updateIssueInLists(msg.Issue)
	// Re-sort by current sort column to maintain user's sort preference
	// (don't re-sort if using the default backend sort; keep order)
	if i.sortColumn != widgets.ColUpdated || !i.sortDesc {
		// User has explicitly set a sort order different from default
		widgets.SortAPIIssuesByColumn(i.filtered, i.sortColumn, i.sortDesc)
	}
	// Re-render the table widget with the updated slice
	i.issueTable.SetIssues(i.filtered)
	return i, nil
}

func (i *Issues) handleIssueFlagged(msg messages.IssueFlaggedMsg) (tea.Model, tea.Cmd) {
	if msg.Err != nil {
		return i, i.notification.Show("Failed to update flag: "+msg.Err.Error(), widgets.NotificationError)
	}
	if msg.Issue == nil {
		return i, nil
	}
	i.updateIssueInLists(msg.Issue)
	// Re-sort by current sort column to maintain user's sort preference
	if i.sortColumn != widgets.ColUpdated || !i.sortDesc {
		widgets.SortAPIIssuesByColumn(i.filtered, i.sortColumn, i.sortDesc)
	}
	i.issueTable.SetIssues(i.filtered)
	i.saveToCache()
	if msg.Issue.Flagged {
		return i, i.notification.Show("Issue flagged", widgets.NotificationSuccess)
	}
	return i, i.notification.Show("Issue unflagged", widgets.NotificationSuccess)
}

func (i *Issues) updateIssueInLists(updated *api.Issue) {
	if updated == nil {
		return
	}
	for idx, issue := range i.issues {
		if issue.Key == updated.Key {
			i.issues[idx] = *updated
			break
		}
	}
	for idx, issue := range i.filtered {
		if issue.Key == updated.Key {
			i.filtered[idx] = *updated
			break
		}
	}
}

func (i *Issues) handleJQLSearched(msg messages.JQLSearchedMsg) (tea.Model, tea.Cmd) {
	i.jqlLoading = false
	if msg.Err != nil {
		// Show error but keep modal open so user can fix the query
		// Don't clear currentJQL in case of error - user might want to edit
		return i, i.notification.Show("JQL Error: "+msg.Err.Error(), widgets.NotificationError)
	}
	// Success - close modal and update issues list
	i.showJQLModal = false
	// Note: currentJQL should have been set in handleJQLModalInput before search executed
	// Clear the input buffer but keep currentJQL for 'e' key editing
	i.jqlInputValue = ""
	i.issues = msg.Issues
	i.applyFilters()

	return i, i.notification.Show(fmt.Sprintf("Found %d issues", len(msg.Issues)), widgets.NotificationSuccess)
}

// Widget Command Handlers

func (i *Issues) widgetEnv() screens.IssueWidgetEnv {
	return screens.IssueWidgetEnv{
		Client:             i.apiClient,
		SubtasksModal:      i.subtasksModal,
		TransitionModal:    i.transitionModal,
		ResolveDefectModal: i.resolveDefectModal,
		Notification:       i.notification,
		Width:              i.width,
		SelectedIssue:      i.issueTable.GetSelectedIssue,
	}
}

func (i *Issues) handleLoadSubtasksCmd(msg widgets.LoadSubtasksCmd) (tea.Model, tea.Cmd) {
	return i, screens.CmdLoadSubtasks(i.apiClient, msg.ParentKey)
}

func (i *Issues) handleCreateSubtaskCmd(msg widgets.CreateSubtaskCmd) (tea.Model, tea.Cmd) {
	return i, screens.CmdCreateSubtask(i.apiClient, i.subtasksModal, msg.ParentKey, msg.Summary)
}

func (i *Issues) handleAssignSubtaskCmd(msg widgets.AssignSubtaskCmd) (tea.Model, tea.Cmd) {
	return i, screens.CmdAssignSubtask(i.apiClient, i.subtasksModal, msg.IssueKey, msg.Assignee)
}

func (i *Issues) handleDeleteSubtaskCmd(msg widgets.DeleteSubtaskCmd) (tea.Model, tea.Cmd) {
	return i, screens.CmdDeleteSubtask(i.apiClient, i.subtasksModal, msg.IssueKey)
}

func (i *Issues) handleRenameSubtaskCmd(msg widgets.RenameSubtaskCmd) (tea.Model, tea.Cmd) {
	return i, screens.CmdRenameSubtask(i.apiClient, i.subtasksModal, msg.IssueKey, msg.NewSummary)
}

func (i *Issues) handleLoadTransitionsCmd(msg widgets.LoadTransitionsCmd) (tea.Model, tea.Cmd) {
	return i, screens.CmdLoadTransitions(i.apiClient, msg.IssueKey)
}

func (i *Issues) handleTransitionIssueCmd(msg widgets.TransitionIssueCmd) (tea.Model, tea.Cmd) {
	return i, screens.CmdTransitionIssue(i.apiClient, i.subtasksModal, msg.IssueKey, msg.TransitionID)
}

func (i *Issues) handleLoadTransitionsForModalCmd(msg widgets.LoadTransitionsForModalCmd) (tea.Model, tea.Cmd) {
	return i, screens.CmdLoadTransitions(i.apiClient, msg.IssueKey)
}

func (i *Issues) handleTransitionIssueFromModalCmd(msg widgets.TransitionIssueFromModalCmd) (tea.Model, tea.Cmd) {
	return i, screens.CmdTransitionIssueFromModal(i.widgetEnv(), msg)
}

// Keyboard Handler

func (i *Issues) handleKeyboard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if i.historyDropdown.IsOpen() {
		query, selected, cmd := i.historyDropdown.Update(msg)
		if selected {
			mode := i.historyDropdownMode
			i.historyDropdownMode = ""
			if mode == "jql" {
				i.jqlInputValue = query
				i.jqlInput.SetValue(query)
				i.jqlInput.SetCursor(len([]rune(query)))
				i.syncJQLInputState()
				i.updateJQLSuggestions()
			} else if mode == "filter" {
				i.filterInputValue = query
			}
		} else if !i.historyDropdown.IsOpen() {
			i.historyDropdownMode = ""
			if i.showJQLModal {
				i.updateJQLSuggestions()
			}
		}
		return i, cmd
	}

	// Handle issue detail view input
	if i.showIssueDetail && i.issueDetail != nil {
		// Always delegate to issue detail first
		_, cmd := i.issueDetail.Update(msg)
		// Check if issue detail wants to be closed
		if i.issueDetail.WantsClose() {
			i.showIssueDetail = false
		}
		return i, cmd
	}

	// Handle filter modal input
	if i.showFilterModal {
		return i.handleFilterModalInput(msg)
	}

	// Handle transition modal input
	if i.transitionModal.IsVisible() {
		cmd := i.transitionModal.Update(msg)
		return i, cmd
	}

	// Handle resolve defect modal input
	if i.resolveDefectModal.IsVisible() {
		cmd := i.resolveDefectModal.Update(msg)
		return i, cmd
	}

	// Handle subtasks modal input
	if i.subtasksModal.IsVisible() {
		cmd := i.subtasksModal.Update(msg)
		return i, cmd
	}

	// Handle search modal input
	if i.searchModal.IsVisible() {
		cmd := i.searchModal.Update(msg)
		return i, cmd
	}

	// Handle assign autocomplete input
	if i.assignAutocomplete.IsVisible() {
		cmd := i.assignAutocomplete.Update(msg)
		return i, cmd
	}

	// Handle JQL modal input
	if i.showJQLModal {
		return i.handleJQLModalInput(msg)
	}

	if i.sprintScopeModal.IsVisible() {
		return i, i.sprintScopeModal.Update(msg)
	}

	// Normal keybindings
	return i.handleNormalKeys(msg)
}

func (i *Issues) handleNormalKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	bindings := keybindings.Current()
	if issue := i.issueTable.GetSelectedIssue(); issue != nil {
		switch {
		case keybindings.Is(msg.String(), bindings.CopyKey):
			return i, screens.CopyToClipboard(issue.Key)
		case keybindings.Is(msg.String(), bindings.CopyLink):
			return i, screens.CopyToClipboard(i.apiClient.IssueURL(issue.Key))
		case keybindings.Is(msg.String(), bindings.CopyTitle) && msg.String() != "T":
			return i, screens.CopyToClipboard(issue.Summary)
		case keybindings.Is(msg.String(), bindings.CopyDesc):
			return i, screens.CopyToClipboard(issue.Description)
		}
	}
	switch {
	case msg.String() == "up" || msg.String() == "k" || msg.String() == "down" || msg.String() == "j" || msg.String() == "g" || msg.String() == "pgup" || msg.String() == "pgdown":
		// Forward standard navigation keys to bubble-table
		i.issueTable.Update(msg)
		return i, nil

	case msg.String() == "d" || msg.String() == "ctrl+d":
		// Jump down 10 rows
		i.issueTable.JumpRows(10)
		return i, nil

	case msg.String() == "u" || msg.String() == "ctrl+u":
		// Jump up 10 rows
		i.issueTable.JumpRows(-10)
		return i, nil

	case msg.String() == "G":
		// Go to last row in entire dataset
		total := i.issueTable.GetTotalRows()
		if total > 0 {
			i.issueTable.SetCurrentRow(total - 1)
		}
		return i, nil

	case msg.String() == "h":
		// Scroll columns left (show earlier columns)
		i.issueTable.ScrollLeft()
		return i, nil
	case msg.String() == "l":
		// Scroll columns right (show later columns)
		i.issueTable.ScrollRight()
		return i, nil

	case keybindings.Is(msg.String(), bindings.SprintScope):
		if i.currentJQL != "" {
			return i, i.notification.Show("Sprint scope does not apply to JQL results", widgets.NotificationError)
		}
		i.sprintScopeModal.ShowLoading("")
		return i, i.loadSprintScopeOptions(false)

	case keybindings.Is(msg.String(), bindings.SprintFilter):
		if i.currentJQL != "" {
			return i, i.notification.Show("Current sprint mode does not apply to JQL results", widgets.NotificationError)
		}
		return i.toggleOpenSprintFilter()

	case keybindings.Is(msg.String(), bindings.Refresh) || msg.String() == "ctrl+r":
		// Explicit reload — keep dataLoaded=true so existing data stays
		// visible while the refresh spinner runs in the background
		i.loading = true
		i.currentPage = 1
		i.currentJQL = ""
		i.cachedStartupIssues = nil // Clear cache to force refresh
		i.isLoadingMore = false     // Reset cursor on reload
		return i, tea.Batch(i.spinner.Tick, i.loadIssues())

	case keybindings.Is(msg.String(), bindings.Sort):
		// Cycle through sort columns
		sortColumns := []widgets.ColumnType{
			widgets.ColUpdated, // Default
			widgets.ColKey,
			widgets.ColSummary,
			widgets.ColStatus,
			widgets.ColAssignee,
			widgets.ColReporter,
			widgets.ColPoints,
		}
		// Find current column in list
		currentIdx := 0
		for idx, col := range sortColumns {
			if i.sortColumn == col {
				currentIdx = idx
				break
			}
		}
		// Move to next column (wrap around)
		nextIdx := (currentIdx + 1) % len(sortColumns)
		nextCol := sortColumns[nextIdx]

		// Toggle sort on the new column
		i.issueTable.ToggleSort(nextCol)
		i.sortColumn = nextCol
		return i, nil

	case keybindings.Is(msg.String(), bindings.ReverseSort):
		// Reverse/toggle sort direction on current column
		i.issueTable.ToggleSort(i.sortColumn)
		return i, nil

	case keybindings.Is(msg.String(), bindings.Subtasks):
		// Open subtasks modal
		issue := i.issueTable.GetSelectedIssue()
		if issue != nil {
			// Always create a fresh instance to avoid stale data
			i.subtasksModal = widgets.NewSubtasksModalWithClient(i.apiClient)
			i.subtasksModal.SetWidth(i.width)
			return i, i.subtasksModal.Show(issue.Key, issue.Summary)
		}
		return i, nil

	case keybindings.Is(msg.String(), bindings.Transition):
		// Open status modal for current issue
		issue := i.issueTable.GetSelectedIssue()
		if issue != nil {
			i.transitionModal.SetWidth(i.width)
			return i, i.transitionModal.Show(issue.Key)
		}
		return i, nil

	case keybindings.Is(msg.String(), bindings.ViewDetail):
		// View issue details
		issue := i.issueTable.GetSelectedIssue()
		if issue != nil {
			// Always create a fresh instance to avoid stale data
			i.issueDetail = issue_detail.NewIssueDetailWithClient(i.apiClient)
			i.showIssueDetail = true
			// Set size before loading so spinner renders properly
			i.issueDetail.Update(tea.WindowSizeMsg{Width: i.width, Height: i.height})
			return i, i.issueDetail.LoadIssue(issue.Key)
		}
		return i, nil

	case keybindings.Is(msg.String(), bindings.Assign):
		// Assign issue - show autocomplete
		issue := i.issueTable.GetSelectedIssue()
		if issue != nil {
			i.assignIssueKey = issue.Key
			return i, i.assignAutocomplete.Show()
		}
		return i, nil

	case keybindings.Is(msg.String(), bindings.Clone):
		// Clone issue (Shift+K)
		issue := i.issueTable.GetSelectedIssue()
		if issue != nil {
			return i, func() tea.Msg {
				clonedIssue, err := i.apiClient.CloneIssue(issue.Key, nil)
				return messages.IssueClonedMsg{
					Issue: clonedIssue,
					Err:   err,
				}
			}
		}
		return i, nil

	case keybindings.Is(msg.String(), bindings.OpenIssue):
		// Open issue in browser
		issue := i.issueTable.GetSelectedIssue()
		if issue != nil {
			return i, screens.OpenInBrowser(i.apiClient.IssueURL(issue.Key))
		}
		return i, nil

	case keybindings.Is(msg.String(), bindings.CopyIssueKey):
		// Copy issue key to clipboard
		issue := i.issueTable.GetSelectedIssue()
		if issue != nil {
			return i, screens.CopyToClipboard(issue.Key)
		}
		return i, nil

	case keybindings.Is(msg.String(), bindings.CopyLink):
		// Copy issue link to clipboard (Shift+C)
		issue := i.issueTable.GetSelectedIssue()
		if issue != nil {
			return i, screens.CopyToClipboard(i.apiClient.IssueURL(issue.Key))
		}
		return i, nil

	case keybindings.Is(msg.String(), bindings.Filter):
		// Open filter modal
		i.showFilterModal = true
		i.filterMode = "summary"
		return i, nil

	case keybindings.Is(msg.String(), bindings.Flag):
		issue := i.issueTable.GetSelectedIssue()
		if issue != nil {
			nextFlagged := !issue.Flagged
			return i, func() tea.Msg {
				updated, err := i.apiClient.UpdateIssueFlagged(issue.Key, nextFlagged)
				return messages.IssueFlaggedMsg{
					Issue: updated,
					Err:   err,
				}
			}
		}
		return i, nil

	case keybindings.Is(msg.String(), bindings.ClearFilters):
		return i.handleClearFilters()

	case keybindings.Is(msg.String(), bindings.SearchIssue) || msg.String() == "i":
		// Open search by issue ID modal
		i.searchModal.Show("")
		return i, nil

	case keybindings.Is(msg.String(), bindings.JQL):
		// Open JQL query modal (Shift+J)
		i.showJQLModal = true
		i.jqlInput.SetValue("")
		i.jqlInput.SetCursor(0)
		i.jqlInput.Focus()
		i.jqlInputValue = ""
		i.jqlCursorPos = 0
		i.jqlSuggestions = nil
		i.showJQLSuggestions = false
		i.jqlHistory.Reset()
		return i, nil

	case keybindings.Is(msg.String(), bindings.EditJQL):
		// Edit current JQL query (if exists)
		if i.currentJQL != "" {
			// Open JQL modal with current query
			i.showJQLModal = true
			i.jqlInput.SetValue(i.currentJQL)
			i.jqlInput.SetCursor(len([]rune(i.currentJQL)))
			i.jqlInput.Focus()
			i.jqlInputValue = i.currentJQL
			i.jqlCursorPos = len([]rune(i.currentJQL)) // Position cursor at end
			i.jqlSuggestions = nil
			i.showJQLSuggestions = false
			i.jqlHistory.Reset()
			return i, nil
		}
		// No JQL query to edit - show notification
		return i, i.notification.Show("No JQL query to edit. Press 'J' to create a new query.", widgets.NotificationError)

	case keybindings.Is(msg.String(), bindings.LoadMore):
		// Load more issues (next page)
		i.currentPage++
		i.loading = true
		i.isLoadingMore = true // Preserve cursor position when loading more
		return i, tea.Batch(i.spinner.Tick, i.loadIssues())
	}

	return i, nil
}

func (i *Issues) handleClearFilters() (tea.Model, tea.Cmd) {
	// Clear all filters and JQL query locally.
	// If we have a cached startup dataset from the default issues view,
	// restore it when clearing a JQL search. Otherwise, do not trigger a
	// reload here; keep the current in-memory dataset and simply remove the
	// active filters so this action stays deterministic regardless of how
	// the TUI was launched.
	i.showJQLModal = false
	i.showFilterModal = false
	i.filterValue = ""
	i.statusFilter = ""
	i.issueTypeFilter = ""
	i.assigneeFilter = ""
	i.reporterFilter = ""
	i.labelsFilter = ""
	wasSprintFilter := i.openSprintsOnly
	i.openSprintsOnly = false
	i.sprintScopeIDs = nil
	wasJQL := i.currentJQL != ""
	i.currentJQL = ""

	if wasJQL && len(i.cachedStartupIssues) > 0 {
		i.issues = make([]api.Issue, len(i.cachedStartupIssues))
		copy(i.issues, i.cachedStartupIssues)
	} else if wasSprintFilter {
		if len(i.preSprintFilterIssues) > 0 || len(i.cachedStartupIssues) > 0 {
			i.restorePreSprintIssues()
		} else {
			i.loading = true
			i.preSprintFilterIssues = nil
			return i, tea.Batch(i.spinner.Tick, i.loadIssues())
		}
	}
	i.preSprintFilterIssues = nil

	i.applyFilters()

	if wasJQL {
		if len(i.cachedStartupIssues) > 0 {
			return i, i.notification.Show("Cleared JQL query and restored default view", widgets.NotificationSuccess)
		}
		return i, i.notification.Show("Cleared JQL query", widgets.NotificationSuccess)
	}
	if wasSprintFilter {
		return i, i.notification.Show("Cleared sprint filter", widgets.NotificationSuccess)
	}

	return i, nil
}

// Mouse Handler

func (i *Issues) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	// Don't handle mouse if modal is open
	if i.showFilterModal || i.transitionModal.IsVisible() || i.resolveDefectModal.IsVisible() || i.subtasksModal.IsVisible() || i.showIssueDetail {
		return i, nil
	}

	// Handle mouse events in main issue list
	if msg.Type == tea.MouseLeft {
		// Forward mouse clicks to bubble-table
		i.issueTable.Update(msg)
	} else if msg.Type == tea.MouseWheelUp || msg.Type == tea.MouseWheelDown {
		// Forward mouse wheel events to bubble-table
		i.issueTable.Update(msg)
	}

	return i, nil
}

// Default Handler

func (i *Issues) handleDefault(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Forward all other messages to issue detail view if active
	if i.showIssueDetail && i.issueDetail != nil {
		_, cmd := i.issueDetail.Update(msg)
		return i, cmd
	}

	// Forward all messages to subtasks modal when visible (for autocomplete, etc.)
	if i.subtasksModal.IsVisible() {
		cmd := i.subtasksModal.UpdateWithMsg(msg)
		if cmd != nil {
			return i, cmd
		}
	}

	if i.resolveDefectModal.IsVisible() {
		cmd := i.resolveDefectModal.Update(msg)
		if cmd != nil {
			return i, cmd
		}
	}

	// Forward all messages to assign autocomplete when visible (for team members loading)
	if i.assignAutocomplete.IsVisible() {
		cmd := i.assignAutocomplete.Update(msg)
		if cmd != nil {
			return i, cmd
		}
	}

	// Update spinners
	var cmd tea.Cmd
	i.spinner, cmd = i.spinner.Update(msg)

	// Also update assignment spinner if assignment is in progress
	if i.assignmentInProgress {
		var assignCmd tea.Cmd
		i.assignmentSpinner, assignCmd = i.assignmentSpinner.Update(msg)
		return i, tea.Batch(cmd, assignCmd)
	}

	return i, cmd
}

func (i *Issues) handleScheduledRefresh() (tea.Model, tea.Cmd) {
	// Scheduled refresh at the configured weekday refresh time - reload all data
	i.loading = true
	return i, tea.Batch(
		i.spinner.Tick,
		i.loadIssues(),
	)
}

func (i *Issues) handleIssueResolved(msg messages.IssueResolvedMsg) (tea.Model, tea.Cmd) {
	cmd := screens.HandleIssueResolved(i.resolveDefectModal, i.notification, msg, "Resolve defect failed")
	_, updateCmd := i.handleIssueUpdated(messages.IssueUpdatedMsg{Issue: msg.Issue})
	return i, tea.Batch(cmd, updateCmd)
}

func (i *Issues) handleLoadResolveDefectMetadataCmd(msg widgets.LoadResolveDefectMetadataCmd) (tea.Model, tea.Cmd) {
	return i, screens.CmdLoadResolveDefectMetadata(i.apiClient, msg.IssueKey)
}

func (i *Issues) handleResolveDefectFromModalCmd(msg widgets.ResolveDefectFromModalCmd) (tea.Model, tea.Cmd) {
	return i, screens.CmdResolveDefectFromModal(i.apiClient, i.resolveDefectModal, msg)
}
