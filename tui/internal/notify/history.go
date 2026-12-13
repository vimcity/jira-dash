package notify

import (
	"fmt"
	"strings"
	"time"

	"github.com/vimcity/jira-dash/internal/api"
)

// DeriveHistory turns one issue's full changelog and comment list into
// historical inbox events, keeping only those on or after `since`. Comments
// authored by the user are skipped (matching live-run behavior). Event IDs are
// stable so a later live run or repeat backfill de-duplicates instead of
// double-counting.
func DeriveHistory(
	key string,
	changelog []api.ChangelogItem,
	comments []api.Comment,
	selfNames []string,
	since time.Time,
) []Event {
	var events []Event
	for _, item := range changelog {
		if item.Created.Before(since) {
			continue
		}
		switch item.Field {
		case "status":
			if item.FromText == item.ToText {
				continue
			}
			detail := "moved to " + item.ToText
			if item.FromText != "" {
				detail = item.FromText + " → " + item.ToText
			}
			events = append(events, Event{
				ID:     fmt.Sprintf("hist:status:%s:%d:%s", key, item.Created.UnixNano(), item.ToText),
				Kind:   KindStatus,
				Key:    key,
				Actor:  displayName(item.Author),
				Detail: detail,
				At:     item.Created,
			})
		case "assignee":
			if item.FromText == item.ToText {
				continue
			}
			// Only assignment changes involving the user are notification-worthy;
			// bulk re-orgs between other people are noise in a personal inbox.
			if !matchesSelf(item.FromText, selfNames) && !matchesSelf(item.ToText, selfNames) {
				continue
			}
			// Render as "old → new" with "you" for the user so the UI can color
			// the two people differently and spotlight assignments to me.
			oldName, newName := item.FromText, item.ToText
			if matchesSelf(item.ToText, selfNames) {
				newName = "you"
			}
			if matchesSelf(item.FromText, selfNames) {
				oldName = "you"
			}
			var detail string
			if item.FromText == "" {
				detail = "assigned to " + newName
			} else {
				detail = oldName + " → " + newName
			}
			events = append(events, Event{
				ID:     fmt.Sprintf("hist:assignee:%s:%d:%s", key, item.Created.UnixNano(), item.ToText),
				Kind:   KindNew,
				Key:    key,
				Actor:  displayName(item.Author),
				Detail: detail,
				At:     item.Created,
			})
		}
	}
	for _, co := range comments {
		if co.Created.Before(since) || isSelf(co.Author, selfNames) {
			continue
		}
		events = append(events, Event{
			ID:     "comment:" + co.ID,
			Kind:   KindComment,
			Key:    key,
			Actor:  displayName(co.Author),
			Detail: commentPreview(co.Body),
			At:     co.Created,
		})
	}
	return events
}

// MergeHistory folds historical events into the inbox, creating issue items as
// needed and refreshing their metadata from byKey. Events at or after
// unreadSince stay unread (so recent history stands out); older ones are read.
// It returns the inbox plus every event ID it recorded, so the caller can mark
// them notified and avoid re-firing native notifications.
func MergeHistory(
	inbox *Inbox,
	byKey map[string]api.Issue,
	events []Event,
	unreadSince time.Time,
	now time.Time,
) (*Inbox, []string) {
	itemByKey := make(map[string]*InboxItem, len(inbox.Items)+len(byKey))
	for i := range inbox.Items {
		item := inbox.Items[i]
		inbox.Items = append(inbox.Items, item)
		itemByKey[inbox.Items[len(inbox.Items)-1].Key] = &inbox.Items[len(inbox.Items)-1]
	}

	var recorded []string
	for _, ev := range events {
		issue, ok := byKey[ev.Key]
		if !ok {
			continue
		}
		item, ok := itemByKey[ev.Key]
		if !ok {
			inbox.Items = append(inbox.Items, InboxItem{
				Key:       issue.Key,
				Summary:   issue.Summary,
				Status:    issue.Status.Name,
				IssueType: issue.IssueType.Name,
				URL:       issueURL(issue),
				UpdatedAt: issue.Updated,
			})
			item = &inbox.Items[len(inbox.Items)-1]
			itemByKey[ev.Key] = item
		}
		item.Summary = issue.Summary
		item.Status = issue.Status.Name
		item.IssueType = issue.IssueType.Name
		item.URL = issueURL(issue)
		if issue.Updated.After(item.UpdatedAt) {
			item.UpdatedAt = issue.Updated
		}

		duplicate := false
		for _, existing := range item.Events {
			if existing.ID == ev.ID {
				duplicate = true
				break
			}
		}
		if duplicate {
			recorded = append(recorded, ev.ID)
			continue
		}
		read := ev.At.Before(unreadSince)
		item.Events = append(item.Events, InboxEvent{
			ID:     ev.ID,
			Kind:   ev.Kind,
			Actor:  ev.Actor,
			Detail: ev.Detail,
			At:     ev.At,
			Read:   read,
		})
		recorded = append(recorded, ev.ID)
	}
	return inbox, recorded
}

// matchesSelf reports whether a Jira display value refers to the user, matching
// case-insensitively by equality or substring in either direction (display-name
// formats vary between "First Last", "Last, First", and account ids).
func matchesSelf(value string, selfNames []string) bool {
	v := strings.ToLower(strings.TrimSpace(value))
	if v == "" {
		return false
	}
	for _, name := range selfNames {
		n := strings.ToLower(strings.TrimSpace(name))
		if n == "" {
			continue
		}
		if v == n || strings.Contains(v, n) || strings.Contains(n, v) {
			return true
		}
	}
	return false
}
