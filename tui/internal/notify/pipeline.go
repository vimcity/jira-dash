package notify

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/vimcity/jira-dash/internal/api"
)

const (
	assignedJQL      = "assignee = currentUser() AND statusCategory != Done"
	watchedJQL       = "watcher = currentUser() AND assignee != currentUser() AND statusCategory != Done"
	commentFetchCap  = 25
	maxInboxAge      = 14 * 24 * time.Hour
	inboxCap         = 100
	firstRunLookback = 24 * time.Hour
)

// Refresh pulls in-scope issues plus recent comments and changelogs, applies
// them to the cache, and persists inbox/index/state. The TUI calls it on
// launch and on manual refresh; there is no background daemon. It returns the
// new last-run timestamp and the unread count for the dashboard badge.
func Refresh(client *api.Client) (lastRun int64, unread int, err error) {
	dir, err := Dir()
	if err != nil {
		return 0, 0, err
	}
	inbox, err := LoadInbox(dir)
	if err != nil {
		return 0, 0, err
	}
	index, err := LoadIndex(dir)
	if err != nil {
		return 0, 0, err
	}
	state, err := LoadState(dir)
	if err != nil {
		return 0, 0, err
	}

	// Two queries avoid the single-page 100-result truncation of one combined JQL.
	assigned, err := client.SearchIssuesJQL(assignedJQL, 100)
	if err != nil {
		return 0, 0, fmt.Errorf("search assigned issues: %w", err)
	}
	watched, err := client.SearchIssuesJQL(watchedJQL, 100)
	if err != nil {
		return 0, 0, fmt.Errorf("search watched issues: %w", err)
	}
	issues := mergeIssues(assigned, watched)

	selfNames := selfIdentifiers(client)
	since := time.Unix(state.LastRun, 0)
	if state.LastRun == 0 {
		since = time.Now().Add(-firstRunLookback)
	}

	comments := make(map[string][]api.Comment)
	changelogs := make(map[string][]api.ChangelogItem)
	fetchedCount := 0
	for _, issue := range issues {
		if fetchedCount >= commentFetchCap {
			break
		}
		if !issue.Updated.After(since) && state.LastRun != 0 {
			continue
		}
		notes, err := client.GetComments(issue.Key)
		if err != nil {
			continue // best effort; next run retries via updated timestamp
		}
		comments[issue.Key] = notes
		if history, err := client.GetChangelog(issue.Key); err == nil {
			changelogs[issue.Key] = history
		}
		fetchedCount++
	}

	// First run: seed recent history transparently so the inbox is not empty
	// (Jira's global activity API is disabled on many instances; per-issue
	// changelogs are the source). Best effort — a failure must not wedge the
	// refresh.
	now := time.Now()
	newInbox, scopeIndex, newState, _ := ApplyRun(inbox, index, state, issues, comments, changelogs, selfNames, now)
	if state.LastRun == 0 {
		if seeded, _, sErr := seedHistory(client, newInbox, newState, issues, commentFetchCap, 14*24*time.Hour, now.Add(-24*time.Hour), now); sErr == nil {
			newInbox = seeded
		}
	}

	// Widen the search index beyond notify scope: recently updated project
	// issues let title search work on issues with no notification.
	newIndex := scopeIndex
	if client.JiraProjectKey != "" {
		if extra, err := client.SearchIssuesJQL(fmt.Sprintf(
			"project = %s AND updated >= \"-%dd\" ORDER BY updated DESC",
			client.JiraProjectKey, envInt("JIRA_NOTIFY_INDEX_DAYS", 14)), 100); err == nil {
			newIndex = MergeIndex(scopeIndex, extra, now)
		}
	}

	openKeys := make(map[string]bool, len(issues))
	for _, issue := range issues {
		openKeys[issue.Key] = true
	}
	Prune(newInbox, openKeys, maxInboxAge, now, inboxCap)
	SortInbox(newInbox)

	if err := SaveInbox(dir, newInbox); err != nil {
		return 0, 0, err
	}
	if err := SaveIndex(dir, newIndex); err != nil {
		return 0, 0, err
	}
	if err := newState.Save(); err != nil {
		return 0, 0, err
	}
	return newState.LastRun, UnreadCount(newInbox), nil
}

// mergeIssues dedupes two search results by key, keeping search order.
func mergeIssues(a, b []api.Issue) []api.Issue {
	seen := make(map[string]bool, len(a)+len(b))
	out := make([]api.Issue, 0, len(a)+len(b))
	for _, list := range [][]api.Issue{a, b} {
		for _, issue := range list {
			if !seen[issue.Key] {
				seen[issue.Key] = true
				out = append(out, issue)
			}
		}
	}
	return out
}

// selfIdentifiers lists the names and emails Jira may use for the current
// user so assignment changes can be told apart from other people's.
func selfIdentifiers(client *api.Client) []string {
	me, err := client.GetCurrentUser()
	if err != nil || me == nil {
		return nil
	}
	names := []string{me.Name, me.DisplayName, me.Email, me.Key}
	if at := strings.IndexByte(me.Email, '@'); at > 0 {
		names = append(names, me.Email[:at])
	}
	return names
}

// seedHistory scans the most recently updated in-scope issues, derives
// historical events from their changelogs and comments, merges them into the
// inbox, and stamps state so live refreshes continue from now without
// re-firing.
func seedHistory(
	client *api.Client,
	inbox *Inbox,
	state *State,
	issues []api.Issue,
	maxIssues int,
	lookback time.Duration,
	unreadSince time.Time,
	now time.Time,
) (*Inbox, int, error) {
	since := now.Add(-lookback)
	ordered := append([]api.Issue(nil), issues...)
	sort.SliceStable(ordered, func(a, b int) bool { return ordered[a].Updated.After(ordered[b].Updated) })
	if len(ordered) > maxIssues {
		ordered = ordered[:maxIssues]
	}

	selfNames := selfIdentifiers(client)
	byKey := make(map[string]api.Issue, len(ordered))
	var allEvents []Event
	for _, issue := range ordered {
		byKey[issue.Key] = issue
		changelog, clErr := client.GetChangelog(issue.Key)
		if clErr != nil {
			continue // best effort
		}
		var comments []api.Comment
		if notes, cErr := client.GetComments(issue.Key); cErr == nil {
			comments = notes
		}
		allEvents = append(allEvents, DeriveHistory(issue.Key, changelog, comments, selfNames, since)...)
		ids := make([]string, 0, len(comments))
		for _, co := range comments {
			ids = append(ids, co.ID)
		}
		state.MarkCommentsSeen(issue.Key, ids)
	}

	inbox, recorded := MergeHistory(inbox, byKey, allEvents, unreadSince, now)
	for _, id := range recorded {
		state.Notified[id] = true
	}
	for key, issue := range byKey {
		state.LastStatus[key] = issue.Status.Name
		state.InScope[key] = true
	}
	state.LastRun = now.Unix()
	return inbox, len(recorded), nil
}

func envInt(name string, def int) int {
	if v, err := strconv.Atoi(strings.TrimSpace(os.Getenv(name))); err == nil && v > 0 {
		return v
	}
	return def
}
