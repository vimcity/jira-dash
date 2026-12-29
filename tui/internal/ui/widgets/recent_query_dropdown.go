package widgets

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

const recentQueryDropdownRows = 5

// RecentQueryDropdown is an inline, filterable history list for a query editor.
type RecentQueryDropdown struct {
	open     bool
	filter   textinput.Model
	items    []string
	selected int
}

func NewRecentQueryDropdown() *RecentQueryDropdown {
	filter := textinput.New()
	filter.Placeholder = "Type to filter recent queries..."
	filter.Prompt = ""
	filter.CharLimit = 0
	filter.TextStyle = lipgloss.NewStyle().Foreground(styles.ColorText)
	filter.PlaceholderStyle = styles.Subtle
	filter.Cursor.Style = lipgloss.NewStyle().Foreground(styles.ColorMauve)
	return &RecentQueryDropdown{filter: filter}
}

func (d *RecentQueryDropdown) Open(items []string) bool {
	if len(items) == 0 {
		return false
	}
	d.items = append(d.items[:0], items...)
	d.selected = 0
	d.filter.SetValue("")
	d.filter.Focus()
	d.open = true
	return true
}

func (d *RecentQueryDropdown) Close() {
	d.open = false
	d.filter.Blur()
	d.filter.SetValue("")
	d.items = nil
	d.selected = 0
}

func (d *RecentQueryDropdown) IsOpen() bool {
	return d.open
}

// Update handles picker keys and returns a query when the user selects one.
func (d *RecentQueryDropdown) Update(msg tea.Msg) (string, bool, tea.Cmd) {
	if !d.open {
		return "", false, nil
	}
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		var cmd tea.Cmd
		d.filter, cmd = d.filter.Update(msg)
		d.selected = 0
		return "", false, cmd
	}

	switch key.String() {
	case "esc":
		d.Close()
		return "", false, nil
	case "up":
		if d.selected > 0 {
			d.selected--
		}
		return "", false, nil
	case "down":
		items := d.filteredItems()
		if d.selected < len(items)-1 {
			d.selected++
		}
		return "", false, nil
	case "tab", "enter":
		items := d.filteredItems()
		if len(items) == 0 {
			return "", false, nil
		}
		query := items[d.selected]
		d.Close()
		return query, true, nil
	default:
		var cmd tea.Cmd
		d.filter, cmd = d.filter.Update(msg)
		d.selected = 0
		return "", false, cmd
	}
}

func (d *RecentQueryDropdown) View(width int) string {
	refreshTextInputTheme(&d.filter)
	if !d.open {
		return ""
	}
	if width < 32 {
		width = 32
	}
	innerWidth := width
	d.filter.Width = innerWidth

	content := d.filter.View()
	items := d.filteredItems()
	if len(items) == 0 {
		content += "\n" + styles.Subtle.Render("No matching queries")
	} else {
		startIndex := 0
		if len(items) > recentQueryDropdownRows {
			startIndex = d.selected - recentQueryDropdownRows/2
			if startIndex < 0 {
				startIndex = 0
			}
			if maxStart := len(items) - recentQueryDropdownRows; startIndex > maxStart {
				startIndex = maxStart
			}
		}
		endIndex := startIndex + recentQueryDropdownRows
		if endIndex > len(items) {
			endIndex = len(items)
		}
		visible := items[startIndex:endIndex]
		for index, query := range visible {
			prefix := "  "
			style := lipgloss.NewStyle().Foreground(styles.ColorText)
			if startIndex+index == d.selected {
				prefix = "› "
				style = lipgloss.NewStyle().Foreground(styles.ColorYellow).Bold(true)
			}
			content += "\n" + style.Render(prefix+truncateQuery(query, innerWidth-2))
		}
	}
	return lipgloss.NewStyle().
		Width(width).
		Render(content)
}

func (d *RecentQueryDropdown) filteredItems() []string {
	filter := strings.ToLower(strings.TrimSpace(d.filter.Value()))
	if filter == "" {
		return d.items
	}
	matches := make([]string, 0, len(d.items))
	for _, query := range d.items {
		if strings.Contains(strings.ToLower(query), filter) {
			matches = append(matches, query)
		}
	}
	return matches
}

func truncateQuery(query string, width int) string {
	runes := []rune(query)
	if len(runes) <= width {
		return query
	}
	if width < 2 {
		return string(runes[:width])
	}
	return string(runes[:width-1]) + "…"
}
