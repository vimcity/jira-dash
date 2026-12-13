package notify

import (
	"strings"
	"testing"
	"time"

	"github.com/vimcity/jira-dash/internal/api"
)

var base = time.Date(2026, 2, 10, 12, 0, 0, 0, time.UTC)

func issue(key, summary, status string, updated time.Time) api.Issue {
	return api.Issue{
		Key:       key,
		Summary:   summary,
		Status:    api.Status{Name: status, Category: "indeterminate"},
		IssueType: api.IssueType{Name: "Bug"},
		Updated:   updated,
	}
}

func comment(id, author, body string, created time.Time) api.Comment {
	return api.Comment{ID: id, Body: body, Created: created, Author: api.User{Name: author, DisplayName: author}}
}

func TestApplyRunFirstRunSeedsWithoutEvents(t *testing.T) {
	state := newState()
	issues := []api.Issue{issue("ABC-1", "first", "To Do", base.Add(-48*time.Hour))}
	comments := map[string][]api.Comment{"ABC-1": {comment("101", "someone", "old news", base.Add(-40*time.Hour))}}

	inbox, _, next, events := ApplyRun(&Inbox{}, &Index{}, state, issues, comments, nil, []string{"me"}, base)
	if len(events) != 0 {
		t.Fatalf("first run should not emit events, got %v", events)
	}
	if len(inbox.Items) != 0 {
		t.Fatalf("first run inbox should be empty, got %+v", inbox.Items)
	}
	if !next.commentSeen("ABC-1", "101") {
		t.Fatal("first run should seed seen comments")
	}
	if next.LastRun == 0 {
		t.Fatal("first run should stamp LastRun")
	}
}

func TestApplyRunDetectsCommentsStatusAndNew(t *testing.T) {
	state := newState()
	state.LastRun = base.Add(-1 * time.Hour).Unix()
	state.LastStatus["ABC-1"] = "To Do"
	state.InScope["ABC-1"] = true
	state.SeenComments["ABC-1"] = []string{"101"}

	issues := []api.Issue{
		issue("ABC-1", "first", "In Review", base.Add(-30*time.Minute)),
		issue("ABC-2", "brand new", "To Do", base.Add(-10*time.Minute)),
	}
	comments := map[string][]api.Comment{
		"ABC-1": {
			comment("101", "someone", "old news", base.Add(-40*time.Hour)), // already seen
			comment("202", "reviewer", "please take a look", base.Add(-20*time.Minute)),
			comment("203", "me", "thanks!", base.Add(-15*time.Minute)), // own comment, skipped
		},
		"ABC-2": {comment("301", "reporter", "heads up", base.Add(-9*time.Minute))},
	}

	inbox, _, next, events := ApplyRun(&Inbox{}, &Index{}, state, issues, comments, nil, []string{"me", "Me"}, base)

	byID := map[string]bool{}
	for _, ev := range events {
		byID[ev.ID] = true
	}
	for _, want := range []string{"comment:202", "new:ABC-2", "comment:301", "status:ABC-1:In Review"} {
		if !byID[want] {
			t.Errorf("missing event %s (got %v)", want, events)
		}
	}
	if len(events) != 4 {
		t.Errorf("expected exactly 4 events, got %d: %v", len(events), events)
	}
	if len(inbox.Items) != 2 {
		t.Fatalf("expected 2 inbox items, got %d", len(inbox.Items))
	}
	if !next.commentSeen("ABC-1", "203") {
		t.Error("own comments must still be marked seen")
	}
	for _, item := range inbox.Items {
		for _, ev := range item.Events {
			if ev.Read {
				t.Errorf("new events must start unread: %v", ev)
			}
		}
	}
}

func TestApplyRunIsIdempotent(t *testing.T) {
	state := newState()
	state.LastRun = base.Add(-1 * time.Hour).Unix()
	state.LastStatus["ABC-1"] = "To Do"
	state.InScope["ABC-1"] = true
	issues := []api.Issue{issue("ABC-1", "first", "In Review", base.Add(-30*time.Minute))}
	comments := map[string][]api.Comment{"ABC-1": {comment("202", "reviewer", "look", base.Add(-20*time.Minute))}}

	_, _, next, events := ApplyRun(&Inbox{}, &Index{}, state, issues, comments, nil, nil, base)
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %v", events)
	}
	// Same inputs again: state now knows everything.
	_, _, _, events2 := ApplyRun(&Inbox{}, &Index{}, next, issues, comments, nil, nil, base)
	if len(events2) != 0 {
		t.Fatalf("second run should be silent, got %v", events2)
	}
}

func TestApplyRunChangelogAttributesStatusAndAssignment(t *testing.T) {
	state := newState()
	state.LastRun = base.Add(-1 * time.Hour).Unix()
	state.LastStatus["ABC-1"] = "To Do"
	state.InScope["ABC-1"] = true

	issues := []api.Issue{
		issue("ABC-1", "first", "In Review", base.Add(-30*time.Minute)),
		issue("ABC-2", "newly assigned", "To Do", base.Add(-10*time.Minute)),
	}
	changelogs := map[string][]api.ChangelogItem{
		"ABC-1": {
			{ID: "h1", Field: "status", FromText: "To Do", ToText: "In Review",
				Author: api.User{Name: "sam", DisplayName: "Sam Lee"}, Created: base.Add(-25 * time.Minute)},
		},
		"ABC-2": {
			{ID: "h2", Field: "assignee", ToText: "me",
				Author: api.User{Name: "lead", DisplayName: "Team Lead"}, Created: base.Add(-11 * time.Minute)},
		},
	}

	_, _, _, events := ApplyRun(&Inbox{}, &Index{}, state, issues, nil, changelogs, []string{"me"}, base)

	byID := map[string]Event{}
	for _, ev := range events {
		byID[ev.ID] = ev
	}
	status := byID["status:ABC-1:In Review"]
	if status.Actor != "Sam Lee" {
		t.Errorf("status actor = %q, want Sam Lee", status.Actor)
	}
	if status.Detail != "To Do → In Review" {
		t.Errorf("status detail = %q, want from → to", status.Detail)
	}
	newEv := byID["new:ABC-2"]
	if newEv.Actor != "Team Lead" || newEv.Detail != "assigned to you" {
		t.Errorf("new event = %+v, want Team Lead assigned-to-you", newEv)
	}
}

func TestApplyRunChangelogMissingFallsBack(t *testing.T) {
	state := newState()
	state.LastRun = base.Add(-1 * time.Hour).Unix()
	state.LastStatus["ABC-1"] = "To Do"
	state.InScope["ABC-1"] = true
	issues := []api.Issue{issue("ABC-1", "first", "In Review", base.Add(-30*time.Minute))}

	_, _, _, events := ApplyRun(&Inbox{}, &Index{}, state, issues, nil, nil, nil, base)
	if len(events) != 1 {
		t.Fatalf("expected status event, got %v", events)
	}
	if events[0].Actor != "" || events[0].Detail != "moved to In Review" {
		t.Errorf("fallback event = %+v, want unattributed move", events[0])
	}
}

func TestMarkAndUnread(t *testing.T) {
	inbox := &Inbox{Items: []InboxItem{
		{Key: "ABC-1", Events: []InboxEvent{{ID: "a", Read: false}, {ID: "b", Read: true}}},
		{Key: "ABC-2", Events: []InboxEvent{{ID: "c", Read: false}}},
	}}
	if got := UnreadCount(inbox); got != 2 {
		t.Fatalf("unread = %d, want 2", got)
	}
	if marked := MarkKey(inbox, "abc-1"); marked != 1 {
		t.Fatalf("MarkKey marked %d, want 1", marked)
	}
	if inbox.Items[0].Unread() {
		t.Error("ABC-1 should be read after MarkKey")
	}
	if marked := MarkAll(inbox); marked != 1 {
		t.Fatalf("MarkAll marked %d, want 1", marked)
	}
	if got := UnreadCount(inbox); got != 0 {
		t.Fatalf("unread = %d after MarkAll, want 0", got)
	}
}

func TestPruneDropsOldReadAndOutOfScope(t *testing.T) {
	inbox := &Inbox{Items: []InboxItem{
		{Key: "OLD-1", Events: []InboxEvent{{ID: "a", At: base.Add(-30 * 24 * time.Hour), Read: true}}},
		{Key: "GONE", Events: []InboxEvent{{ID: "b", At: base.Add(-time.Hour), Read: true}}},
		{Key: "FRESH", Events: []InboxEvent{{ID: "c", At: base.Add(-time.Hour), Read: true}}},
		{Key: "UNREAD", Events: []InboxEvent{{ID: "d", At: base.Add(-30 * 24 * time.Hour), Read: false}}},
	}}
	open := map[string]bool{"FRESH": true, "UNREAD": true}
	Prune(inbox, open, 14*24*time.Hour, base, 0)
	keys := map[string]bool{}
	for _, item := range inbox.Items {
		keys[item.Key] = true
	}
	if keys["OLD-1"] || keys["GONE"] {
		t.Errorf("stale items kept: %v", keys)
	}
	if !keys["FRESH"] || !keys["UNREAD"] {
		t.Errorf("live items dropped: %v", keys)
	}
}

func TestSearchIndexRanksExactAndSubstringFirst(t *testing.T) {
	index := &Index{Issues: []IndexIssue{
		{Key: "ABC-99", Summary: "unrelated thing"},
		{Key: "XYZ-123", Summary: "login timeout bug"},
		{Key: "ABC-1", Summary: "refunding the customer order"},
	}}
	results := SearchIndex(index, "ABC-1")
	if len(results) == 0 || results[0].Key != "ABC-1" {
		t.Fatalf("exact key should win: %v", results)
	}
	results = SearchIndex(index, "refund")
	if len(results) != 1 || results[0].Key != "ABC-1" {
		t.Fatalf("substring hits = %v, want only ABC-1", results)
	}
	results = SearchIndex(index, "lto")
	if len(results) != 1 || results[0].Key != "XYZ-123" {
		t.Fatalf("fuzzy hit wrong: %v", results)
	}
}

func TestMergeIndexKeepsAndAdds(t *testing.T) {
	prev := &Index{Issues: []IndexIssue{{Key: "OLD-1", Summary: "kept"}}}
	fetched := []api.Issue{
		issue("NEW-1", "fresh", "To Do", base),
		issue("OLD-1", "updated summary", "Done", base),
	}
	merged := MergeIndex(prev, fetched, base)
	byKey := map[string]IndexIssue{}
	for _, i := range merged.Issues {
		byKey[i.Key] = i
	}
	if len(merged.Issues) != 2 {
		t.Fatalf("merged = %d issues, want 2", len(merged.Issues))
	}
	if byKey["OLD-1"].Summary != "updated summary" {
		t.Error("merge should refresh existing entries")
	}
	if byKey["NEW-1"].Key == "" {
		t.Error("merge should add new entries")
	}
}

func TestHeadlineEventPrefersLatestUnread(t *testing.T) {
	item := InboxItem{Events: []InboxEvent{
		{ID: "old-unread", At: base.Add(-3 * time.Hour)},
		{ID: "new-read", At: base.Add(-1 * time.Hour), Read: true},
		{ID: "mid-unread", At: base.Add(-2 * time.Hour)},
	}}
	if ev := item.HeadlineEvent(); ev == nil || ev.ID != "mid-unread" {
		t.Fatalf("headline = %+v, want mid-unread", ev)
	}
	allRead := InboxItem{Events: []InboxEvent{
		{ID: "a", At: base.Add(-2 * time.Hour), Read: true},
		{ID: "b", At: base.Add(-1 * time.Hour), Read: true},
	}}
	if ev := allRead.HeadlineEvent(); ev == nil || ev.ID != "b" {
		t.Fatalf("headline = %+v, want newest (b)", ev)
	}
}

func TestDeriveHistoryFiltersAndAttributes(t *testing.T) {
	changelog := []api.ChangelogItem{
		{Field: "status", FromText: "To Do", ToText: "In Progress", Author: api.User{Name: "sam", DisplayName: "Sam"}, Created: base.Add(-48 * time.Hour)},
		{Field: "status", FromText: "In Progress", ToText: "In Progress", Author: api.User{DisplayName: "Sam"}, Created: base.Add(-47 * time.Hour)}, // no-op, skipped
		{Field: "assignee", FromText: "", ToText: "me", Author: api.User{DisplayName: "Lead"}, Created: base.Add(-40 * time.Hour)},
		{Field: "status", FromText: "To Do", ToText: "Done", Author: api.User{DisplayName: "Sam"}, Created: base.Add(-30 * 24 * time.Hour)}, // older than since
	}
	comments := []api.Comment{
		{ID: "c1", Body: "hello there", Author: api.User{DisplayName: "Alice"}, Created: base.Add(-20 * time.Hour)},
		{ID: "c2", Body: "my own note", Author: api.User{DisplayName: "me", Name: "me"}, Created: base.Add(-10 * time.Hour)}, // self, skipped
	}
	events := DeriveHistory("ABC-1", changelog, comments, []string{"me"}, base.Add(-72*time.Hour))
	byKind := map[EventKind]int{}
	for _, ev := range events {
		byKind[ev.Kind]++
	}
	if byKind[KindStatus] != 1 {
		t.Errorf("expected 1 status event, got %d (%v)", byKind[KindStatus], events)
	}
	if byKind[KindNew] != 1 {
		t.Errorf("expected 1 assignee event, got %d", byKind[KindNew])
	}
	if byKind[KindComment] != 1 {
		t.Errorf("expected 1 comment event (self skipped), got %d", byKind[KindComment])
	}
	if len(events) != 3 {
		t.Errorf("expected 3 events total, got %d: %v", len(events), events)
	}
}

func TestMergeHistoryReadSplitAndDedup(t *testing.T) {
	byKey := map[string]api.Issue{"ABC-1": issue("ABC-1", "summary", "In Progress", base)}
	events := []Event{
		{ID: "e-old", Kind: KindStatus, Key: "ABC-1", At: base.Add(-48 * time.Hour), Detail: "old"},
		{ID: "e-new", Kind: KindComment, Key: "ABC-1", At: base.Add(-1 * time.Hour), Detail: "fresh"},
	}
	unreadSince := base.Add(-24 * time.Hour)
	inbox, recorded := MergeHistory(&Inbox{}, byKey, events, unreadSince, base)
	if len(inbox.Items) != 1 || len(inbox.Items[0].Events) != 2 {
		t.Fatalf("expected 1 item with 2 events, got %+v", inbox.Items)
	}
	byID := map[string]InboxEvent{}
	for _, ev := range inbox.Items[0].Events {
		byID[ev.ID] = ev
	}
	if byID["e-old"].Read != true {
		t.Error("old event should be read")
	}
	if byID["e-new"].Read != false {
		t.Error("recent event should stay unread")
	}
	if len(recorded) != 2 {
		t.Errorf("recorded = %d, want 2", len(recorded))
	}
	// Re-merging the same events must not duplicate.
	inbox2, _ := MergeHistory(inbox, byKey, events, unreadSince, base)
	if len(inbox2.Items[0].Events) != 2 {
		t.Errorf("re-merge duplicated events: %d", len(inbox2.Items[0].Events))
	}
}

func TestDeriveHistorySkipsUnrelatedAssignments(t *testing.T) {
	changelog := []api.ChangelogItem{
		{Field: "assignee", FromText: "Alice", ToText: "Bob", Author: api.User{DisplayName: "Mgr"}, Created: base.Add(-10 * time.Hour)},
		{Field: "assignee", FromText: "Bob", ToText: "Jane Doe", Author: api.User{DisplayName: "Mgr"}, Created: base.Add(-9 * time.Hour)},
	}
	events := DeriveHistory("ABC-1", changelog, nil, []string{"Jane Doe", "jane.doe@example.com"}, base.Add(-72*time.Hour))
	if len(events) != 1 {
		t.Fatalf("expected only the self-involving assignment, got %d: %v", len(events), events)
	}
	if events[0].Detail != "Bob → you" {
		t.Errorf("detail = %q, want 'Bob → you' (self as new assignee)", events[0].Detail)
	}
}

func TestSanitizeJiraText(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Testing\r \r \u00a0\r \r \u00a0*Total Failures*", "Testing Total Failures"},
		{"Hi [~jane.doe@example.com] please add", "Hi @jane.doe please add"},
		{"see [APP-1|https://x/y] for *details*", "see APP-1 for details"},
		{"line1\r\nline2\nline3", "line1 line2 line3"},
		{"a\t\tb   c", "a b c"},
		{"!image-2026-12-02.png!", "[image]"},
	}
	for _, c := range cases {
		if got := sanitizeJiraText(c.in); got != c.want {
			t.Errorf("sanitizeJiraText(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	// No carriage returns, tabs, or NBSP survive.
	if s := sanitizeJiraText("a\rb\u00a0c\td"); strings.ContainsAny(s, "\r\n\t") || strings.Contains(s, "\u00a0") {
		t.Errorf("sanitize left control/space chars: %q", s)
	}
}

func TestCommentPreviewKeepsFullSanitizedBody(t *testing.T) {
	long := strings.Repeat("é", 150) // multi-byte runes
	got := commentPreview(long)
	if want := sanitizeJiraText(long); got != want {
		t.Error("commentPreview should keep the full sanitized body")
	}
	if n := len([]rune(got)); n != 150 {
		t.Errorf("preview runes = %d, want 150 (no truncation)", n)
	}
}
