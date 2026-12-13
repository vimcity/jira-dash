// Package notify implements a cache-backed Jira inbox: a background fetcher
// derives events (new comments, status moves, newly assigned issues) from Jira,
// stores them with per-event read flags, and serves offline key/title search.
//
// Files live under JIRA_NOTIFY_DIR (default ~/.cache/jira-notify):
//
//	inbox.json  events grouped by issue, each with a read flag
//	state.json  seen comment IDs, last known status, notification bookkeeping
//	index.json  flat snapshot of in-scope issues for offline search
package notify

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// EventKind classifies an inbox event.
type EventKind string

const (
	KindComment EventKind = "comment"
	KindStatus  EventKind = "status"
	KindNew     EventKind = "new"
)

// InboxEvent is one notable thing that happened on an issue.
type InboxEvent struct {
	ID     string    `json:"id"`
	Kind   EventKind `json:"kind"`
	Actor  string    `json:"actor,omitempty"`
	Detail string    `json:"detail,omitempty"`
	At     time.Time `json:"at"`
	Read   bool      `json:"read"`
}

// InboxItem groups the events for a single issue.
type InboxItem struct {
	Key       string       `json:"key"`
	Summary   string       `json:"summary"`
	Status    string       `json:"status"`
	IssueType string       `json:"issue_type"`
	URL       string       `json:"url"`
	UpdatedAt time.Time    `json:"updated_at"`
	Events    []InboxEvent `json:"events"`
}

// Unread reports whether the item has any unread event.
func (i InboxItem) Unread() bool {
	for _, ev := range i.Events {
		if !ev.Read {
			return true
		}
	}
	return false
}

// LatestEvent returns the most recent event, or nil when the item has none.
func (i InboxItem) LatestEvent() *InboxEvent {
	var latest *InboxEvent
	for idx := range i.Events {
		if latest == nil || i.Events[idx].At.After(latest.At) {
			latest = &i.Events[idx]
		}
	}
	return latest
}

// HeadlineEvent returns the event to show as the item's summary line: the
// most recent unread event when there is one (so the actor/detail match the
// unread marker), otherwise the most recent event.
func (i InboxItem) HeadlineEvent() *InboxEvent {
	var latest, latestUnread *InboxEvent
	for idx := range i.Events {
		ev := &i.Events[idx]
		if latest == nil || ev.At.After(latest.At) {
			latest = ev
		}
		if !ev.Read && (latestUnread == nil || ev.At.After(latestUnread.At)) {
			latestUnread = ev
		}
	}
	if latestUnread != nil {
		return latestUnread
	}
	return latest
}

// Inbox is the on-disk inbox cache.
type Inbox struct {
	Epoch int64       `json:"epoch"`
	Items []InboxItem `json:"items"`
}

// State tracks what a previous run already saw so events fire only once.
type State struct {
	SeenComments map[string][]string `json:"seen_comments"` // issue key -> comment IDs
	LastStatus   map[string]string   `json:"last_status"`   // issue key -> status name
	InScope      map[string]bool     `json:"in_scope"`      // issue keys present on previous run
	Notified     map[string]bool     `json:"notified"`      // event IDs already sent
	LastNotified map[string]int64    `json:"last_notified"` // issue key -> epoch of last notification
	LastRun      int64               `json:"last_run"`      // epoch of previous fetch

	path string
}

func newState() *State {
	return &State{
		SeenComments: map[string][]string{},
		LastStatus:   map[string]string{},
		InScope:      map[string]bool{},
		Notified:     map[string]bool{},
		LastNotified: map[string]int64{},
	}
}

func (s *State) commentSeen(key, commentID string) bool {
	for _, id := range s.SeenComments[key] {
		if id == commentID {
			return true
		}
	}
	return false
}

// MarkCommentsSeen records comment IDs as already processed for an issue, so a
// later live run does not re-emit comments that a backfill already seeded.
func (s *State) MarkCommentsSeen(key string, ids []string) {
	s.markCommentsSeen(key, ids)
}

func (s *State) markCommentsSeen(key string, ids []string) {
	merged := s.SeenComments[key]
	known := make(map[string]bool, len(merged)+len(ids))
	for _, id := range merged {
		known[id] = true
	}
	for _, id := range ids {
		if !known[id] {
			merged = append(merged, id)
			known[id] = true
		}
	}
	// Keep the tail only; comments on a single issue are bounded in practice.
	if len(merged) > 500 {
		merged = merged[len(merged)-500:]
	}
	s.SeenComments[key] = merged
}

// IndexIssue is the flat search record for one issue.
type IndexIssue struct {
	Key       string    `json:"key"`
	Summary   string    `json:"summary"`
	Status    string    `json:"status"`
	IssueType string    `json:"issue_type"`
	Assignee  string    `json:"assignee"`
	UpdatedAt time.Time `json:"updated_at"`
	URL       string    `json:"url"`
}

// Index is the offline search cache.
type Index struct {
	Epoch  int64        `json:"epoch"`
	Issues []IndexIssue `json:"issues"`
}

// Dir returns the state directory, creating it when needed.
func Dir() (string, error) {
	if dir := strings.TrimSpace(os.Getenv("JIRA_NOTIFY_DIR")); dir != "" {
		if strings.HasPrefix(dir, "~") {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		return dir, nil
	}
	cacheHome := strings.TrimSpace(os.Getenv("XDG_CACHE_HOME"))
	if cacheHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		cacheHome = filepath.Join(home, ".cache")
	}
	dir := filepath.Join(cacheHome, "jira-notify")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func readJSONFile(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}

func writeJSONFile(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// LoadInbox reads inbox.json; a missing file yields an empty inbox.
func LoadInbox(dir string) (*Inbox, error) {
	inbox := &Inbox{}
	if err := readJSONFile(filepath.Join(dir, "inbox.json"), inbox); err != nil {
		if os.IsNotExist(err) {
			return inbox, nil
		}
		return nil, err
	}
	return inbox, nil
}

// LoadState reads state.json; a missing file yields fresh state.
func LoadState(dir string) (*State, error) {
	state := newState()
	state.path = filepath.Join(dir, "state.json")
	if err := readJSONFile(state.path, state); err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		// A corrupt file must not wedge the fetcher; state.SeenComments etc.
		// may be nil after a failed unmarshal, so normalize.
		state = newState()
		state.path = filepath.Join(dir, "state.json")
	}
	if state.SeenComments == nil {
		state.SeenComments = map[string][]string{}
	}
	if state.LastStatus == nil {
		state.LastStatus = map[string]string{}
	}
	if state.InScope == nil {
		state.InScope = map[string]bool{}
	}
	if state.Notified == nil {
		state.Notified = map[string]bool{}
	}
	if state.LastNotified == nil {
		state.LastNotified = map[string]int64{}
	}
	return state, nil
}

func (s *State) Save() error { return writeJSONFile(s.path, s) }

// SaveInbox writes inbox.json atomically enough for a local cache.
func SaveInbox(dir string, inbox *Inbox) error {
	return writeJSONFile(filepath.Join(dir, "inbox.json"), inbox)
}

// LoadIndex reads index.json; a missing file yields an empty index.
func LoadIndex(dir string) (*Index, error) {
	index := &Index{}
	if err := readJSONFile(filepath.Join(dir, "index.json"), index); err != nil {
		if os.IsNotExist(err) {
			return index, nil
		}
		return nil, err
	}
	return index, nil
}

// SaveIndex writes index.json.
func SaveIndex(dir string, index *Index) error {
	return writeJSONFile(filepath.Join(dir, "index.json"), index)
}

// SortInbox orders items unread-first, then by most recent event.
func SortInbox(inbox *Inbox) {
	sort.SliceStable(inbox.Items, func(a, b int) bool {
		ia, ib := inbox.Items[a], inbox.Items[b]
		if ia.Unread() != ib.Unread() {
			return ia.Unread()
		}
		la, lb := ia.LatestEvent(), ib.LatestEvent()
		if la == nil && lb == nil {
			return ia.Key < ib.Key
		}
		if la == nil {
			return false
		}
		if lb == nil {
			return true
		}
		return la.At.After(lb.At)
	})
}

// UnreadCount counts events not yet read across the inbox.
func UnreadCount(inbox *Inbox) int {
	n := 0
	for _, item := range inbox.Items {
		for _, ev := range item.Events {
			if !ev.Read {
				n++
			}
		}
	}
	return n
}

// MarkKey marks every event on the given issue key(s) as read.
func MarkKey(inbox *Inbox, keys ...string) int {
	wanted := make(map[string]bool, len(keys))
	for _, key := range keys {
		wanted[strings.ToUpper(strings.TrimSpace(key))] = true
	}
	marked := 0
	for i := range inbox.Items {
		if !wanted[inbox.Items[i].Key] {
			continue
		}
		for j := range inbox.Items[i].Events {
			if !inbox.Items[i].Events[j].Read {
				inbox.Items[i].Events[j].Read = true
				marked++
			}
		}
	}
	return marked
}

// MarkAll marks every event in the inbox as read.
func MarkAll(inbox *Inbox) int {
	marked := 0
	for i := range inbox.Items {
		for j := range inbox.Items[i].Events {
			if !inbox.Items[i].Events[j].Read {
				inbox.Items[i].Events[j].Read = true
				marked++
			}
		}
	}
	return marked
}

// Prune drops stale items: fully-read items whose newest event is older than
// maxAge, or whose issue has left the open scope. Cap bounds the file size.
func Prune(inbox *Inbox, openKeys map[string]bool, maxAge time.Duration, now time.Time, cap int) {
	kept := inbox.Items[:0]
	for _, item := range inbox.Items {
		if item.Unread() {
			kept = append(kept, item)
			continue
		}
		latest := item.LatestEvent()
		if latest == nil || now.Sub(latest.At) > maxAge {
			continue
		}
		if openKeys != nil && !openKeys[item.Key] {
			continue
		}
		kept = append(kept, item)
	}
	inbox.Items = kept
	if cap > 0 && len(inbox.Items) > cap {
		SortInbox(inbox)
		inbox.Items = inbox.Items[:cap]
	}
}
