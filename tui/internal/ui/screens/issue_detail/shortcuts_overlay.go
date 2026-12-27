package issue_detail

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/helpkeys"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

func (d *IssueDetail) shortcutHelpLines() []string {
	ctx := helpkeys.ContextHelpKey()
	return []string{
		"",
		lipgloss.NewStyle().Bold(true).Foreground(styles.ColorTeal).Render("Navigation"),
		fmt.Sprintf("  esc / q     Back to list"),
		fmt.Sprintf("  %s          Toggle this panel", ctx),
		fmt.Sprintf("  tab / ← →   Cycle tabs (details · linked · attachments)"),
		fmt.Sprintf("  1 2 3       Jump to tab (same as top row hints)"),
		"",
		lipgloss.NewStyle().Bold(true).Foreground(styles.ColorTeal).Render("Details tab"),
		"  enter       Open current issue in browser",
		"  y           Copy current issue link",
		"  c           Add comment",
		"  K           Clone issue",
		"  E / P       Edit title / story points",
		"  e           Edit description",
		"  a           Assignee",
		"  l           Labels",
		"  f / C       Fix versions / components",
		"  i           Epic link",
		"  S           Sprint",
		"  m           Status (transition)",
		"  g           Editable-fields menu (search + edit any field)",
		"  s           Open subtasks menu",
		"  j k / ↑ ↓   Scroll body",
		"  ctrl+d/u    Scroll half page down/up",
		"",
		lipgloss.NewStyle().Bold(true).Foreground(styles.ColorTeal).Render("Linked issues tab"),
		"  enter       Open selected link in browser",
		"  v           Open selected link in this viewer",
		"  l           Create link",
		"  d           Remove selected link",
		"  c / C       Copy issue key / link",
		"  j k / ↑ ↓   Move selection",
		"",
		lipgloss.NewStyle().Bold(true).Foreground(styles.ColorTeal).Render("Attachments tab"),
		"  enter       Open attachment URL",
		"  j k / ↑ ↓   Move selection",
		"",
		styles.Subtle.Render("Optional: JIRA_TUI_CONTEXT_HELP_KEY changes the key that opens this panel."),
		"",
		styles.Subtle.Render("j/k d/u · g/G top/bottom · esc, q, or " + ctx + " closes"),
	}
}

func (d *IssueDetail) clampShortcutsScroll() {
	avail := d.height - 6
	if avail < 8 {
		avail = 8
	}
	all := d.shortcutHelpLines()
	maxScroll := len(all) - avail
	if maxScroll < 0 {
		maxScroll = 0
	}
	if d.shortcutsScroll < 0 {
		d.shortcutsScroll = 0
	}
	if d.shortcutsScroll > maxScroll {
		d.shortcutsScroll = maxScroll
	}
}

func (d *IssueDetail) handleShortcutsOverlayKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		d.showShortcutsOverlay = false
		d.shortcutsScroll = 0
		return d, nil
	}
	if helpkeys.IsContextHelpKey(msg) {
		d.showShortcutsOverlay = false
		d.shortcutsScroll = 0
		return d, nil
	}
	switch msg.String() {
	case "j", "down":
		d.shortcutsScroll++
	case "k", "up":
		d.shortcutsScroll--
	case "d":
		d.shortcutsScroll += 6
	case "u":
		d.shortcutsScroll -= 6
	case "g":
		d.shortcutsScroll = 0
	case "G":
		d.shortcutsScroll = 1_000_000
	}
	d.clampShortcutsScroll()
	return d, nil
}

func (d *IssueDetail) renderShortcutsModal() string {
	title := styles.Title.Render(" Issue viewer shortcuts")
	all := append([]string{title}, d.shortcutHelpLines()...)

	modalW := d.width - 8
	if modalW < 52 {
		modalW = 52
	}
	if modalW > 78 {
		modalW = 78
	}

	avail := d.height - 6
	if avail < 8 {
		avail = 8
	}
	d.clampShortcutsScroll()
	start := d.shortcutsScroll
	end := start + avail
	if end > len(all) {
		end = len(all)
	}
	visible := strings.Join(all[start:end], "\n")

	footer := styles.Subtle.Render(fmt.Sprintf("scroll lines %d–%d of %d", start+1, end, len(all)))
	box := widgets.RenderModal(widgets.ModalConfig{
		Title:   "",
		Content: visible + "\n\n" + footer,
		Width:   modalW,
	})
	return widgets.CenterModal(box, d.width, d.height)
}
