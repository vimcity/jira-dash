package widgets

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// InlinePicker is a compact type-to-filter picker for embedding in modals (same UX as SelectorModal list).
type InlinePicker struct {
	textInput    *TextInput
	allChoices   []string
	filtered     []string
	cursor       int
	maxVisible   int
	placeholder  string
	loading      bool
	loadErr      error
	emptyMessage string
}

// NewInlinePicker creates an inline string picker with search and a short suggestion list.
func NewInlinePicker(placeholder string) *InlinePicker {
	if placeholder == "" {
		placeholder = "Type to search..."
	}
	ti := NewTextInput(SingleLine, placeholder)
	ti.SetWidth(50)
	return &InlinePicker{
		textInput:    ti,
		maxVisible:   4,
		placeholder:  placeholder,
		emptyMessage: "No matches",
	}
}

func (p *InlinePicker) SetWidth(width int) {
	p.textInput.SetWidth(width)
}

func (p *InlinePicker) SetChoices(choices []string) {
	p.allChoices = append([]string(nil), choices...)
	p.loading = false
	p.loadErr = nil
	p.cursor = 0
	p.filter()
}

func (p *InlinePicker) SetLoading(loading bool) {
	p.loading = loading
	if loading {
		p.loadErr = nil
	}
}

func (p *InlinePicker) SetError(err error) {
	p.loading = false
	p.loadErr = err
	p.allChoices = nil
	p.filtered = nil
}

func (p *InlinePicker) Reset() {
	p.textInput.Reset()
	p.allChoices = nil
	p.filtered = nil
	p.cursor = 0
	p.loading = false
	p.loadErr = nil
}

func (p *InlinePicker) Focus() tea.Cmd {
	return p.textInput.Focus()
}

func (p *InlinePicker) Blur() {
	p.textInput.Blur()
}

func (p *InlinePicker) Value() string {
	return strings.TrimSpace(p.textInput.Value())
}

func (p *InlinePicker) SetValue(value string) {
	p.textInput.SetValue(value)
	p.filter()
}

// AcceptSuggestion fills the input with the highlighted suggestion.
func (p *InlinePicker) AcceptSuggestion() {
	if len(p.filtered) == 0 || p.cursor >= len(p.filtered) {
		return
	}
	p.textInput.SetValue(p.filtered[p.cursor])
	p.filter()
}

// ResolvedChoice returns the canonical choice string if the input matches a suggestion or known choice.
func (p *InlinePicker) ResolvedChoice() (string, bool) {
	if len(p.filtered) > 0 && p.cursor < len(p.filtered) {
		typed := strings.ToLower(p.Value())
		highlighted := p.filtered[p.cursor]
		if typed == "" || strings.EqualFold(typed, highlighted) || strings.Contains(strings.ToLower(highlighted), typed) {
			return highlighted, true
		}
	}
	typed := p.Value()
	if typed == "" {
		return "", false
	}
	for _, choice := range p.allChoices {
		if strings.EqualFold(choice, typed) {
			return choice, true
		}
	}
	return "", false
}

func (p *InlinePicker) filter() {
	input := strings.ToLower(p.Value())
	if input == "" {
		p.filtered = append([]string(nil), p.allChoices...)
	} else {
		p.filtered = nil
		for _, choice := range p.allChoices {
			if strings.Contains(strings.ToLower(choice), input) {
				p.filtered = append(p.filtered, choice)
			}
		}
	}
	if p.cursor >= len(p.filtered) {
		p.cursor = 0
	}
}

func (p *InlinePicker) MoveUp() {
	if p.cursor > 0 {
		p.cursor--
	}
}

func (p *InlinePicker) MoveDown() {
	if p.cursor < len(p.filtered)-1 {
		p.cursor++
	}
}

// Update handles keys while the picker is focused.
func (p *InlinePicker) Update(msg tea.Msg) tea.Cmd {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		var cmd tea.Cmd
		p.textInput, cmd = p.textInput.Update(msg)
		p.filter()
		return cmd
	}

	switch keyMsg.String() {
	case "up", "shift+tab":
		p.MoveUp()
		return nil
	case "down":
		p.MoveDown()
		return nil
	case "tab":
		p.AcceptSuggestion()
		return nil
	default:
		var cmd tea.Cmd
		p.textInput, cmd = p.textInput.Update(msg)
		p.filter()
		return cmd
	}
}

// View renders the input and a compact suggestion list.
func (p *InlinePicker) View() string {
	var b strings.Builder
	b.WriteString(p.textInput.View())
	b.WriteString("\n")

	if p.loading {
		b.WriteString(styles.Subtle.Render("  Loading..."))
		return b.String()
	}
	if p.loadErr != nil {
		b.WriteString(styles.Error.Render(fmt.Sprintf("  %v", p.loadErr)))
		return b.String()
	}
	if len(p.allChoices) == 0 {
		b.WriteString(styles.Subtle.Render("  No options available"))
		return b.String()
	}

	if len(p.filtered) == 0 {
		b.WriteString(styles.Subtle.Render("  " + p.emptyMessage))
		return b.String()
	}

	visible := p.maxVisible
	if len(p.filtered) < visible {
		visible = len(p.filtered)
	}
	start := 0
	if len(p.filtered) > visible {
		start = p.cursor - visible/2
		if start < 0 {
			start = 0
		}
		if start+visible > len(p.filtered) {
			start = len(p.filtered) - visible
		}
	}

	for i := start; i < start+visible && i < len(p.filtered); i++ {
		choice := p.filtered[i]
		prefix := "  "
		style := lipgloss.NewStyle().Foreground(styles.ColorSubtext)
		if i == p.cursor {
			prefix = "▸ "
			style = lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true)
		}
		b.WriteString(style.Render(prefix + choice))
		b.WriteString("\n")
	}
	if len(p.filtered) > visible {
		b.WriteString(styles.Subtle.Render(fmt.Sprintf("  … %d more", len(p.filtered)-visible)))
	}
	return b.String()
}
