package widgets

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/vimcity/jira-dash/internal/notify"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// InboxModal shows the notify cache (activity on assigned/watched
// issues) with per-item read state. Read actions write straight back to the
// shared cache so the Rex inbox menu stays in sync.
type InboxModal struct {
	visible        bool
	width          int
	height         int
	cursor         int
	scroll         int
	inbox          *notify.Inbox
	index          *notify.Index
	searching      bool
	query          string
	results        []notify.IndexIssue
	resultCursor   int
	loadErr        string
	statusMsg      string
	OnOpen         func(issueKey, eventID string) tea.Cmd
	OnRefresh      func() tea.Cmd
	OnInboxChanged func(unread int) // fires after read-state changes persist
	now            func() time.Time
	dirOverride    string
	loadedAtText   string
	lastInner      int // content width from the last View; row heights need it pre-render
}

// NewInboxModal creates an inbox modal.
func NewInboxModal() *InboxModal {
	return &InboxModal{now: time.Now}
}

// Show loads the cache from disk and displays the modal.
func (m *InboxModal) Show() {
	m.reload()
	m.visible = true
	m.cursor = 0
	m.scroll = 0
}

// Hide closes the modal.
func (m *InboxModal) Hide() { m.visible = false }

// IsVisible reports modal state.
func (m *InboxModal) IsVisible() bool { return m.visible }

// SetSize sets the terminal dimensions used for rendering.
func (m *InboxModal) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// Reload re-reads inbox.json from disk (picks up refresh results).
func (m *InboxModal) Reload() {
	m.reload()
	m.cursor = min(m.cursor, max(0, len(m.items())-1))
}

func (m *InboxModal) reload() {
	dir := m.dirOverride
	if dir == "" {
		var err error
		dir, err = notify.Dir()
		if err != nil {
			m.loadErr = err.Error()
			m.inbox = nil
			return
		}
	}
	inbox, err := notify.LoadInbox(dir)
	if err != nil {
		m.loadErr = err.Error()
		m.inbox = nil
		return
	}
	notify.SortInbox(inbox)
	m.inbox = inbox
	m.loadErr = ""
	m.loadedAtText = notify.RelativeAge(time.Unix(inbox.Epoch, 0), m.now())
	m.index, _ = notify.LoadIndex(dir)
}

func (m *InboxModal) items() []notify.InboxItem {
	if m.inbox == nil {
		return nil
	}
	return m.inbox.Items
}

func (m *InboxModal) selected() *notify.InboxItem {
	items := m.items()
	if m.cursor >= len(items) {
		return nil
	}
	return &items[m.cursor]
}

// Update handles modal input.
func (m *InboxModal) Update(msg tea.Msg) tea.Cmd {
	if !m.visible {
		return nil
	}
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return nil
	}
	m.statusMsg = ""
	if m.searching {
		return m.updateSearch(key)
	}
	items := m.items()

	switch key.String() {
	case "/", "s":
		m.searching = true
		m.query = ""
		m.results = nil
		m.resultCursor = 0
		return nil
	case "esc", "q":
		m.Hide()
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(items)-1 {
			m.cursor++
		}
	case "g":
		m.cursor = 0
	case "G":
		m.cursor = max(0, len(items)-1)
	case "enter":
		if item := m.selected(); item != nil && m.OnOpen != nil {
			evID := ""
			if ev := item.HeadlineEvent(); ev != nil {
				evID = ev.ID
			}
			m.Hide()
			return m.OnOpen(item.Key, evID)
		}
	case "m":
		if item := m.selected(); item != nil {
			marked := notify.MarkKey(m.inbox, item.Key)
			m.persist()
			m.statusMsg = fmt.Sprintf("marked %d event(s) read", marked)
			notify.SortInbox(m.inbox)
			m.cursor = min(m.cursor, max(0, len(items)-1))
		}
	case "a":
		marked := notify.MarkAll(m.inbox)
		m.persist()
		m.statusMsg = fmt.Sprintf("marked all read (%d)", marked)
		notify.SortInbox(m.inbox)
	case "r":
		if m.OnRefresh != nil {
			return m.OnRefresh()
		}
		m.reload()
		m.cursor = min(m.cursor, max(0, len(items)-1))
		m.statusMsg = "reloaded from cache"
	default:
		return nil
	}
	m.clampScroll()
	return nil
}

// updateSearch handles keys while the inline title/key search is active.
func (m *InboxModal) updateSearch(key tea.KeyMsg) tea.Cmd {
	switch key.Type {
	case tea.KeyRunes:
		m.query += string(key.Runes)
		m.runSearch()
		return nil
	case tea.KeySpace:
		m.query += " "
		m.runSearch()
		return nil
	case tea.KeyBackspace:
		runes := []rune(m.query)
		if len(runes) > 0 {
			m.query = string(runes[:len(runes)-1])
			m.runSearch()
		}
		return nil
	case tea.KeyEsc:
		if m.query != "" {
			m.query = ""
			m.results = nil
			m.resultCursor = 0
			return nil
		}
		m.searching = false
		return nil
	case tea.KeyUp, tea.KeyDown:
		if key.Type == tea.KeyUp && m.resultCursor > 0 {
			m.resultCursor--
		} else if key.Type == tea.KeyDown && m.resultCursor < len(m.results)-1 {
			m.resultCursor++
		}
		m.clampResultScroll()
		return nil
	case tea.KeyEnter:
		if m.resultCursor < len(m.results) && m.OnOpen != nil {
			issueKey := m.results[m.resultCursor].Key
			m.searching = false
			m.Hide()
			return m.OnOpen(issueKey, "")
		}
		return nil
	}
	return nil
}

func (m *InboxModal) runSearch() {
	if m.index == nil {
		m.results = nil
		return
	}
	m.results = notify.SearchIndex(m.index, m.query)
	if len(m.results) > 50 {
		m.results = m.results[:50]
	}
	m.resultCursor = 0
	m.scroll = 0
}

func (m *InboxModal) persist() {
	if m.inbox == nil {
		return
	}
	dir := m.dirOverride
	if dir == "" {
		d, err := notify.Dir()
		if err != nil {
			m.loadErr = err.Error()
			return
		}
		dir = d
	}
	if err := notify.SaveInbox(dir, m.inbox); err != nil {
		m.loadErr = err.Error()
	}
	if m.OnInboxChanged != nil {
		m.OnInboxChanged(notify.UnreadCount(m.inbox))
	}
}

func (m *InboxModal) visibleRows() int {
	rows := m.height - 8 // title + borders + footer
	if rows > 24 {
		rows = 24 // keep the card bounded instead of eating the screen
	}
	if rows < 3 {
		rows = 3
	}
	return rows
}

// inboxRow is one item plus its optional date-group header, with the line
// offset it occupies inside the rendered body.
type inboxRow struct {
	item   *notify.InboxItem
	header string   // pre-rendered day-header line, "" when the item starts no group
	lines  []string // pre-rendered item lines; the single source of truth for height
	start  int      // first line of this block, header included
}

// height is the block's line count: day header plus item lines.
func (r inboxRow) height() int {
	if r.header != "" {
		return len(r.lines) + 1
	}
	return len(r.lines)
}

// block returns the rendered lines, highlighting item lines when selected.
// The day header is never highlighted.
func (r inboxRow) block(cursor bool) []string {
	out := make([]string, 0, r.height())
	if r.header != "" {
		out = append(out, r.header)
	}
	for _, l := range r.lines {
		if cursor {
			l = bgLine(l, styles.ColorHighlight)
		}
		out = append(out, l)
	}
	return out
}

// buildRows renders every item once per frame; viewInbox then windows the
// rendered lines. Content and height come from the same line list, so they
// can never disagree.
func (m *InboxModal) buildRows(inner int) []inboxRow {
	items := m.items()
	rows := make([]inboxRow, 0, len(items))
	line := 0
	var prevDay string
	for i := range items {
		it := &items[i]
		header := ""
		if latest := it.HeadlineEvent(); latest != nil {
			if day := m.dayLabel(latest.At); day != prevDay {
				header = renderDayHeader(day, inner)
				prevDay = day
			}
		}
		lines := m.itemLines(it, inner)
		h := len(lines)
		if header != "" {
			h++
		}
		rows = append(rows, inboxRow{item: it, header: header, lines: lines, start: line})
		line += h
	}
	return rows
}

func (m *InboxModal) dayLabel(t time.Time) string {
	now := m.now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	yesterday := today.AddDate(0, 0, -1)
	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	switch {
	case !day.Before(today):
		return "Today"
	case !day.Before(yesterday):
		return "Yesterday"
	case today.Sub(day) < 7*24*time.Hour:
		return t.Format("Monday")
	default:
		return t.Format("Jan 2")
	}
}

// effectiveInner is the content width from the last View; clampScroll and the
// title position need row heights before the next render.
func (m *InboxModal) effectiveInner() int {
	if m.lastInner > 0 {
		return m.lastInner
	}
	return 90
}

func (m *InboxModal) clampScroll() {
	rows := m.buildRows(m.effectiveInner())
	total := 0
	for _, r := range rows {
		total += r.height()
	}
	if m.cursor >= 0 && m.cursor < len(rows) {
		r := rows[m.cursor]
		if r.start < m.scroll {
			m.scroll = r.start
		}
		if r.start+r.height() > m.scroll+m.visibleRows() {
			m.scroll = r.start + r.height() - m.visibleRows()
		}
	}
	if m.scroll > total-m.visibleRows() {
		m.scroll = max(0, total-m.visibleRows())
	}
	if m.scroll < 0 {
		m.scroll = 0
	}
}

func (m *InboxModal) clampResultScroll() {
	rows := m.visibleRows() - 1
	if rows < 1 {
		rows = 1
	}
	if m.resultCursor < m.scroll {
		m.scroll = m.resultCursor
	}
	if m.resultCursor >= m.scroll+rows {
		m.scroll = m.resultCursor - rows + 1
	}
	if m.scroll < 0 {
		m.scroll = 0
	}
}

// View renders the modal as a bounded, centered card.
func (m *InboxModal) View() string {
	if !m.visible {
		return ""
	}
	// Fixed card width (like the app's other modals) instead of full screen.
	boxWidth := m.width - 6
	if boxWidth > 104 {
		boxWidth = 104
	}
	if boxWidth < 50 {
		boxWidth = 50
	}
	inner := boxWidth - 6 // exact content width (borders + padding removed)
	m.lastInner = inner

	// Title row with unread badge and scroll position.
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(styles.ColorMauve)
	title := "Notifications"
	if m.inbox != nil {
		unread := notify.UnreadCount(m.inbox)
		badge := "all clear"
		if unread > 0 {
			badge = fmt.Sprintf("%d unread", unread)
		}
		title = fmt.Sprintf("Notifications · %s · updated %s ago", badge, m.loadedAtText)
	}
	position := ""
	if rows := m.buildRows(m.effectiveInner()); len(rows) > m.visibleRows() && m.cursor >= 0 {
		position = fmt.Sprintf("%d/%d", m.cursor+1, len(rows))
	}
	titleLine := titleStyle.Render(truncateLine(title, inner-12))
	if position != "" {
		titleLine = padLine(titleLine, lipgloss.NewStyle().Foreground(styles.ColorSubtext).Render(position), inner)
	}

	var lines []string
	if m.searching {
		lines = append(lines, m.viewSearch(inner))
	} else if m.loadErr != "" {
		lines = append(lines,
			lipgloss.NewStyle().Foreground(styles.ColorRed).Render("inbox unavailable: "+m.loadErr),
			lipgloss.NewStyle().Foreground(styles.ColorSubtext).Render("press r to retry the refresh"))
	} else if len(m.items()) == 0 {
		lines = append(lines,
			lipgloss.NewStyle().Foreground(styles.ColorGreen).Render("All clear — no new activity since you last looked"),
			lipgloss.NewStyle().Foreground(styles.ColorSubtext).Render("New comments, status moves, and assignments show up here."),
			"",
			lipgloss.NewStyle().Foreground(styles.ColorSubtext).Render("Press / to search any cached issue by title or key."))
	} else {
		lines = append(lines, m.viewInbox(inner)...)
	}

	footer := lipgloss.NewStyle().Foreground(styles.ColorSubtext).
		Render("↵ open · m read · a all read · r refresh · / search · esc close")
	if m.searching {
		footer = lipgloss.NewStyle().Foreground(styles.ColorSubtext).
			Render("↑↓ select · ↵ open · esc cancel")
	}
	if m.statusMsg != "" {
		footer = lipgloss.NewStyle().Foreground(styles.ColorGreen).Render(m.statusMsg)
	}

	body := strings.Join(lines, "\n")
	divider := lipgloss.NewStyle().Foreground(styles.ColorHighlight).Render(strings.Repeat("─", inner))
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(0, 2).
		Width(boxWidth - 2).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)
	content := titleLine + "\n" + divider + "\n" + body + "\n" + footer
	return box.Render(content)
}

// viewInbox renders the visible window of the item list, including day-group
// headers and a "more below" indicator when the list is scrolled.
func (m *InboxModal) viewInbox(inner int) []string {
	rows := m.buildRows(inner)
	total := 0
	for _, r := range rows {
		total += r.height()
	}
	budget := m.visibleRows()
	moreBelow := total > budget
	if moreBelow {
		budget-- // reserve a line for the indicator
	}
	end := m.scroll + budget

	items := m.items()
	var lines []string
	for _, r := range rows {
		if r.start >= end {
			break
		}
		h := r.height()
		if r.start+h <= m.scroll {
			continue
		}
		cursor := r.item != nil && m.cursor >= 0 && m.cursor < len(items) && items[m.cursor].Key == r.item.Key
		block := r.block(cursor)
		from := max(m.scroll-r.start, 0)
		to := min(h, end-r.start)
		lines = append(lines, block[from:to]...)
	}
	if moreBelow && m.scroll+budget < total {
		lines = append(lines, lipgloss.NewStyle().Foreground(styles.ColorSubtext).
			Render(fmt.Sprintf("  ▾ %d more — j/G to jump", total-m.scroll-budget)))
	}
	return lines
}

func (m *InboxModal) viewSearch(inner int) string {
	prompt := lipgloss.NewStyle().Foreground(styles.ColorYellow).Bold(true).Render("/ ") +
		truncateLine(m.query, inner-3) + "▏"
	if len(m.results) == 0 {
		hint := "type to search titles and keys…"
		if m.query != "" {
			hint = "no cached matches for \"" + m.query + "\""
		}
		return prompt + "\n" + lipgloss.NewStyle().Foreground(styles.ColorSubtext).Render(hint)
	}
	var lines []string
	lines = append(lines, prompt)
	rows := m.visibleRows() - 1
	for i := m.scroll; i < min(m.scroll+rows, len(m.results)); i++ {
		lines = append(lines, m.renderSearchResult(&m.results[i], i == m.resultCursor, inner))
	}
	return strings.Join(lines, "\n")
}

// renderDayHeader renders a day-group label with a trailing rule, e.g.
// "  Today ──────────────". Lavender label, faint rule.
func renderDayHeader(label string, inner int) string {
	head := "  " + label + " "
	ruleLen := inner - lipgloss.Width(head)
	if ruleLen < 1 {
		ruleLen = 1
	}
	lbl := lipgloss.NewStyle().Foreground(styles.ColorLavender).Bold(true).Render(head)
	rule := lipgloss.NewStyle().Foreground(styles.ColorHighlight).Render(strings.Repeat("─", ruleLen))
	return lbl + rule
}

func (m *InboxModal) renderSearchResult(issue *notify.IndexIssue, cursor bool, inner int) string {
	left := lipgloss.NewStyle().Foreground(styles.ColorBlue).Bold(true).Render(fmt.Sprintf("%-11s", issue.Key)) +
		lipgloss.NewStyle().Foreground(styles.ColorText).Render(truncateLine(issue.Summary, inner-11-9))
	right := lipgloss.NewStyle().Foreground(styles.ColorOverlay0).Render(notify.RelativeAge(issue.UpdatedAt, m.now()))
	line := padLine(left, right, inner)
	if cursor {
		line = bgLine(line, styles.ColorHighlight)
	}
	return line
}

// eventGlyph returns the marker and color for an event kind.
func eventGlyph(kind notify.EventKind) (string, lipgloss.TerminalColor) {
	switch kind {
	case notify.KindComment:
		return "✎", styles.ColorTeal
	case notify.KindStatus:
		return "▸", styles.ColorYellow
	case notify.KindNew:
		return "⇄", styles.ColorGreen
	default:
		return "·", styles.ColorSubtext
	}
}

// itemLines renders one item's lines: the title line plus the actor/
// transition line or the wrapped comment-body block. Content and height
// come from here and only here.
func (m *InboxModal) itemLines(item *notify.InboxItem, inner int) []string {
	latest := item.HeadlineEvent()
	unread := item.Unread()

	// Gutter: unread dot + type glyph. The glyph keeps its kind hue in both
	// states so the event type stays legible; bold adds emphasis on unread.
	dot := lipgloss.NewStyle().Foreground(styles.ColorOverlay0).Render("· ")
	if unread {
		dot = lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true).Render("● ")
	}
	gutter := dot
	if latest != nil {
		glyph, glyphColor := eventGlyph(latest.Kind)
		gs := lipgloss.NewStyle().Foreground(glyphColor)
		if unread {
			gs = gs.Bold(true)
		}
		gutter += gs.Render(glyph + " ")
	} else {
		gutter += lipgloss.NewStyle().Foreground(styles.ColorOverlay0).Render("· ")
	}

	// Right-aligned relative time (muted).
	timeStr := ""
	if latest != nil {
		if age := notify.RelativeAge(latest.At, m.now()); age != "" {
			timeStr = lipgloss.NewStyle().Foreground(styles.ColorOverlay0).Render(age)
		}
	}

	// Line 1: KEY (blue) + summary (bright when unread) … time.
	// The ticket title stays bright in both states (bold when unread) so it
	// never shares a color with the dimmed comment/event text on line 2.
	keyStyle := lipgloss.NewStyle().Foreground(styles.ColorBlue)
	sumStyle := lipgloss.NewStyle().Foreground(styles.ColorText)
	if unread {
		keyStyle = keyStyle.Bold(true)
		sumStyle = sumStyle.Bold(true)
	}
	keyStr := keyStyle.Render(item.Key + "  ")
	summaryBudget := inner - lipgloss.Width(gutter) - lipgloss.Width(keyStr) - lipgloss.Width(timeStr) - 3
	if summaryBudget < 8 {
		summaryBudget = 8
	}
	line1 := padLine(gutter+keyStr+sumStyle.Render(truncateLine(item.Summary, summaryBudget)), timeStr, inner)

	// Comment bodies get their own wrapped line(s) under the actor line so the
	// full text is readable without opening the issue; other event kinds keep
	// actor + colored transition on a single line.
	lines := []string{line1}
	if latest != nil {
		indent := strings.Repeat(" ", lipgloss.Width(gutter))
		var actorStr string
		if latest.Actor != "" {
			actorStr = lipgloss.NewStyle().Foreground(styles.ColorPeach).Render(latest.Actor)
		}
		if latest.Kind == notify.KindComment && latest.Detail != "" {
			if actorStr != "" {
				lines = append(lines, indent+actorStr)
			}
			wrapped := wrapPlain(latest.Detail, commentBodyWidth(inner))
			truncated := len(wrapped) > maxCommentBodyLines
			if truncated {
				wrapped = wrapped[:maxCommentBodyLines]
			}
			quote := lipgloss.NewStyle().Foreground(styles.ColorTeal).Render("❝ ")
			cont := strings.Repeat(" ", lipgloss.Width(indent)+2)
			bodyStyle := lipgloss.NewStyle().Foreground(styles.ColorOverlay0)
			for i, wl := range wrapped {
				if i == len(wrapped)-1 && truncated {
					wl += "…"
				}
				if i == 0 {
					lines = append(lines, indent+quote+bodyStyle.Render(wl))
				} else {
					lines = append(lines, cont+bodyStyle.Render(wl))
				}
			}
		} else if latest.Actor != "" || latest.Detail != "" {
			detailBudget := inner - lipgloss.Width(indent) - lipgloss.Width(actorStr) - 2
			if detailBudget < 4 {
				detailBudget = 4
			}
			var detailStr string
			if latest.Detail != "" {
				detailStr = renderEventDetail(latest.Detail, latest.Kind, detailBudget, unread)
			}
			var segs []string
			if actorStr != "" {
				segs = append(segs, actorStr)
			}
			if detailStr != "" {
				segs = append(segs, detailStr)
			}
			lines = append(lines, padRight(truncateLine(indent+strings.Join(segs, "  "), inner), inner))
		}
	}

	return lines
}

// renderEventDetail colors the "what happened" text by event kind. Status
// moves split into from → to so the new status pops; read items recede to
// subtext so unread activity stands out.
func renderEventDetail(detail string, kind notify.EventKind, width int, unread bool) string {
	// Defensive: sanitize cached detail at render time so stale or unmigrated
	// cache text (carriage returns, Jira markup) can never garble the modal.
	detail = notify.SanitizeJiraText(detail)
	if width < 4 {
		width = 4
	}
	// Accent for the "new" side of a transition, by event kind.
	accent := styles.ColorText
	switch kind {
	case notify.KindStatus:
		accent = styles.ColorYellow
	case notify.KindNew:
		accent = styles.ColorGreen
	}
	// "old → new" transitions: the old value recedes into a dark slate gray and
	// the new value pops in the kind's accent. High contrast in both hue and
	// brightness, so the two never collapse into the same whitish tone the pale
	// Frappé text colors did. Read items keep the hue but drop the bold.
	if from, to, ok := strings.Cut(detail, " → "); ok {
		// Role hues stay one-per-meaning: peach = the actor who did the thing,
		// pink = the assignee it moved away from, accent = the new value. Using
		// one hue for two user roles reads as a collision at a glance.
		fromColor := styles.ColorOverlay0
		if kind == notify.KindNew {
			fromColor = styles.ColorPink
		}
		arrow := lipgloss.NewStyle().Foreground(styles.ColorOverlay0).Render(" → ")
		remaining := width - lipgloss.Width(arrow)
		if remaining >= 4 {
			fromS := lipgloss.NewStyle().Foreground(fromColor).Render(truncateLine(from, remaining/2))
			toStyle := lipgloss.NewStyle().Foreground(accent)
			if unread {
				toStyle = toStyle.Bold(true)
			}
			toS := toStyle.Render(truncateLine(to, remaining-remaining/2))
			return fromS + arrow + toS
		}
	}
	if kind != notify.KindComment {
		if !unread {
			return lipgloss.NewStyle().Foreground(styles.ColorOverlay0).Render(truncateLine(detail, width))
		}
		switch kind {
		case notify.KindStatus:
			return lipgloss.NewStyle().Foreground(styles.ColorYellow).Render(truncateLine(detail, width))
		case notify.KindNew:
			return lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true).Render(truncateLine(detail, width))
		}
	}
	// Comment bodies get a teal quote mark and stay dim: the bright ticket
	// title on line 1 never shares a color with the comment on line 2.
	quote := lipgloss.NewStyle().Foreground(styles.ColorTeal).Render("❝ ")
	body := lipgloss.NewStyle().Foreground(styles.ColorOverlay0).Render(truncateLine(detail, width-lipgloss.Width(quote)))
	return quote + body
}

// bgLine applies a background across a whole line, re-applying it after every
// inner reset so colored spans don't punch holes in the highlight.
func bgLine(s string, bg lipgloss.TerminalColor) string {
	rendered := lipgloss.NewStyle().Background(bg).Render("\x00")
	prefix := strings.TrimSuffix(strings.TrimSuffix(rendered, "\x1b[0m"), "\x00")
	if prefix == "" {
		return s
	}
	return prefix + strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+prefix) + "\x1b[0m"
}

// padRight pads a string with spaces to the given display width.
func padRight(s string, n int) string {
	if w := lipgloss.Width(s); w < n {
		return s + strings.Repeat(" ", n-w)
	}
	return s
}

// padLine right-aligns right against the inner width.
func padLine(left, right string, inner int) string {
	gap := inner - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return truncateLine(left+" "+right, inner)
	}
	return left + strings.Repeat(" ", gap) + right
}

// commentBodyWidth is the column budget for a wrapped comment body: the card
// inner width minus the 4-col gutter and the 2-col quote indent. renderItem
// and itemHeight must agree exactly or the row windowing panics.
func commentBodyWidth(inner int) int { return inner - 6 }

// maxCommentBodyLines caps how many wrapped lines a comment body occupies in
// the inbox; anything longer is truncated with an ellipsis and opened in full.
const maxCommentBodyLines = 6

// wrapPlain word-wraps plain text (no ANSI escapes) to w display columns.
func wrapPlain(s string, w int) []string {
	if w < 10 {
		w = 10
	}
	var out []string
	cur := []rune{}
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = cur[:0]
		}
	}
	for _, word := range strings.Fields(s) {
		wr := []rune(word)
		for len(wr) > w {
			flush()
			out = append(out, string(wr[:w]))
			wr = wr[w:]
		}
		switch {
		case len(cur) == 0:
			cur = append(cur, wr...)
		case len(cur)+1+len(wr) <= w:
			cur = append(cur, ' ')
			cur = append(cur, wr...)
		default:
			flush()
			cur = append(cur, wr...)
		}
	}
	flush()
	if len(out) == 0 {
		out = append(out, "")
	}
	return out
}

// truncateLine clips s to n display columns, ANSI- and width-safe: it never
// splits an escape sequence or a wide character, and appends an ellipsis when
// it truncates. Using this (instead of raw rune slicing) keeps styled lines
// from overflowing the modal border.
func truncateLine(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= n {
		return s
	}
	if n == 1 {
		return "…"
	}
	return ansi.Truncate(s, n, "…")
}

// SetDirForPreview overrides the cache directory (used by previews/tests).
func (m *InboxModal) SetDirForPreview(dir string) { m.dirOverride = dir }
