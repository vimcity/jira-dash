package issue_detail

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

var jiraMacroTagRe = regexp.MustCompile(`(?i)\{(?:color(?::[^}]*)?|quote|panel(?::[^}]*)?|status(?::[^}]*)?|column(?::[^}]*)?|section(?::[^}]*)?|info(?::[^}]*)?|warning(?::[^}]*)?|note(?::[^}]*)?)\}`)
var jiraCodeMacroTagRe = regexp.MustCompile(`(?i)\{(?:code(?::[^}]*)?|noformat)\}`)
var repeatedBlankLinesRe = regexp.MustCompile(`\n{3,}`)

// formatTimeAgo formats a time as a relative string ("2h ago", "3d ago", etc.)
func formatTimeAgo(t time.Time) string {
	now := time.Now()
	duration := now.Sub(t)

	if duration.Hours() < 1 {
		return fmt.Sprintf("%dm ago", int(duration.Minutes()))
	} else if duration.Hours() < 24 {
		return fmt.Sprintf("%dh ago", int(duration.Hours()))
	} else if duration.Hours() < 24*7 {
		return fmt.Sprintf("%dd ago", int(duration.Hours()/24))
	}
	return t.Format("Jan 2, 2006")
}

// contentMaxWidth returns the usable text width for a terminal column.
func contentMaxWidth(terminalWidth, padding int) int {
	width := terminalWidth - padding
	if width < 10 {
		return 10
	}
	return width
}

// normalizeJiraText cleans up whitespace and strips Jira wiki macro markers.
func normalizeJiraText(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	for _, r := range text {
		switch {
		case r == '\u00a0', r == '\u2007', r == '\u202f', r == '\u2009',
			r == '\u2002', r == '\u2003', r == '\u2004', r == '\u2005':
			b.WriteRune(' ')
		case r == '\ufeff', r == '\u200b', r == '\u200c', r == '\u200d', r == '\u00c2':
			continue
		default:
			b.WriteRune(r)
		}
	}
	text = b.String()
	text = strings.ReplaceAll(text, "Â ", " ")
	text = strings.ReplaceAll(text, "Â", "")
	text = jiraMacroTagRe.ReplaceAllString(text, "")
	return text
}

// wordWrap wraps plain text to fit within maxWidth terminal columns.
func wrapCodeLine(line string, maxWidth int) []string {
	if maxWidth <= 0 {
		return []string{line}
	}
	var wrapped []string
	var current strings.Builder
	width := 0
	for _, r := range line {
		runeWidth := runewidth.RuneWidth(r)
		if width+runeWidth > maxWidth && current.Len() > 0 {
			wrapped = append(wrapped, current.String())
			current.Reset()
			width = 0
		}
		current.WriteRune(r)
		width += runeWidth
	}
	if current.Len() > 0 || len(wrapped) == 0 {
		wrapped = append(wrapped, current.String())
	}
	return wrapped
}

func wordWrap(text string, maxWidth int) string {
	if maxWidth <= 0 {
		return text
	}

	var result []string
	var currentLine string

	for _, word := range strings.Fields(text) {
		// Hard-break words longer than maxWidth
		for runewidth.StringWidth(word) > maxWidth {
			if currentLine != "" {
				result = append(result, currentLine)
				currentLine = ""
			}
			// Break the word at maxWidth
			breakIdx := 0
			width := 0
			for i, r := range word {
				rw := runewidth.RuneWidth(r)
				if width+rw > maxWidth {
					breakIdx = i
					break
				}
				width += rw
			}
			if breakIdx == 0 {
				breakIdx = 1
			}
			result = append(result, word[:breakIdx])
			word = word[breakIdx:]
		}

		wordWidth := runewidth.StringWidth(word)
		lineWidth := runewidth.StringWidth(currentLine)
		sep := 0
		if currentLine != "" {
			sep = 1
		}
		if lineWidth+sep+wordWidth > maxWidth {
			if currentLine != "" {
				result = append(result, currentLine)
			}
			currentLine = word
		} else if currentLine == "" {
			currentLine = word
		} else {
			currentLine += " " + word
		}
	}
	if currentLine != "" {
		result = append(result, currentLine)
	}

	return strings.Join(result, "\n")
}

func wrapAndFormat(text, prefix, continuationPrefix string, maxWidth int) []string {
	if maxWidth <= 0 {
		return []string{prefix + applyInlineFormatting(text)}
	}

	wrapped := wordWrap(text, maxWidth)
	lines := strings.Split(wrapped, "\n")
	out := make([]string, 0, len(lines))
	for i, line := range lines {
		formatted := applyInlineFormatting(line)
		if i == 0 {
			out = append(out, prefix+formatted)
			continue
		}
		out = append(out, continuationPrefix+formatted)
	}
	return out
}

// renderFormattedText renders text with basic Jira/Markdown formatting
// Supports: newlines, bold, italic, code blocks, bullet lists, headings
func renderFormattedText(text string, maxWidth int) []string {
	text = normalizeJiraText(text)
	// Jira may place code macro markers beside their content. Normalize the
	// markers into line boundaries so opening and closing tags are both seen.
	text = inlineNoformatRe.ReplaceAllString(text, "`$1`")
	text = inlineCodeRe.ReplaceAllString(text, "`$1`")
	text = jiraCodeMacroTagRe.ReplaceAllString(text, "\n{code}\n")
	text = repeatedBlankLinesRe.ReplaceAllString(text, "\n\n")

	var result []string
	rawLines := strings.Split(text, "\n")

	codeStyle := lipgloss.NewStyle().Foreground(styles.ColorTeal).Background(styles.ColorMantle).Padding(0, 1)
	codeBlockBorderStyle := lipgloss.NewStyle().Foreground(styles.ColorTeal).Bold(true)
	headingStyle := lipgloss.NewStyle().Bold(true).Foreground(styles.ColorText)
	bulletStyle := lipgloss.NewStyle().Foreground(styles.ColorGreen)

	inCodeBlock := false
	for _, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "{code}" {
			inCodeBlock = !inCodeBlock
			continue
		}

		if inCodeBlock {
			codeWidth := maxWidth - 6
			if codeWidth < 1 {
				codeWidth = 1
			}
			for _, displayLine := range wrapCodeLine(line, codeWidth) {
				codeLine := codeBlockBorderStyle.Render("  │ ") + codeStyle.Render(displayLine)
				result = append(result, codeLine)
			}
			continue
		}

		if trimmed == "" {
			result = append(result, "")
			continue
		}

		if (strings.HasPrefix(trimmed, "h1.") || strings.HasPrefix(trimmed, "h2.") ||
			strings.HasPrefix(trimmed, "h3.") || strings.HasPrefix(trimmed, "h4.") ||
			strings.HasPrefix(trimmed, "h5.") || strings.HasPrefix(trimmed, "h6.")) && len(trimmed) > 3 {
			heading := strings.TrimSpace(trimmed[3:])
			result = append(result, headingStyle.Render("  "+heading))
			continue
		}

		if heading, ok := extractStandaloneStrongLine(trimmed); ok {
			result = append(result, headingStyle.Render("  "+heading))
			continue
		}

		if strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, "# ") {
			heading := strings.TrimLeft(trimmed, "#")
			heading = strings.TrimSpace(heading)
			if heading != "" {
				result = append(result, headingStyle.Render("  "+heading))
				continue
			}
		}

		if level, bulletChar, itemText, ok := parseListLine(trimmed); ok {
			indent := strings.Repeat("  ", level-1)
			bullet := bulletStyle.Render(indent + "  " + bulletChar + " ")
			bulletWidth := lipgloss.Width(bullet)
			contentWidth := maxWidth - bulletWidth
			if contentWidth < 1 {
				contentWidth = 1
			}
			continuationPrefix := strings.Repeat(" ", bulletWidth)
			result = append(result, wrapAndFormat(itemText, bullet, continuationPrefix, contentWidth)...)
			continue
		}

		isDashes := strings.HasPrefix(trimmed, "----") && (len(trimmed) == 4 || trimmed[4] == '-')
		isAsterisks := strings.HasPrefix(trimmed, "***") && (len(trimmed) == 3 || (len(trimmed) > 3 && trimmed[3] != ' '))
		if isDashes || (isAsterisks && !strings.Contains(trimmed, " ")) {
			ruleWidth := maxWidth - 4
			if ruleWidth < 1 {
				ruleWidth = 1
			}
			rule := lipgloss.NewStyle().Foreground(styles.ColorSubtext).Render("  " + strings.Repeat("─", ruleWidth))
			result = append(result, rule)
			continue
		}

		prefix := "  "
		prefixWidth := lipgloss.Width(prefix)
		contentWidth := maxWidth - prefixWidth
		if contentWidth < 1 {
			contentWidth = 1
		}
		result = append(result, wrapAndFormat(trimmed, prefix, prefix, contentWidth)...)
	}

	return result
}

var inlineNoformatRe = regexp.MustCompile(`\{noformat\}(.*?)\{noformat\}`)
var inlineCodeRe = regexp.MustCompile(`\{code\}(.*?)\{code\}`)

// applyInlineFormatting applies Jira/Markdown inline formatting
// Supports: *bold*, _italic_, {{monospace}}, `code`
func applyInlineFormatting(text string) string {
	// Convert inline {noformat}content{noformat} and {code}content{code} to backtick code
	text = inlineNoformatRe.ReplaceAllString(text, "`$1`")
	text = inlineCodeRe.ReplaceAllString(text, "`$1`")
	// Strip any orphaned markers that remain
	text = strings.ReplaceAll(text, "{noformat}", "")
	text = strings.ReplaceAll(text, "{code}", "")
	text = strings.ReplaceAll(text, "{*}", "**")
	text = jiraBoldToMarkdown(text)
	text = strings.ReplaceAll(text, "{{", "`")
	text = strings.ReplaceAll(text, "}}", "`")
	text = jiraUnderlineToBold(text)

	result := strings.Builder{}
	i := 0

	boldStyle := lipgloss.NewStyle().Bold(true).Foreground(styles.ColorText)
	codeStyle := lipgloss.NewStyle().Foreground(styles.ColorMauve).Background(styles.ColorMantle).Padding(0, 1)
	urlStyle := lipgloss.NewStyle().Foreground(styles.ColorBlue).Underline(true)

	for i < len(text) {
		if isURLStart(text[i:]) {
			url := extractURL(text[i:])
			if url != "" {
				result.WriteString(urlStyle.Render(url))
				i += len(url)
				continue
			}
		}

		if i < len(text)-3 && text[i:i+2] == "**" {
			end := strings.Index(text[i+2:], "**")
			if end != -1 {
				boldText := text[i+2 : i+2+end]
				result.WriteString(boldStyle.Render(boldText))
				i = i + 2 + end + 2
				continue
			}
		}

		if text[i] == '`' {
			end := strings.Index(text[i+1:], "`")
			if end != -1 {
				codeText := text[i+1 : i+1+end]
				result.WriteString(codeStyle.Render(codeText))
				i = i + 1 + end + 1
				continue
			}
		}

		result.WriteByte(text[i])
		i++
	}

	return result.String()
}

func jiraBoldToMarkdown(text string) string {
	var result strings.Builder
	i := 0
	for i < len(text) {
		if text[i] == '*' {
			if i > 0 && text[i-1] == '*' {
				result.WriteByte(text[i])
				i++
				continue
			}
			if i+1 < len(text) && text[i+1] == '*' {
				result.WriteString("**")
				i += 2
				continue
			}

			end := strings.IndexByte(text[i+1:], '*')
			if end != -1 {
				inner := text[i+1 : i+1+end]
				if inner != "" && !strings.Contains(inner, "*") {
					result.WriteString("**")
					result.WriteString(inner)
					result.WriteString("**")
					i = i + 1 + end + 1
					continue
				}
			}
		}
		result.WriteByte(text[i])
		i++
	}
	return result.String()
}

// jiraUnderlineToBold converts Jira underline syntax (+text+) to **text** (bold).
func jiraUnderlineToBold(text string) string {
	var result strings.Builder
	i := 0
	for i < len(text) {
		if text[i] == '+' {
			end := strings.IndexByte(text[i+1:], '+')
			if end != -1 && end > 0 {
				inner := text[i+1 : i+1+end]
				if inner != "" && !strings.ContainsAny(inner, "\n") {
					result.WriteString("**")
					result.WriteString(inner)
					result.WriteString("**")
					i = i + 1 + end + 1
					continue
				}
			}
		}
		result.WriteByte(text[i])
		i++
	}
	return result.String()
}

// isURLStart checks if the text starts with a URL protocol
func isURLStart(text string) bool {
	return strings.HasPrefix(text, "http://") ||
		strings.HasPrefix(text, "https://") ||
		strings.HasPrefix(text, "ftp://") ||
		strings.HasPrefix(text, "[")
}

// extractURL extracts a URL from the text
func extractURL(text string) string {
	if strings.HasPrefix(text, "[") {
		if idx := strings.Index(text, "]("); idx != -1 {
			if endIdx := strings.Index(text[idx+2:], ")"); endIdx != -1 {
				return text[idx+2 : idx+2+endIdx]
			}
		}
	}

	protocols := []string{"https://", "http://", "ftp://"}
	for _, protocol := range protocols {
		if strings.HasPrefix(text, protocol) {
			url := text
			for i, ch := range text {
				if i > 0 && (ch == ' ' || ch == '\n' || ch == ',' || ch == ')' || ch == ']' || ch == '>') {
					url = text[:i]
					break
				}
			}
			return url
		}
	}

	return ""
}

func extractStandaloneStrongLine(line string) (string, bool) {
	normalized := strings.TrimSpace(strings.ReplaceAll(line, "{*}", "**"))
	normalized = jiraBoldToMarkdown(normalized)
	if !strings.HasPrefix(normalized, "**") {
		return "", false
	}
	end := strings.Index(normalized[2:], "**")
	if end == -1 {
		return "", false
	}
	end += 2
	content := strings.TrimSpace(normalized[2:end])
	tail := strings.TrimSpace(normalized[end+2:])
	if content == "" {
		return "", false
	}
	if tail == "" {
		return content, true
	}
	if tail == ":" {
		return content + ":", true
	}
	return "", false
}

func parseListLine(line string) (level int, bulletChar string, itemText string, ok bool) {
	if line == "" {
		return 0, "", "", false
	}

	marker := line[0]
	if marker != '*' && marker != '#' && marker != '-' {
		return 0, "", "", false
	}

	count := 0
	for count < len(line) && line[count] == marker {
		count++
	}
	if count >= len(line) || line[count] != ' ' {
		return 0, "", "", false
	}

	level = count
	itemText = strings.TrimSpace(line[count+1:])
	if itemText == "" {
		return 0, "", "", false
	}

	switch marker {
	case '#':
		if level == 1 {
			bulletChar = "▸"
		} else {
			bulletChar = "▪"
		}
	default:
		if level == 1 {
			bulletChar = "•"
		} else {
			bulletChar = "▪"
		}
	}

	return level, bulletChar, itemText, true
}
