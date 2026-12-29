package issue_detail

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/logging"
	"github.com/vimcity/jira-dash/internal/ui/helpkeys"
	"github.com/vimcity/jira-dash/internal/ui/keybindings"
	"github.com/vimcity/jira-dash/internal/ui/messages"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

// halfPageScrollStep returns roughly half the visible body height, used by
// ctrl+d / ctrl+u. Mirrors the layout math in View (3 header + 2 footer lines).
func (d *IssueDetail) halfPageScrollStep() int {
	available := d.height - 5
	if available < 5 {
		available = 5
	}
	step := available / 2
	if step < 1 {
		step = 1
	}
	return step
}

func (d *IssueDetail) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case widgets.SelectItemCmd:
		// SelectorModal hides before this message is delivered; epic picker is the only user.
		if d.issue != nil && msg.Context == d.issue.Key {
			return d, func() tea.Msg {
				issue, err := d.apiClient.UpdateEpicLink(msg.Context, msg.ItemID)
				return issueUpdatedMsg{issue: issue, err: err}
			}
		}

	case tea.WindowSizeMsg:
		d.width = msg.Width
		d.height = msg.Height

		// Update textarea dimensions if in description edit mode
		if d.editMode == "description" {
			modalWidth := d.width - 10
			if modalWidth < 60 {
				modalWidth = 60
			}
			textareaWidth := modalWidth - 8

			textareaHeight := d.height - 15
			if textareaHeight < 10 {
				textareaHeight = 10
			}
			if textareaHeight > 30 {
				textareaHeight = 30
			}

			d.descriptionEditor.SetWidth(textareaWidth)
			d.descriptionEditor.SetHeight(textareaHeight)
		}

	case attachmentPreviewLoadedMsg:
		d.attachmentPreviewLoading = false
		if msg.err != nil {
			return d, d.notification.Show("Attachment preview failed: "+msg.err.Error(), widgets.NotificationError)
		}
		d.attachmentPreview = msg.data
		d.attachmentPreviewName = msg.name
		return d, nil

	case issueDetailLoadedMsg:
		d.loading = false
		d.scrollOffset = 0 // Reset scroll position for new issue
		if msg.err != nil {
			d.err = msg.err
		} else {
			d.issue = msg.issue
			// Comments are already loading in parallel (launched in LoadIssue)
		}

	case commentsLoadedMsg:
		d.loadingComments = false
		if msg.err == nil {
			d.comments = msg.comments
		}

	case commentAddedMsg:
		if msg.err == nil && msg.comment != nil {
			d.comments = append(d.comments, *msg.comment)
			// Comment input already reset in handleCommentInput
		}

	case issueUpdatedMsg:
		d.fieldSaving = false
		assignmentUpdate := d.pendingAssigneeUpdate
		d.pendingAssigneeUpdate = false
		if msg.err != nil {
			fieldName := d.pendingFieldName
			d.pendingFieldName = ""
			label := "Update failed: "
			if assignmentUpdate {
				label = "Assign failed: "
			}
			if fieldName != "" {
				label = fieldName + " update failed: "
			}
			return d, d.notification.Show(label+msg.err.Error(), widgets.NotificationError)
		}
		if msg.issue == nil {
			return d, d.notification.Show("Update failed: no issue returned", widgets.NotificationError)
		}
		if msg.err == nil && msg.issue != nil {
			d.issue = msg.issue
			d.editMode = ""
			d.editInputValue = ""
			// Broadcast to parent screens (dashboard, issues) so their tables
			// update immediately without requiring a manual reload.
			updatedIssue := msg.issue
			cmds := []tea.Cmd{func() tea.Msg {
				return messages.IssueUpdatedMsg{Issue: updatedIssue}
			}}
			if assignmentUpdate {
				cmds = append(cmds, d.notification.Show("Issue assigned successfully", widgets.NotificationSuccess))
			} else if d.pendingFieldName != "" {
				cmds = append(cmds, d.notification.Show(d.pendingFieldName+" updated", widgets.NotificationSuccess))
				d.pendingFieldName = ""
			}
			return d, tea.Batch(cmds...)
		}

	case messages.SubtasksLoadedMsg:
		d.subtasksLoading = false
		if msg.Err != nil {
			d.subtasksErr = msg.Err
		} else {
			d.subtasksData = msg.Subtasks
			d.subtasksErr = nil
		}

	case messages.SubtaskCreatedMsg:
		if msg.Err == nil && msg.Subtask != nil {
			d.subtasksData = append(d.subtasksData, *msg.Subtask)
		}

	case messages.SubtaskDeletedMsg:
		if msg.Err == nil {
			// Remove from list using safe pattern
			newSubtasks := make([]api.Issue, 0, len(d.subtasksData)-1)
			for _, subtask := range d.subtasksData {
				if subtask.Key != msg.IssueKey {
					newSubtasks = append(newSubtasks, subtask)
				}
			}
			d.subtasksData = newSubtasks

			// Adjust cursor if needed
			if d.subtasksCursor >= len(d.subtasksData) && d.subtasksCursor > 0 {
				d.subtasksCursor = len(d.subtasksData) - 1
			}
		}

	case messages.SubtaskAssignedMsg:
		if msg.Err == nil && msg.Subtask != nil {
			// Update in list
			for idx, subtask := range d.subtasksData {
				if subtask.Key == msg.Subtask.Key {
					d.subtasksData[idx] = *msg.Subtask
					break
				}
			}
		}

	case widgets.LoadTransitionsForModalCmd:
		return d, func() tea.Msg {
			transitions, err := d.apiClient.GetTransitions(msg.IssueKey)
			return messages.TransitionsLoadedMsg{IssueKey: msg.IssueKey, Transitions: transitions, Err: err}
		}

	case messages.TransitionsLoadedMsg:
		if msg.Err == nil {
			d.transitionModal.SetTransitions(msg.Transitions)
		} else {
			// Show error and hide modal
			d.transitionModal.Hide()
			d.err = msg.Err
		}
		return d, nil

	case widgets.TransitionIssueFromModalCmd:
		return d, func() tea.Msg {
			issue, err := d.apiClient.TransitionIssue(msg.IssueKey, msg.TransitionID)
			return messages.IssueTransitionedMsg{Issue: issue, Err: err}
		}

	case messages.IssueTransitionedMsg:
		if msg.Err == nil && msg.Issue != nil {
			d.issue = msg.Issue
			d.transitionModal.Hide()
		}
		return d, nil

	case widgets.LoadFixVersionsForModalCmd:
		return d, func() tea.Msg {
			versions, err := d.apiClient.GetAvailableFixVersions(msg.IssueKey)
			return fixVersionsLoadedMsg{issueKey: msg.IssueKey, versions: versions, err: err}
		}

	case fixVersionsLoadedMsg:
		if msg.err == nil {
			d.fixVersionsModal.SetVersions(msg.versions)
		} else {
			// Show error and hide modal
			d.fixVersionsModal.Hide()
			d.err = msg.err
		}
		return d, nil

	case widgets.UpdateFixVersionsFromModalCmd:
		return d, func() tea.Msg {
			// Convert single version ID to slice for API
			versionIDs := []string{}
			if msg.VersionID != "" {
				versionIDs = append(versionIDs, msg.VersionID)
			}
			issue, err := d.apiClient.UpdateFixVersions(msg.IssueKey, versionIDs)
			return issueUpdatedMsg{issue: issue, err: err}
		}

	case widgets.CreateFixVersionFromModalCmd:
		return d, func() tea.Msg {
			version, err := d.apiClient.CreateFixVersion(msg.IssueKey, msg.VersionName)
			if err != nil {
				return issueUpdatedMsg{err: fmt.Errorf("failed to create fix version: %w", err)}
			}
			issue, err := d.apiClient.UpdateFixVersions(msg.IssueKey, []string{version.ID})
			return issueUpdatedMsg{issue: issue, err: err}
		}

	case widgets.LoadLabelsForModalCmd:
		return d, func() tea.Msg {
			labels, err := d.apiClient.GetLabelSuggestions()
			return labelsLoadedMsg{labels: labels, err: err}
		}

	case labelsLoadedMsg:
		if msg.err == nil {
			d.labelsModal.SetSuggestions(msg.labels)
		} else {
			// Show error and hide modal
			d.labelsModal.Hide()
			d.err = msg.err
		}
		return d, nil

	case widgets.UpdateLabelsFromModalCmd:
		return d, func() tea.Msg {
			issue, err := d.apiClient.UpdateIssueLabels(msg.IssueKey, msg.Labels)
			return issueUpdatedMsg{issue: issue, err: err}
		}

	case widgets.LoadComponentsForModalCmd:
		return d, func() tea.Msg {
			components, err := d.apiClient.GetAvailableComponents(msg.IssueKey)
			return componentsLoadedMsg{issueKey: msg.IssueKey, components: components, err: err}
		}

	case componentsLoadedMsg:
		if msg.err == nil {
			// Convert api.Component to widgets.Component
			widgetComponents := make([]widgets.Component, len(msg.components))
			for i, comp := range msg.components {
				widgetComponents[i] = widgets.Component{
					ID:          comp.ID,
					Name:        comp.Name,
					Description: comp.Description,
				}
			}
			d.componentsModal.SetComponents(widgetComponents)
		} else {
			// Show error and hide modal
			d.componentsModal.Hide()
			d.err = msg.err
		}
		return d, nil

	case widgets.UpdateComponentsFromModalCmd:
		return d, func() tea.Msg {
			issue, err := d.apiClient.UpdateComponents(msg.IssueKey, msg.ComponentIDs)
			return issueUpdatedMsg{issue: issue, err: err}
		}

	case widgets.LoadEpicsForModalCmd:
		return d, func() tea.Msg {
			apiEpics, err := d.apiClient.GetAvailableEpics(msg.IssueKey)
			rows := make([]epicListRow, 0, len(apiEpics))
			for _, e := range apiEpics {
				rows = append(rows, epicListRow{Key: e.Key, Name: e.Name, Status: e.Status})
			}
			return epicsLoadedMsg{issueKey: msg.IssueKey, epics: rows, err: err}
		}

	case epicsLoadedMsg:
		if msg.err == nil {
			widgetEpics := make([]widgets.Epic, len(msg.epics))
			for i, e := range msg.epics {
				widgetEpics[i] = widgets.Epic{Key: e.Key, Name: e.Name, Status: e.Status}
			}
			currentKey := ""
			if d.issue != nil {
				currentKey = d.issue.EpicKey
			}
			d.epicModal.SetEpics(widgetEpics, currentKey)
		} else {
			d.epicModal.Hide()
			d.err = msg.err
		}
		return d, nil

	case sprintsLoadedMsg:
		if msg.err != nil {
			d.sprintModal.ShowError(msg.err.Error())
		} else {
			currentSprintID := ""
			if d.issue != nil {
				currentSprintID = d.issue.SprintID
			}
			d.sprintModal.Show(msg.sprints, currentSprintID)
		}
		return d, nil

	case widgets.SelectSprintCmd:
		// User selected a sprint from the modal — move the issue into it
		if d.issue != nil {
			issueKey := d.issue.Key
			sprintID := msg.Sprint.ID
			sprintName := msg.Sprint.Name
			logging.DebugLog("sprint assignment started key=%s sprint_id=%s", issueKey, sprintID)
			return d, func() tea.Msg {
				err := d.apiClient.AddIssuesToSprint(sprintID, []string{issueKey})
				if err != nil {
					logging.DebugLog("sprint assignment failed key=%s sprint_id=%s error=%q", issueKey, sprintID, err.Error())
				} else {
					logging.DebugLog("sprint assignment API succeeded key=%s sprint_id=%s", issueKey, sprintID)
				}
				if err != nil {
					return sprintUpdatedMsg{err: err}
				}
				// Reload the issue to get fresh sprint fields
				issue, err := d.apiClient.GetIssue(issueKey)
				if err != nil {
					// API succeeded but reload failed — patch locally
					updatedIssue := *d.issue
					updatedIssue.SprintID = sprintID
					updatedIssue.SprintName = sprintName
					return sprintUpdatedMsg{issue: &updatedIssue, err: nil}
				}
				return sprintUpdatedMsg{issue: issue, err: nil}
			}
		}
		return d, nil

	case editableFieldsLoadedMsg:
		d.fieldsLoading = false
		if msg.err != nil {
			d.fieldsVisible = false
			return d, d.notification.Show("Could not load editable Jira fields: "+msg.err.Error(), widgets.NotificationError)
		}
		d.editableFields = msg.fields[:0]
		for _, field := range msg.fields {
			if strings.EqualFold(field.Name, "Sprint") || strings.EqualFold(field.ID, "sprint") {
				continue
			}
			d.editableFields = append(d.editableFields, field)
		}
		sort.Slice(d.editableFields, func(i, j int) bool { return d.editableFields[i].Name < d.editableFields[j].Name })
		d.fieldsVisible = true
		d.fieldsCursor = 0
		if d.requestedField != "" {
			requested := d.requestedField
			d.requestedField = ""
			for index := range d.editableFields {
				field := d.editableFields[index]
				if strings.EqualFold(field.ID, requested) || strings.EqualFold(field.Name, requested) {
					d.fieldsCursor = index
					d.selectedField = &d.editableFields[index]
					d.fieldEditing = true
					if len(field.AllowedValues) == 0 {
						value := strings.Trim(string(field.Value), `\"`)
						d.fieldInput.SetValue(value)
						return d, d.fieldInput.Focus()
					}
					break
				}
			}
		}
		return d, nil

	case sprintUpdatedMsg:
		if msg.err != nil {
			return d, d.notification.Show("Sprint update failed: "+msg.err.Error(), widgets.NotificationError)
		}
		if msg.issue == nil {
			return d, d.notification.Show("Sprint update failed: no issue returned", widgets.NotificationError)
		}
		d.issue = msg.issue
		updatedIssue := msg.issue
		return d, tea.Batch(
			func() tea.Msg { return messages.IssueUpdatedMsg{Issue: updatedIssue} },
			d.notification.Show("Sprint updated successfully", widgets.NotificationSuccess),
		)

	case widgets.AutocompleteSelectedMsg:
		if d.fieldEditing && d.selectedField != nil && (d.selectedField.Type == "user" || d.selectedField.Items == "user") {
			value := interface{}(map[string]string{"name": msg.Username})
			if d.selectedField.Items == "user" {
				value = []interface{}{map[string]string{"name": msg.Username}}
			}
			return d.saveGenericField(d.selectedField, value)
		}
		// User selected an assignee from autocomplete
		if d.issue != nil && msg.Username != "" {
			// Update the assignee via API
			d.pendingAssigneeUpdate = true
			cmd := d.updateIssueField(d.issue.Key, "assignee", msg.Username)
			return d, cmd
		}
		return d, nil

	case widgets.AutocompleteCancelledMsg:
		if d.fieldEditing && d.selectedField != nil && (d.selectedField.Type == "user" || d.selectedField.Items == "user") {
			d.fieldEditing = false
			d.selectedField = nil
			d.fieldsVisible = true
			return d, nil
		}
		return d, nil

	case linkTypesLoadedMsg:
		if msg.err != nil {
			d.linkTypePicker.SetError(msg.err)
		} else {
			d.linkTypePicker.SetChoices(msg.choices)
		}
		return d, nil

	case messages.LinkedIssuesLoadedMsg:
		if msg.Err != nil {
			d.linkedIssuesErr = msg.Err
		} else {
			d.linkedIssuesData = msg.LinkedIssues
			d.linkedIssuesErr = nil
			if len(d.linkedIssuesData) == 0 {
				d.linkedIssuesCursor = 0
			} else if d.linkedIssuesCursor >= len(d.linkedIssuesData) {
				d.linkedIssuesCursor = len(d.linkedIssuesData) - 1
			}
		}

	case messages.IssueLinkedMsg:
		if msg.Err != nil {
			// Show error to user
			d.err = msg.Err
			d.resetLinkModal()
			return d, nil
		}
		if msg.Issue != nil {
			d.issue = msg.Issue
			d.linkedIssuesData = msg.Issue.LinkedIssues
			d.resetLinkModal()
			// Broadcast update to other screens
			return d, func() tea.Msg {
				return messages.IssueUpdatedMsg{Issue: msg.Issue}
			}
		}

	case messages.IssueUnlinkedMsg:
		if msg.Err == nil {
			// Remove from list using safe pattern
			newLinked := make([]api.IssueLink, 0, len(d.linkedIssuesData)-1)
			for _, link := range d.linkedIssuesData {
				if link.LinkedIssueKey != msg.LinkedIssueKey {
					newLinked = append(newLinked, link)
				}
			}
			d.linkedIssuesData = newLinked
			// Adjust cursor if needed
			if d.linkedIssuesCursor >= len(d.linkedIssuesData) && d.linkedIssuesCursor > 0 {
				d.linkedIssuesCursor = len(d.linkedIssuesData) - 1
			}
		}

	case tea.KeyMsg:
		if d.showShortcutsOverlay {
			return d.handleShortcutsOverlayKeys(msg)
		}

		if d.fieldsVisible {
			return d.handleEditableFieldsKey(msg)
		}

		// Handle autocomplete widget
		if d.autocomplete.IsVisible() {
			cmd := d.autocomplete.Update(msg)
			return d, cmd
		}

		// Handle transition modal
		if d.transitionModal.IsVisible() {
			cmd := d.transitionModal.Update(msg)
			return d, cmd
		}

		// Handle sprint modal
		if d.sprintModal.IsVisible() {
			cmd := d.sprintModal.Update(msg)
			return d, cmd
		}

		// Handle fix versions modal
		if d.fixVersionsModal.IsVisible() {
			cmd := d.fixVersionsModal.Update(msg)
			return d, cmd
		}

		// Handle labels modal
		if d.labelsModal.IsVisible() {
			cmd := d.labelsModal.Update(msg)
			return d, cmd
		}

		// Handle components modal
		if d.componentsModal.IsVisible() {
			cmd := d.componentsModal.Update(msg)
			return d, cmd
		}

		// Handle epic link modal
		if d.epicModal.IsVisible() {
			cmd := d.epicModal.Update(msg)
			return d, cmd
		}

		// Handle subtasks modal
		if d.subtasksModal.IsVisible() {
			return d, d.subtasksModal.Update(msg)
		}

		// Handle subtask input mode
		if d.subtaskInputMode != "" {
			return d.handleSubtaskInput(msg)
		}

		// Handle discard-edit confirmation dialog (shown on Esc while editing)
		if d.confirmDiscardEdit {
			return d.handleDiscardConfirm(msg)
		}

		// Handle edit mode input
		if d.editMode != "" {
			return d.handleEditInput(msg)
		}

		// Handle comment input
		if d.showCommentInput {
			return d.handleCommentInput(msg)
		}

		// Handle link modal input
		if d.showLinkModal {
			return d.handleLinkModalInput(msg)
		}

		if helpkeys.IsContextHelpKey(msg) {
			d.showShortcutsOverlay = true
			d.shortcutsScroll = 0
			return d, nil
		}

		// Configured field actions open the generic metadata-driven editor.
		for field, binding := range keybindings.Current().FieldActions {
			if msg.String() == binding && d.issue != nil {
				d.requestedField = field
				d.fieldsLoading = true
				return d, func() tea.Msg {
					fields, err := d.apiClient.GetEditableFields(d.issue.Key)
					return editableFieldsLoadedMsg{fields: fields, err: err}
				}
			}
		}

		// Normal keybindings
		switch msg.String() {
		case "esc":
			if len(d.issueHistory) > 0 {
				last := len(d.issueHistory) - 1
				previousKey := d.issueHistory[last]
				d.issueHistory = d.issueHistory[:last]
				return d, d.prepareIssueLoad(previousKey)
			}
			d.wantsClose = true
			return d, nil
		case "y":
			if d.issue != nil {
				return d, copyToClipboard(d.apiClient.IssueURL(d.issue.Key))
			}
		case "c":
			if d.activeTab == "linked" && d.issue != nil {
				return d, copyToClipboard(d.issue.Key)
			}
			// Add comment
			d.showCommentInput = true
			return d, d.commentInput.Focus()
		case "K":
			// Clone in the source issue's project.
			if d.issue != nil {
				issueKey := d.issue.Key
				return d, func() tea.Msg {
					clonedIssue, err := d.apiClient.CloneIssue(issueKey, nil)
					return messages.IssueClonedMsg{Issue: clonedIssue, Err: err}
				}
			}
		case "E":
			// Edit title (Shift+E) — use the rich single-line text input
			if d.issue != nil {
				modalWidth := d.width - 10
				if modalWidth < 60 {
					modalWidth = 60
				}
				d.titleEditor.SetWidth(modalWidth - 8)
				d.titleEditor.SetValue(d.issue.Summary)
				d.editMode = "title"
				return d, d.titleEditor.Focus()
			}
		case "g":
			if d.issue != nil {
				d.fieldsVisible = true
				d.fieldsLoading = true
				return d, func() tea.Msg {
					fields, err := d.apiClient.GetEditableFields(d.issue.Key)
					return editableFieldsLoadedMsg{fields: fields, err: err}
				}
			}
		case "P":
			if d.issue != nil {
				d.requestedField = "Story Points"
				d.fieldsVisible = true
				d.fieldsLoading = true
				return d, func() tea.Msg {
					fields, err := d.apiClient.GetEditableFields(d.issue.Key)
					return editableFieldsLoadedMsg{fields: fields, err: err}
				}
			}
		case "e":
			// Edit description
			if d.issue != nil {
				d.editMode = "description"

				// Calculate responsive dimensions
				modalWidth := d.width - 10 // Leave some padding
				if modalWidth < 60 {
					modalWidth = 60
				}
				textareaWidth := modalWidth - 8 // Account for modal padding and borders

				// Use most of the vertical space
				textareaHeight := d.height - 15 // Leave space for header, footer, help text
				if textareaHeight < 10 {
					textareaHeight = 10
				}
				if textareaHeight > 30 {
					textareaHeight = 30 // Cap at reasonable max
				}

				d.descriptionEditor.SetWidth(textareaWidth)
				d.descriptionEditor.SetHeight(textareaHeight)
				d.descriptionEditor.SetValue(d.issue.Description)
				d.descriptionEditor.Focus()
			}
		case "a":
			// Edit assignee - show autocomplete
			if d.issue != nil {
				d.autocomplete.SetWidth(d.width)
				return d, d.autocomplete.Show()
			}
		case "l":
			// Edit labels on details tab, or create link on linked tab
			if d.activeTab == "linked" && d.issue != nil {
				// Show link creation modal
				d.showLinkModal = true
				d.linkModalFocus = 0
				d.linkInput.Reset()
				d.linkTypePicker.Reset()
				d.linkTypePicker.SetLoading(true)
				return d, tea.Batch(d.linkInput.Focus(), d.loadLinkTypes())
			} else if d.issue != nil && !d.labelsModal.IsVisible() {
				// Edit labels - show modal
				d.labelsModal.SetWidth(d.width)
				return d, d.labelsModal.Show(d.issue.Key, d.issue.Labels)
			}
		case "s":
			if d.issue != nil {
				d.subtasksModal.SetWidth(d.width)
				return d, d.subtasksModal.Show(d.issue.Key, d.issue.Summary)
			}
		case "m":
			// Change status - load transitions and show modal
			if d.issue != nil && !d.transitionModal.IsVisible() {
				d.transitionModal.SetWidth(d.width)
				return d, d.transitionModal.Show(d.issue.Key)
			}
		case "f":
			// Edit fix versions - show modal
			if d.issue != nil && !d.fixVersionsModal.IsVisible() {
				d.fixVersionsModal.SetWidth(d.width)
				// Get current version ID (first one if multiple exist)
				currentVersionID := ""
				if len(d.issue.FixVersions) > 0 {
					currentVersionID = d.issue.FixVersions[0].ID
				}
				return d, d.fixVersionsModal.Show(d.issue.Key, currentVersionID)
			}
		case "C":
			if d.activeTab == "linked" && d.issue != nil {
				return d, copyToClipboard(d.apiClient.IssueURL(d.issue.Key))
			}
			// Edit components - show modal (Shift+C)
			if d.issue != nil && !d.componentsModal.IsVisible() {
				d.componentsModal.SetWidth(d.width)
				return d, d.componentsModal.Show(d.issue.Key, d.issue.Components)
			}
		case "i":
			// Epic link — Epic-type issues use parent/epic hierarchy instead
			if d.issue != nil && !d.epicModal.IsVisible() &&
				!strings.EqualFold(d.issue.IssueType.Name, "Epic") {
				d.epicModal.SetWidth(d.width)
				return d, d.epicModal.ShowLoading(d.issue.Key)
			}
		case "S":
			// Change sprint (Shift+S) — open modal immediately in loading state,
			// then fetch sprints in the background
			if d.issue != nil && !d.sprintModal.IsVisible() {
				d.sprintModal.SetWidth(d.width)
				currentSprintID := ""
				if d.issue != nil {
					currentSprintID = d.issue.SprintID
				}
				d.sprintModal.ShowLoading(currentSprintID)
				return d, func() tea.Msg {
					// Fetch active + future sprints so user can move forward or back
					sprints, err := d.apiClient.ListSprints("active,future")
					return sprintsLoadedMsg{sprints: sprints, err: err}
				}
			}

		// Tab switching with number keys and arrow keys
		case "1":
			d.activeTab = "details"
		case "2":
			d.activeTab = "linked"
		case "3":
			d.activeTab = "attachments"
		case "ctrl+o":
			// Open cached attachment in Preview
			if d.activeTab == "attachments" && d.issue != nil && len(d.issue.Attachments) > 0 {
				if cachePath, ok := d.attachmentCachePaths[d.attachmentsCursor]; ok && fileExists(cachePath) {
					return d, openFile(cachePath)
				}
			}
		case "right", "tab":
			// Cycle to next tab
			switch d.activeTab {
			case "details":
				d.activeTab = "linked"
			case "linked":
				d.activeTab = "attachments"
			case "attachments":
				d.activeTab = "details"
			default:
				d.activeTab = "details"
			}
		case "left", "shift+tab":
			// Cycle to previous tab
			switch d.activeTab {
			case "details":
				d.activeTab = "attachments"
			case "linked":
				d.activeTab = "details"
			case "attachments":
				d.activeTab = "linked"
			default:
				d.activeTab = "details"
			}

		// Linked issues tab-specific handlers
		case "d":
			if d.activeTab == "attachments" && d.issue != nil && len(d.issue.Attachments) > 0 {
				attachment := d.issue.Attachments[d.attachmentsCursor]
				return d, openInBrowser(attachment.ContentURL)
			}
			if d.activeTab == "linked" && d.issue != nil && len(d.linkedIssuesData) > 0 {
				// Delete selected link
				link := d.linkedIssuesData[d.linkedIssuesCursor]
				return d, d.unlinkIssues(d.issue.Key, link.LinkedIssueKey)
			}

		case "ctrl+d", "ctrl+u":
			// Half-page scroll (vim-style); only meaningful for the scrollable body
			d.focusCommentID = "" // manual scroll releases the inbox focus highlight
			step := d.halfPageScrollStep()
			if msg.String() == "ctrl+d" {
				d.scrollOffset += step
			} else {
				d.scrollOffset -= step
				if d.scrollOffset < 0 {
					d.scrollOffset = 0
				}
			}
		case "up", "k":
			// Navigation in lists or scroll in details tab
			if d.activeTab == "linked" && len(d.linkedIssuesData) > 0 {
				if d.linkedIssuesCursor > 0 {
					d.linkedIssuesCursor--
				}
			} else if d.activeTab == "attachments" && d.issue != nil && len(d.issue.Attachments) > 0 {
				if d.attachmentsCursor > 0 {
					d.attachmentsCursor--
				}
			} else {
				// Scroll up by 3 lines
				d.focusCommentID = ""
				d.scrollOffset -= 3
				if d.scrollOffset < 0 {
					d.scrollOffset = 0
				}
			}
		case "v":
			if link, ok := d.selectedLinkedIssue(); ok {
				return d, d.LoadLinkedIssue(link.LinkedIssueKey)
			}

		case "down", "j":
			// Navigation in lists or scroll in details tab
			if d.activeTab == "linked" && len(d.linkedIssuesData) > 0 {
				if d.linkedIssuesCursor < len(d.linkedIssuesData)-1 {
					d.linkedIssuesCursor++
				}
			} else if d.activeTab == "attachments" && d.issue != nil && len(d.issue.Attachments) > 0 {
				if d.attachmentsCursor < len(d.issue.Attachments)-1 {
					d.attachmentsCursor++
				}
			} else {
				// Scroll down by 3 lines
				d.focusCommentID = ""
				d.scrollOffset += 3
			}
		case "enter":
			// Actions based on active tab
			if link, ok := d.selectedLinkedIssue(); ok {
				return d, openInBrowser(d.apiClient.IssueURL(link.LinkedIssueKey))
			}
			if d.activeTab == "attachments" && d.issue != nil && len(d.issue.Attachments) > 0 {
				attachment := d.issue.Attachments[d.attachmentsCursor]
				if strings.HasPrefix(attachment.MimeType, "image/") {
					d.attachmentPreviewLoading = true
					return d, d.loadAttachmentPreview(attachment)
				}
				return d, openInBrowser(attachment.ContentURL)
			}
			if d.issue != nil {
				// Open issue in browser
				return d, openInBrowser(d.apiClient.IssueURL(d.issue.Key))
			}
		}

	case tea.MouseMsg:
		// Forward mouse events to active input widgets
		if d.showCommentInput {
			return d.handleCommentInput(msg)
		}
		if d.subtaskInputMode != "" {
			return d.handleSubtaskInput(msg)
		}
		if d.editMode == "description" {
			var cmd tea.Cmd
			d.descriptionEditor, cmd = d.descriptionEditor.Update(msg)
			return d, cmd
		}

	default:
		if d.HasSubtasksModal() {
			return d, d.subtasksModal.UpdateWithMsg(msg)
		}
		// Forward unhandled messages to visible widgets FIRST
		// This is crucial for widgets that need to handle their internal messages
		// (e.g., autocomplete needs teamMembersLoadedMsg)
		if d.autocomplete.IsVisible() {
			cmd := d.autocomplete.Update(msg)
			// Still update spinner even when forwarding to autocomplete
			var spinnerCmd tea.Cmd
			d.spinner, spinnerCmd = d.spinner.Update(msg)
			return d, tea.Batch(cmd, spinnerCmd)
		}

		// Update spinner
		var spinnerCmd tea.Cmd
		d.spinner, spinnerCmd = d.spinner.Update(msg)

		// Update textarea if in description edit mode
		var textareaCmd tea.Cmd
		if d.editMode == "description" {
			d.descriptionEditor, textareaCmd = d.descriptionEditor.Update(msg)
		}

		return d, tea.Batch(spinnerCmd, textareaCmd)
	}
	return d, nil
}
