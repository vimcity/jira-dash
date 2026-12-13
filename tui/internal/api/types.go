package api

import (
	"encoding/json"
	"strings"
	"time"
)

// IssueLink represents a linked issue
type IssueLink struct {
	LinkedIssueKey     string  `json:"linked_issue_key"`
	LinkType           string  `json:"link_type"`
	LinkedIssueSummary *string `json:"linked_issue_summary"`
	LinkedIssueStatus  *string `json:"linked_issue_status"`
}

// Attachment represents a file attachment
type Attachment struct {
	ID         string    `json:"id"`
	Filename   string    `json:"filename"`
	Size       int       `json:"size"`
	MimeType   string    `json:"mime_type"`
	ContentURL string    `json:"content_url"`
	Created    time.Time `json:"created"`
	Author     *User     `json:"author"`
}

// Issue represents a Jira issue from the backend
type Issue struct {
	Key             string                     `json:"key"`
	ID              string                     `json:"id"`
	Summary         string                     `json:"summary"`
	Description     string                     `json:"description"`
	Status          Status                     `json:"status"`
	Priority        *Priority                  `json:"priority"`
	IssueType       IssueType                  `json:"issue_type"`
	Assignee        *User                      `json:"assignee"`
	Reporter        User                       `json:"reporter"`
	Created         time.Time                  `json:"created"`
	Updated         time.Time                  `json:"updated"`
	StoryPoints     *int                       `json:"story_points"`
	Labels          []string                   `json:"labels"`
	FoundInBuild    string                     `json:"found_in_build,omitempty"`
	FixedInBuild    string                     `json:"fixed_in_build,omitempty"`
	VerifiedInBuild string                     `json:"verified_in_build,omitempty"`
	Flagged         bool                       `json:"flagged"`
	Components      []string                   `json:"components"`
	FixVersions     []Version                  `json:"fix_versions"`
	SprintID        string                     `json:"sprint_id"`
	SprintName      string                     `json:"sprint_name"`
	EpicKey         string                     `json:"epic_key"`
	EpicName        string                     `json:"epic_name"`
	ParentKey       string                     `json:"parent_key"`
	ParentSummary   string                     `json:"parent_summary"`
	Subtasks        []string                   `json:"subtasks"`
	LinkedIssues    []IssueLink                `json:"linked_issues"`
	Attachments     []Attachment               `json:"attachments"`
	CustomFields    map[string]json.RawMessage `json:"custom_fields,omitempty"`
}

// EffectiveStoryPoints returns the explicitly configured story-point value.
func (i Issue) EffectiveStoryPoints() int {
	if i.StoryPoints == nil {
		return 0
	}
	return *i.StoryPoints
}

// EditableField describes a field Jira allows editing on a particular issue.
type EditableField struct {
	ID            string               `json:"id"`
	Name          string               `json:"name"`
	Type          string               `json:"type"`
	Items         string               `json:"items,omitempty"`
	Required      bool                 `json:"required"`
	Value         json.RawMessage      `json:"value,omitempty"`
	AllowedValues []EditableFieldValue `json:"allowed_values,omitempty"`
}

type EditableFieldValue struct {
	ID    string `json:"id,omitempty"`
	Value string `json:"value,omitempty"`
	Name  string `json:"name,omitempty"`
}

// Status represents issue status
type Status struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

func normalizeStatusText(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// IsDoneLike reports whether a status should use done styling (green).
func (s Status) IsDoneLike() bool {
	cat := normalizeStatusText(s.Category)
	if cat == "done" || cat == "complete" {
		return true
	}
	switch normalizeStatusText(s.Name) {
	case "completed", "done", "resolved", "accepted", "closed":
		return true
	}
	return false
}

// IsInReviewLike reports whether a status should use in-review styling.
func (s Status) IsInReviewLike() bool {
	switch normalizeStatusText(s.Name) {
	case "in review":
		return true
	}
	return false
}

// IsInProgressLike reports whether a status should use in-progress styling.
func (s Status) IsInProgressLike() bool {
	if s.IsDoneLike() || s.IsInReviewLike() {
		return false
	}
	if strings.TrimSpace(s.Category) == "In Progress" {
		return true
	}
	return normalizeStatusText(s.Name) == "in progress"
}

// Priority represents issue priority
type Priority struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// IssueType represents the type of issue
type IssueType struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Subtask bool   `json:"subtask"`
}

// ExcludeSubtasksJQLClause is a JQL fragment that omits sub-task issue types.
const ExcludeSubtasksJQLClause = "issuetype not in subTaskIssueTypes()"

// IsSubtask reports whether this issue type is a sub-task.
func (it IssueType) IsSubtask() bool {
	if it.Subtask {
		return true
	}
	n := strings.ToLower(strings.TrimSpace(it.Name))
	return strings.Contains(n, "sub-task") || strings.Contains(n, "subtask")
}

// ShowInIssueTable reports whether issues of this type belong in main issue tables.
func (it IssueType) ShowInIssueTable() bool {
	return !it.IsSubtask()
}

// User represents a Jira user
type User struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
}

// Sprint represents a Jira sprint
type Sprint struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	State     string     `json:"state"`
	Goal      string     `json:"goal"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
}

// TransitionField describes a field Jira exposes on a transition screen.
type TransitionField struct {
	Required      bool                     `json:"required"`
	Name          string                   `json:"name"`
	Schema        map[string]interface{}   `json:"schema,omitempty"`
	AllowedValues []map[string]interface{} `json:"allowedValues,omitempty"`
}

// Transition represents an available status transition.
type Transition struct {
	ID     string                     `json:"id"`
	Name   string                     `json:"name"`
	To     Status                     `json:"to"`
	Fields map[string]TransitionField `json:"fields,omitempty"`
}

// IsResolveLike reports whether transition looks like a resolve/close/done transition.
func (t Transition) IsResolveLike() bool {
	name := strings.ToLower(strings.TrimSpace(t.Name))
	to := strings.ToLower(strings.TrimSpace(t.To.Name))
	return strings.Contains(name, "resolve") || strings.Contains(name, "close") || strings.Contains(name, "done") ||
		strings.Contains(to, "resolved") || strings.Contains(to, "close") || strings.Contains(to, "done")
}

// Comment represents a Jira issue comment
type Comment struct {
	ID      string    `json:"id"`
	Author  User      `json:"author"`
	Body    string    `json:"body"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
}

// ChangelogItem is one field change from an issue's changelog history
// (who changed which field, from and to what values, and when).
type ChangelogItem struct {
	ID       string
	Author   User
	Field    string // e.g. "status", "assignee"
	FromText string
	ToText   string
	Created  time.Time
}

// Version represents a Jira version/release
type Version struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Released bool   `json:"released"`
	Archived bool   `json:"archived"`
}

// Resolution represents a Jira resolution value.
type Resolution struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// TransitionRequest is the payload for transitioning an issue
type TransitionRequest struct {
	TransitionID string `json:"transition_id"`
}

// Epic represents a Jira epic
type Epic struct {
	Key         string    `json:"key"`
	ID          string    `json:"id"`
	Summary     string    `json:"summary"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	StatusName  string    `json:"status_name"`
	IssueCount  int       `json:"issue_count"`
	Created     time.Time `json:"created"`
	Updated     time.Time `json:"updated"`
}

// TeamMember is used for assignee autocomplete (Jira assignable users).
type TeamMember struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

// IssueCreate represents payload for creating an issue
type IssueCreate struct {
	Summary     string   `json:"summary"`
	Description string   `json:"description"`
	IssueType   string   `json:"issue_type"`
	Priority    *string  `json:"priority,omitempty"`
	Labels      []string `json:"labels,omitempty"`
	Assignee    *string  `json:"assignee,omitempty"`
	StoryPoints *int     `json:"story_points,omitempty"`
	EpicKey     *string  `json:"epic_key,omitempty"`
	SprintID    *string  `json:"sprint_id,omitempty"`
	ParentKey   *string  `json:"parent_key,omitempty"`
}

// Component represents a Jira component
type Component struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
