package widgets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/notify"
)

func newTestInboxModal(t *testing.T) (*InboxModal, string) {
	t.Helper()
	dir := t.TempDir()
	inbox := &notify.Inbox{Epoch: time.Now().Unix(), Items: []notify.InboxItem{
		{Key: "ABC-2", Summary: "second", Status: "To Do", Events: []notify.InboxEvent{
			{ID: "c2", Kind: notify.KindComment, Actor: "sam", Detail: "look", At: time.Now().Add(-time.Hour)},
		}},
		{Key: "ABC-1", Summary: "first", Status: "In Review", Events: []notify.InboxEvent{
			{ID: "c1", Kind: notify.KindComment, At: time.Now().Add(-2 * time.Hour), Read: true},
		}},
	}}
	if err := notify.SaveInbox(dir, inbox); err != nil {
		t.Fatal(err)
	}
	index := &notify.Index{Epoch: time.Now().Unix(), Issues: []notify.IndexIssue{
		{Key: "ABC-1", Summary: "first", Status: "In Review"},
		{Key: "XYZ-9", Summary: "wallet adjustment", Status: "To Do"},
	}}
	if err := notify.SaveIndex(dir, index); err != nil {
		t.Fatal(err)
	}
	m := NewInboxModal()
	m.dirOverride = dir
	m.SetSize(100, 30)
	return m, dir
}

func key(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestInboxModalShowLoadsSortedUnreadFirst(t *testing.T) {
	m, _ := newTestInboxModal(t)
	m.Show()
	if !m.IsVisible() {
		t.Fatal("modal should be visible")
	}
	items := m.items()
	if len(items) != 2 || items[0].Key != "ABC-2" {
		t.Fatalf("unread item should sort first: %+v", items)
	}
	if m.selected().Key != "ABC-2" {
		t.Fatalf("cursor should start on first item, got %s", m.selected().Key)
	}
}

func TestInboxModalMarkReadPersists(t *testing.T) {
	m, dir := newTestInboxModal(t)
	m.Show()
	m.Update(key("m"))

	reloaded, err := notify.LoadInbox(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range reloaded.Items {
		for _, ev := range item.Events {
			if !ev.Read {
				t.Fatalf("event %s should be read after marking", ev.ID)
			}
		}
	}
}

func TestInboxModalMarkAllAndOpen(t *testing.T) {
	m, _ := newTestInboxModal(t)
	var opened string
	m.OnOpen = func(issueKey, eventID string) tea.Cmd {
		opened = issueKey
		return nil
	}
	m.Show()
	m.Update(key("a"))
	if notify.UnreadCount(m.inbox) != 0 {
		t.Fatal("mark-all should clear unread")
	}
	m.Update(key("down"))
	m.Update(key("enter"))
	if m.IsVisible() {
		t.Fatal("enter should close the modal")
	}
	if opened != "ABC-1" {
		t.Fatalf("OnOpen called with %q, want ABC-1", opened)
	}
}

func TestInboxModalEscapeCloses(t *testing.T) {
	m, _ := newTestInboxModal(t)
	m.Show()
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.IsVisible() {
		t.Fatal("esc should close the modal")
	}
}

func TestInboxModalSearchFindsCachedIssues(t *testing.T) {
	m, _ := newTestInboxModal(t)
	var opened string
	m.OnOpen = func(issueKey, eventID string) tea.Cmd {
		opened = issueKey
		return nil
	}
	m.Show()
	m.Update(key("/"))
	if !m.searching {
		t.Fatal("slash should enter search mode")
	}
	for _, r := range "wallet" {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if len(m.results) != 1 || m.results[0].Key != "XYZ-9" {
		t.Fatalf("search results = %+v, want XYZ-9", m.results)
	}
	if view := m.View(); !strings.Contains(view, "wallet adjustment") {
		t.Fatal("view should render search results")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.IsVisible() || m.searching {
		t.Fatal("enter should close search and modal")
	}
	if opened != "XYZ-9" {
		t.Fatalf("opened %q, want XYZ-9", opened)
	}
}

func TestInboxModalSearchBackspaceAndEscape(t *testing.T) {
	m, _ := newTestInboxModal(t)
	m.Show()
	m.Update(key("/"))
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	if m.query != "ab" {
		t.Fatalf("query = %q", m.query)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	if m.query != "a" {
		t.Fatalf("query after backspace = %q", m.query)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc}) // clears query
	if m.query != "" || !m.searching {
		t.Fatal("first esc should clear the query")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc}) // leaves search
	if m.searching {
		t.Fatal("second esc should leave search mode")
	}
	if !m.IsVisible() {
		t.Fatal("modal should still be open")
	}
}

func TestInboxModalMissingCacheShowsHint(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nonexistent")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	m := NewInboxModal()
	m.dirOverride = dir
	m.SetSize(100, 30)
	m.Show()
	view := m.View()
	if view == "" {
		t.Fatal("view should render an empty-state message")
	}
	if m.inbox == nil || notify.UnreadCount(m.inbox) != 0 {
		t.Fatal("missing cache should yield empty inbox")
	}
}
