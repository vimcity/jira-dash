package issue_detail

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

const (
	fieldsListVisible  = 10
	fieldsOptionWindow = 8
	fieldsBadgeColumn  = 12
)

func (d *IssueDetail) renderEditableFields() string {
	modalWidth := min(max(d.width-6, 70), 112)
	inner := modalWidth - 6 // border + padding

	if d.fieldsLoading {
		return widgets.RenderModal(widgets.ModalConfig{
			Title:   "Edit fields",
			Content: d.spinner.View() + " " + styles.Subtle.Render("Loading Jira field metadata…"),
			Width:   modalWidth,
		})
	}
	if d.fieldEditing && d.selectedField != nil {
		return d.renderFieldEditor(modalWidth, inner)
	}
	return d.renderFieldList(modalWidth, inner)
}

func (d *IssueDetail) renderFieldList(modalWidth, inner int) string {
	visible := d.matchingEditableFields()

	var b strings.Builder
	b.WriteString(searchLine(d.fieldSearch, inner))
	b.WriteString("\n")
	b.WriteString(dimDivider(inner))
	b.WriteString("\n")

	if len(visible) == 0 {
		b.WriteString(styles.Subtle.Render("No matching editable fields"))
	} else {
		// Names take ~40% of the row; values are usually the longer text and
		// get whatever is left.
		avail := inner - 2 - fieldsBadgeColumn - 4
		nameColumn := max(18, avail*2/5)
		valueColumn := avail - nameColumn
		start := max(0, d.fieldsCursor-fieldsListVisible/2)
		end := min(len(visible), start+fieldsListVisible)
		if end-start < fieldsListVisible {
			start = max(0, end-fieldsListVisible)
		}
		for i := start; i < end; i++ {
			b.WriteString(fieldListRow(visible[i], i == d.fieldsCursor, nameColumn, valueColumn, inner))
			b.WriteString("\n")
		}
		if start > 0 {
			b.WriteString(styles.Subtle.Render(fmt.Sprintf("  ▲ %d more above", start)))
			b.WriteString("\n")
		}
		if end < len(visible) {
			b.WriteString(styles.Subtle.Render(fmt.Sprintf("  ▼ %d more below", len(visible)-end)))
			b.WriteString("\n")
		}
		b.WriteString("\n")
		b.WriteString(styles.Subtle.Render(fmt.Sprintf("%d of %d fields", len(visible), len(d.editableFields))))
	}

	footer := widgets.RenderModalHints([]widgets.ModalHint{
		{Key: "type", Description: "filter"},
		{Key: "↑↓", Description: "move"},
		{Key: "⏎", Description: "edit"},
		{Key: "esc", Description: "close"},
	})
	return widgets.RenderModal(widgets.ModalConfig{
		Title:   "Edit fields",
		Content: b.String() + "\n\n" + footer,
		Width:   modalWidth,
	})
}

func (d *IssueDetail) renderFieldEditor(modalWidth, inner int) string {
	field := d.selectedField

	meta := fieldTypeBadge(*field)
	if field.Required {
		meta += " " + lipgloss.NewStyle().Foreground(styles.ColorRed).Bold(true).Render("*")
	}
	if current := fieldCurrentLabel(*field); current != "" {
		meta += "  " + styles.Subtle.Render("current: "+truncateFieldText(current, 32))
	}

	var b strings.Builder
	b.WriteString(meta)
	b.WriteString("\n\n")

	if len(field.AllowedValues) > 0 {
		start := max(0, d.fieldOptionCursor-fieldsOptionWindow/2)
		end := min(len(field.AllowedValues), start+fieldsOptionWindow)
		if end-start < fieldsOptionWindow {
			start = max(0, end-fieldsOptionWindow)
		}
		if start > 0 {
			b.WriteString(styles.Subtle.Render(fmt.Sprintf("  ▲ %d more above", start)))
			b.WriteString("\n")
		}
		for i := start; i < end; i++ {
			b.WriteString(d.fieldOptionRow(*field, i))
			b.WriteString("\n")
		}
		if end < len(field.AllowedValues) {
			b.WriteString(styles.Subtle.Render(fmt.Sprintf("  ▼ %d more below", len(field.AllowedValues)-end)))
			b.WriteString("\n")
		}
	} else {
		d.fieldInput.SetWidth(inner - 2)
		b.WriteString(d.fieldInput.View())
	}

	hints := []widgets.ModalHint{
		{Key: "↑↓", Description: "move"},
		{Key: "⏎", Description: "save"},
		{Key: "esc", Description: "back"},
	}
	if field.Type == "array" {
		hints = append(hints[:1], append([]widgets.ModalHint{{Key: "space", Description: "toggle"}}, hints[1:]...)...)
	}
	footer := widgets.RenderModalHints(hints)
	return widgets.RenderModal(widgets.ModalConfig{
		Title:   "Edit " + field.Name,
		Content: b.String() + "\n\n" + footer,
		Width:   modalWidth,
	})
}

func fieldListRow(field api.EditableField, selected bool, nameColumn, valueColumn, inner int) string {
	marker := "  "
	nameStyle := lipgloss.NewStyle().Foreground(styles.ColorText)
	if selected {
		marker = lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true).Render("▸ ")
		nameStyle = nameStyle.Bold(true).Foreground(styles.ColorBlue)
	}

	name := padRight(nameStyle.Render(truncateFieldText(field.Name, nameColumn)), 2+nameColumn)
	value := fieldCurrentLabel(field)
	valueText := ""
	if value != "" {
		valueText = styles.Subtle.Render(truncateFieldText(value, valueColumn))
	}
	valueCell := padRight(valueText, 2+valueColumn)
	badge := padLeft(fieldTypeBadge(field), fieldsBadgeColumn)

	row := marker + name + valueCell + badge
	if selected {
		row = lipgloss.NewStyle().Background(styles.ColorHighlight).Render(padRight(row, inner))
	}
	return row
}

func (d *IssueDetail) fieldOptionRow(field api.EditableField, index int) string {
	option := field.AllowedValues[index]
	label := option.Value
	if label == "" {
		label = option.Name
	}

	marker := "  "
	labelStyle := lipgloss.NewStyle().Foreground(styles.ColorText)
	if index == d.fieldOptionCursor {
		marker = lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true).Render("▸ ")
		labelStyle = labelStyle.Bold(true).Foreground(styles.ColorBlue)
	}

	prefix := ""
	if field.Type == "array" {
		if d.fieldSelectedOptions[option.ID] {
			prefix = lipgloss.NewStyle().Foreground(styles.ColorGreen).Render("[✓] ")
		} else {
			prefix = styles.Subtle.Render("[ ] ")
		}
	}
	return marker + prefix + labelStyle.Render(truncateFieldText(label, 50))
}

func searchLine(query string, inner int) string {
	prompt := lipgloss.NewStyle().Foreground(styles.ColorYellow).Bold(true).Render("❯ ")
	text := lipgloss.NewStyle().Foreground(styles.ColorText).Render(query)
	cursor := lipgloss.NewStyle().Foreground(styles.ColorYellow).Render("▏")
	line := prompt + text + cursor
	return lipgloss.NewStyle().Width(inner).Render(line)
}

func dimDivider(inner int) string {
	return lipgloss.NewStyle().Foreground(styles.ColorHighlight).Render(strings.Repeat("─", inner))
}

func fieldTypeBadge(field api.EditableField) string {
	label, color := fieldTypeStyle(field)
	return lipgloss.NewStyle().Foreground(color).Render("[" + label + "]")
}

func fieldTypeStyle(field api.EditableField) (string, lipgloss.Color) {
	switch {
	case field.Type == "user" || field.Items == "user":
		return "user", styles.ColorMauve
	case field.Type == "array":
		return "multi", styles.ColorPink
	case len(field.AllowedValues) > 0:
		return "select", styles.ColorTeal
	case field.Type == "number":
		return "number", styles.ColorYellow
	case field.Type == "date" || field.Type == "datetime":
		return field.Type, styles.ColorSapphire
	default:
		return "text", styles.ColorBlue
	}
}

func truncateFieldText(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return string([]rune(s)[:max-1]) + "…"
}

func padRight(s string, width int) string {
	gap := width - lipgloss.Width(s)
	if gap <= 0 {
		return s
	}
	return s + strings.Repeat(" ", gap)
}

func padLeft(s string, width int) string {
	gap := width - lipgloss.Width(s)
	if gap <= 0 {
		return s
	}
	return strings.Repeat(" ", gap) + s
}
