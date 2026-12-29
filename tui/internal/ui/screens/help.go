package screens

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/keybindings"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

type HelpScope string

const (
	HelpScopeAll         HelpScope = "all"
	HelpScopeDashboard   HelpScope = "dashboard"
	HelpScopeIssues      HelpScope = "issues"
	HelpScopeIssueDetail HelpScope = "issue-detail"
)

type ShortcutItem struct {
	Key  string
	Desc string
	Tags []string
}

type ShortcutSection struct {
	Title string
	Items []ShortcutItem
}

// Help displays keyboard shortcuts for current context.
type Help struct {
	width         int
	height        int
	scroll        int
	contentHeight int
	scope         HelpScope
	filter        string
}

func NewHelp(scope HelpScope) *Help {
	return &Help{scope: scope}
}

func (h *Help) Init() tea.Cmd { return nil }

func (h *Help) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h.width = msg.Width
		h.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return h, nil
		case "j", "down":
			if h.scroll < h.getMaxScroll() {
				h.scroll++
			}
		case "k", "up":
			if h.scroll > 0 {
				h.scroll--
			}
		case "backspace":
			if len(h.filter) > 0 {
				runes := []rune(h.filter)
				h.filter = string(runes[:len(runes)-1])
				h.scroll = 0
			}
		case "ctrl+u":
			h.filter = ""
			h.scroll = 0
		default:
			if len(msg.String()) == 1 {
				h.filter += msg.String()
				h.scroll = 0
			}
		}
	}

	return h, nil
}

func (h *Help) View() string {
	if h.width == 0 || h.height == 0 {
		return "Loading help..."
	}

	content := h.buildHelpContent()
	lines := strings.Split(content, "\n")
	h.contentHeight = len(lines)
	visibleRows := h.getVisibleRows()
	start := h.scroll
	end := h.scroll + visibleRows
	if end > len(lines) {
		end = len(lines)
	}
	if start > end {
		start = end
	}
	visibleContent := strings.Join(lines[start:end], "\n")

	return lipgloss.NewStyle().Foreground(styles.ColorText).Background(styles.ColorBase).Width(h.width).Height(h.height).Render(lipgloss.JoinVertical(
		lipgloss.Left,
		h.renderHeader(),
		visibleContent,
		h.renderFooter(),
	))
}

func (h *Help) renderHeader() string {
	title := styles.Title.Render(" Jira Dash - " + h.scopeTitle())
	subtitle := styles.Subtle.Render("Type to filter • backspace delete • ctrl+u clear • j/k or ↑/↓ scroll")
	filterValue := h.filter
	if filterValue == "" {
		filterValue = styles.Subtle.Render("type to search shortcuts")
	}
	filterLine := lipgloss.NewStyle().Foreground(styles.ColorYellow).Render("Filter: ") + filterValue
	divider := strings.Repeat("─", h.width)
	return lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		subtitle,
		filterLine,
		lipgloss.NewStyle().Foreground(styles.ColorSubtext).Render(divider),
	)
}

func (h *Help) renderFooter() string {
	scrollInfo := ""
	if h.contentHeight > h.getVisibleRows() {
		current := h.scroll + h.getVisibleRows()
		if current > h.contentHeight {
			current = h.contentHeight
		}
		scrollInfo = fmt.Sprintf(" [%d/%d lines]", current, h.contentHeight)
	}
	divider := strings.Repeat("─", h.width)
	info := styles.Subtle.Render(fmt.Sprintf("Press %s or ESC to close%s", keybindings.Current().Help, scrollInfo))
	return lipgloss.JoinVertical(
		lipgloss.Left,
		lipgloss.NewStyle().Foreground(styles.ColorSubtext).Render(divider),
		info,
	)
}

func (h *Help) buildHelpContent() string {
	sectionTitle := lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true).MarginTop(1).MarginBottom(1)
	keyStyle := lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(styles.ColorText)
	renderKey := func(key, desc string) string {
		keyWidth := 20
		return keyStyle.Render(fmt.Sprintf("  %-*s", keyWidth, key)) + descStyle.Render(desc)
	}

	sections := []string{}
	for _, section := range helpSections(h.scope) {
		items := filterShortcutItems(section.Items, h.filter)
		if len(items) == 0 {
			continue
		}
		sections = append(sections, sectionTitle.Render(section.Title))
		for _, item := range items {
			sections = append(sections, renderKey(item.Key, item.Desc))
		}
		sections = append(sections, "")
	}
	if len(sections) == 0 {
		return styles.Subtle.Render("No shortcuts match current filter.")
	}
	return strings.TrimRight(strings.Join(sections, "\n"), "\n")
}

func helpSections(scope HelpScope) []ShortcutSection {
	appearance := ShortcutSection{Title: "APPEARANCE", Items: []ShortcutItem{
		{Key: keybindings.Current().Theme, Desc: "Search themes (plain dashboard or Help; not while editing / in viewer)", Tags: []string{"theme", "appearance", "color", "light", "dark"}},
	}}
	global := ShortcutSection{Title: "GLOBAL NAVIGATION", Items: []ShortcutItem{
		{Key: "Tab", Desc: "Next saved JQL view", Tags: []string{"view", "tab"}},
		{Key: "Shift+Tab", Desc: "Previous saved JQL view", Tags: []string{"view", "tab"}},
		{Key: keybindings.Current().Quit, Desc: "Quit application", Tags: []string{"quit", "exit"}},
		{Key: keybindings.Current().Help, Desc: "Context help for current screen", Tags: []string{"help", "shortcuts"}},
		{Key: "Esc", Desc: "Go back / cancel / close modal", Tags: []string{"back", "close"}},
	}}
	list := ShortcutSection{Title: "LIST NAVIGATION", Items: []ShortcutItem{
		{Key: "j / ↓", Desc: "Move down one row", Tags: []string{"move", "down"}},
		{Key: "k / ↑", Desc: "Move up one row", Tags: []string{"move", "up"}},
		{Key: "u / Ctrl+U", Desc: "Scroll up half page", Tags: []string{"scroll"}},
		{Key: "d / Ctrl+D", Desc: "Scroll down half page", Tags: []string{"scroll"}},
		{Key: "g", Desc: "Jump to top", Tags: []string{"top"}},
		{Key: "G", Desc: "Jump to bottom", Tags: []string{"bottom"}},
		{Key: "h", Desc: "Scroll left in table", Tags: []string{"left", "table"}},
		{Key: "l", Desc: "Scroll right in table", Tags: []string{"right", "table"}},
	}}
	dashboard := ShortcutSection{Title: "DASHBOARD", Items: []ShortcutItem{
		{Key: "Enter / v", Desc: "View selected issue details", Tags: []string{"open", "viewer"}},
		{Key: "t / Tab", Desc: "Cycle saved JQL views", Tags: []string{"view", "dashboard", "cycle"}},
		{Key: "T", Desc: "Search saved views", Tags: []string{"view", "dashboard", "search"}},
		{Key: "J", Desc: "Run JQL; Tab completes fields and assignee/reporter users; Ctrl+↑ opens searchable query history", Tags: []string{"jql", "query", "history", "assignee", "reporter", "autocomplete"}},
		{Key: "L / M / p / X", Desc: "Save ad-hoc JQL / rename / toggle pin / delete saved JQL view", Tags: []string{"view", "save", "rename", "pin", "delete"}},
		{Key: "S / R", Desc: "Cycle sort column / reverse sort", Tags: []string{"sort", "table"}},
		{Key: "P", Desc: "Choose sprint scope for saved views that support it", Tags: []string{"sprint", "scope", "query"}},
		{Key: "m", Desc: "Change status", Tags: []string{"status", "transition"}},
		{Key: "K", Desc: "Clone issue", Tags: []string{"clone"}},
		{Key: "F", Desc: "Toggle flag", Tags: []string{"flag", "blocked"}},
		{Key: "s", Desc: "Open subtasks modal", Tags: []string{"subtask", "subtasks"}},
		{Key: "i", Desc: "Open notification inbox (activity on your issues)", Tags: []string{"inbox", "notifications", "activity", "unread"}},
		{Key: "c / C", Desc: "Copy issue key / link", Tags: []string{"copy", "link"}},
		{Key: "y / D", Desc: "Copy summary/title / description", Tags: []string{"copy", "summary", "description"}},
		{Key: "f", Desc: "Open filter modal", Tags: []string{"filter"}},
		{Key: "x", Desc: "Clear dashboard filters", Tags: []string{"clear", "filter"}},
		{Key: "r", Desc: "Reload current query", Tags: []string{"refresh", "reload"}},
		{Key: "n", Desc: "Load 100 more query results", Tags: []string{"more", "pagination"}},
	}}
	issues := ShortcutSection{Title: "ISSUES TAB", Items: []ShortcutItem{
		{Key: "Enter / v", Desc: "View selected issue details", Tags: []string{"open", "viewer"}},
		{Key: "a", Desc: "Assign issue", Tags: []string{"assign"}},
		{Key: "m", Desc: "Change status", Tags: []string{"status", "transition"}},
		{Key: "K", Desc: "Clone issue", Tags: []string{"clone"}},
		{Key: "F", Desc: "Toggle flag", Tags: []string{"flag", "blocked"}},
		{Key: "s", Desc: "Open subtasks modal", Tags: []string{"subtask", "subtasks"}},
		{Key: "n", Desc: "Load more issues", Tags: []string{"pagination", "more"}},
		{Key: "/", Desc: "Open filter modal", Tags: []string{"filter"}},
		{Key: "x", Desc: "Clear filters and JQL", Tags: []string{"clear", "jql"}},
		{Key: "J", Desc: "Open JQL query modal", Tags: []string{"jql", "search"}},
		{Key: "e", Desc: "Edit current JQL query", Tags: []string{"jql", "edit"}},
		{Key: "f / i", Desc: "Search by issue key", Tags: []string{"search", "issue id", "key"}},
		{Key: "c", Desc: "Copy issue key", Tags: []string{"copy"}},
		{Key: "C", Desc: "Copy issue link", Tags: []string{"copy", "link"}},
		{Key: "t", Desc: "Quick scope: previous + current + next sprint values", Tags: []string{"sprint", "filter"}},
		{Key: "T", Desc: "Select sprint values", Tags: []string{"sprint", "filter", "select"}},
		{Key: "D", Desc: "Copy issue description", Tags: []string{"copy", "description"}},
		{Key: "r", Desc: "Reload issues", Tags: []string{"refresh", "reload"}},
	}}
	issueDetail := ShortcutSection{Title: "ISSUE VIEWER", Items: []ShortcutItem{
		{Key: "Esc", Desc: "Close issue viewer", Tags: []string{"back", "close"}},
		{Key: "?", Desc: "Open issue-viewer help", Tags: []string{"help"}},
		{Key: "1 / 2 / 3", Desc: "Jump to Details / Linked / Files tab", Tags: []string{"tabs", "linked", "files"}},
		{Key: "Tab / ← →", Desc: "Cycle viewer tabs", Tags: []string{"tabs"}},
		{Key: "Enter", Desc: "Open current issue or selected linked issue in browser", Tags: []string{"browser", "open"}},
		{Key: "v", Desc: "Open selected linked issue in viewer", Tags: []string{"linked", "viewer"}},
		{Key: "c", Desc: "Add comment", Tags: []string{"comment", "comments"}},
		{Key: "E / P", Desc: "Edit title / story points", Tags: []string{"edit", "points", "title"}},
		{Key: "e", Desc: "Edit description", Tags: []string{"edit", "description"}},
		{Key: "a", Desc: "Edit assignee", Tags: []string{"assign", "assignee"}},
		{Key: "l", Desc: "Edit labels or create link on Linked tab", Tags: []string{"labels", "link"}},
		{Key: "f / C / S / i", Desc: "Edit fix versions / components / sprint / epic link", Tags: []string{"versions", "components", "sprint", "epic"}},
		{Key: "g", Desc: "Open the editable-fields menu (search and edit any Jira field)", Tags: []string{"fields", "edit", "menu"}},
		{Key: "m", Desc: "Change status", Tags: []string{"status", "transition"}},
		{Key: "s", Desc: "Open subtasks menu", Tags: []string{"subtask", "subtasks"}},
		{Key: "d", Desc: "Remove selected linked issue", Tags: []string{"delete", "linked"}},
		{Key: "j / k / ↑ / ↓", Desc: "Scroll or move selection", Tags: []string{"move", "scroll"}},
	}}

	switch scope {
	case HelpScopeDashboard:
		return []ShortcutSection{global, appearance, list, dashboard}
	case HelpScopeIssues:
		return []ShortcutSection{global, appearance, list, issues}
	case HelpScopeIssueDetail:
		return []ShortcutSection{appearance, issueDetail}
	default:
		return []ShortcutSection{global, appearance, list, dashboard, issues, issueDetail}
	}
}

func filterShortcutItems(items []ShortcutItem, filter string) []ShortcutItem {
	if filter == "" {
		return items
	}
	needle := strings.ToLower(strings.TrimSpace(filter))
	filtered := make([]ShortcutItem, 0, len(items))
	for _, item := range items {
		hay := strings.ToLower(item.Key + " " + item.Desc + " " + strings.Join(item.Tags, " "))
		if strings.Contains(hay, needle) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (h *Help) scopeTitle() string {
	switch h.scope {
	case HelpScopeDashboard:
		return "Dashboard Shortcuts"
	case HelpScopeIssues:
		return "Issues Shortcuts"
	case HelpScopeIssueDetail:
		return "Issue Viewer Shortcuts"
	default:
		return "All Shortcuts"
	}
}

func (h *Help) getVisibleRows() int {
	headerLines := 5
	footerLines := 2
	visible := h.height - headerLines - footerLines
	if visible < 1 {
		visible = 1
	}
	return visible
}

func (h *Help) getMaxScroll() int {
	maxScroll := h.contentHeight - h.getVisibleRows()
	if maxScroll < 0 {
		maxScroll = 0
	}
	return maxScroll
}
