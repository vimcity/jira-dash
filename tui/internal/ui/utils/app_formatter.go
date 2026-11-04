package utils

import (
	"os"
	"regexp"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// JIRA_TUI_APP_BLOCKLIST contains optional app names that should not be treated as
// app identifiers. These values remain in summary text instead of being extracted.
// MaxAppTagsInTable is retained for detail views that cap displayed app tags.
const MaxAppTagsInTable = 2

var bracketTagPattern = regexp.MustCompile(`\[([^\]]+)\]`)

func loadAppNameBlocklist() map[string]bool {
	blocklist := make(map[string]bool)
	for _, value := range strings.Split(os.Getenv("JIRA_TUI_APP_BLOCKLIST"), ",") {
		value = strings.TrimSpace(strings.ToLower(value))
		if value != "" {
			blocklist[value] = true
		}
	}
	return blocklist
}

// AppColorMap manages consistent color assignments for app names
type AppColorMap struct {
	mu        sync.RWMutex
	appColors map[string]lipgloss.Color
	colorPool []lipgloss.Color
	nextIndex int
}

// NewAppColorMap creates a new app color mapper with a pool of distinct colors
func NewAppColorMap() *AppColorMap {
	// Use a mix of Catppuccin colors that are distinct and readable
	// Ordered by visual distinction for better readability
	colorPool := []lipgloss.Color{
		styles.ColorPeach,    // Orange/Peach
		styles.ColorTeal,     // Teal
		styles.ColorYellow,   // Yellow
		styles.ColorPink,     // Pink
		styles.ColorMauve,    // Purple
		styles.ColorGreen,    // Green
		styles.ColorRed,      // Red
		styles.ColorSapphire, // Sapphire blue
		styles.ColorMaroon,   // Maroon
	}

	return &AppColorMap{
		appColors: make(map[string]lipgloss.Color),
		colorPool: colorPool,
		nextIndex: 0,
	}
}

// GetAppName extracts the first [AppName] from a summary (deprecated, use GetAppNames)
// Returns (appName, cleanSummary, found)
func GetAppName(summary string) (string, string, bool) {
	appNames, cleanSummary := GetAppNames(summary)
	if len(appNames) > 0 {
		return appNames[0], cleanSummary, true
	}
	return "", summary, false
}

// GetAppNames extracts ALL [AppName] strings from a summary
// Blocklisted items are only shown if they're the only bracketed item.
// Returns (appNames, cleanSummary)
func GetAppNames(summary string) ([]string, string) {
	// Match all occurrences of [...]
	re := regexp.MustCompile(`\[([^\]]+)\]`)
	matches := re.FindAllStringSubmatch(summary, -1)

	var appNames []string
	var blocklisted []string
	blocklist := loadAppNameBlocklist()

	for _, match := range matches {
		if len(match) > 1 {
			appName := strings.TrimSpace(match[1])
			// Categorize by blocklist status
			if blocklist[strings.ToLower(appName)] {
				blocklisted = append(blocklisted, appName)
			} else {
				appNames = append(appNames, appName)
			}
		}
	}

	// If there are NO non-blocklisted items AND exactly ONE blocklisted item, show it
	if len(appNames) == 0 && len(blocklisted) == 1 {
		appNames = blocklisted
		blocklisted = nil
	}

	// Remove non-blocklisted bracketed items from summary to get clean text
	// If we're showing a blocklisted item, keep it in the summary
	cleanSummary := summary
	if len(blocklisted) == 0 || len(appNames) > 0 {
		// Remove all bracketed items
		cleanSummary = strings.TrimSpace(re.ReplaceAllString(summary, ""))
	} else {
		// Keep blocklisted items in summary, only remove others
		// This case shouldn't happen with current logic but kept for safety
		cleanSummary = strings.TrimSpace(re.ReplaceAllString(summary, ""))
	}

	return appNames, cleanSummary
}

// BuildAppTableLabel formats app names for compact display (at most MaxAppTagsInTable tags).
func BuildAppTableLabel(appNames []string) string {
	if len(appNames) == 0 {
		return ""
	}
	if len(appNames) <= MaxAppTagsInTable {
		return "[" + strings.Join(appNames, "] [") + "]"
	}
	shown := appNames[:MaxAppTagsInTable]
	return "[" + strings.Join(shown, "] [") + "] ..."
}

// FormatSummaryWithHighlightedBrackets renders a summary with [tag] segments styled like app labels.
// base is applied to plain text and inherited by tag styles so row highlight stays continuous.
func (acm *AppColorMap) FormatSummaryWithHighlightedBrackets(summary string, base lipgloss.Style) string {
	if summary == "" {
		return ""
	}
	matches := bracketTagPattern.FindAllStringSubmatchIndex(summary, -1)
	if len(matches) == 0 {
		return base.Render(summary)
	}

	var b strings.Builder
	last := 0
	for _, loc := range matches {
		if loc[0] > last {
			b.WriteString(base.Render(summary[last:loc[0]]))
		}
		name := strings.TrimSpace(summary[loc[2]:loc[3]])
		tagStyle := acm.GetAppNameStyle(name).Inherit(base)
		b.WriteString(tagStyle.Render("[" + name + "]"))
		last = loc[1]
	}
	if last < len(summary) {
		b.WriteString(base.Render(summary[last:]))
	}
	return b.String()
}

// FormatSummaryWithHighlightedBracketsAndMatches preserves app-tag styling and
// highlights each fuzzy-matched query term in the summary.
func (acm *AppColorMap) FormatSummaryWithHighlightedBracketsAndMatches(summary, query string, base lipgloss.Style) string {
	terms := strings.Fields(query)
	if summary == "" || len(terms) == 0 {
		return acm.FormatSummaryWithHighlightedBrackets(summary, base)
	}
	matchStyle := base.Copy().Background(styles.ColorYellow).Foreground(styles.ColorBase).Bold(true)
	matches := bracketTagPattern.FindAllStringSubmatchIndex(summary, -1)
	var b strings.Builder
	last := 0
	for _, loc := range matches {
		b.WriteString(renderFuzzyMatchText(summary[last:loc[0]], terms, base, matchStyle))
		name := strings.TrimSpace(summary[loc[2]:loc[3]])
		tagStyle := acm.GetAppNameStyle(name).Inherit(base)
		b.WriteString(renderFuzzyMatchText("["+name+"]", terms, tagStyle, matchStyle))
		last = loc[1]
	}
	b.WriteString(renderFuzzyMatchText(summary[last:], terms, base, matchStyle))
	return b.String()
}

func renderFuzzyMatchText(text string, terms []string, base, match lipgloss.Style) string {
	runes := []rune(text)
	highlight := make([]bool, len(runes))
	for _, term := range terms {
		pattern := []rune(asciiToLower(term))
		for start := 0; start < len(runes); start++ {
			if !isSearchWordRune(runes[start]) {
				continue
			}
			pos := start
			matched := make([]int, 0, len(pattern))
			for _, want := range pattern {
				for pos < len(runes) && asciiToLower(string(runes[pos])) != string(want) {
					if !isSearchWordRune(runes[pos]) {
						break
					}
					pos++
				}
				if pos == len(runes) || !isSearchWordRune(runes[pos]) {
					break
				}
				matched = append(matched, pos)
				pos++
			}
			if len(matched) == len(pattern) && len(pattern) > 0 {
				for _, idx := range matched {
					highlight[idx] = true
				}
				break
			}
		}
	}
	var b strings.Builder
	for idx, r := range runes {
		style := base
		if highlight[idx] {
			style = match
		}
		b.WriteString(style.Render(string(r)))
	}
	return b.String()
}

func isSearchWordRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

// GetColorForApp returns a consistent color for an app name
// Same app name always gets the same color
func (acm *AppColorMap) GetColorForApp(appName string) lipgloss.Color {
	appNameLower := strings.ToLower(strings.TrimSpace(appName))

	acm.mu.RLock()
	if color, exists := acm.appColors[appNameLower]; exists {
		acm.mu.RUnlock()
		return color
	}
	acm.mu.RUnlock()

	// Assign new color
	acm.mu.Lock()
	defer acm.mu.Unlock()

	// Check again in case another goroutine assigned it
	if color, exists := acm.appColors[appNameLower]; exists {
		return color
	}

	color := acm.colorPool[acm.nextIndex%len(acm.colorPool)]
	acm.appColors[appNameLower] = color
	acm.nextIndex++

	return color
}

// FormatAppName returns a styled app name string
func (acm *AppColorMap) FormatAppName(appName string) string {
	if appName == "" {
		return ""
	}
	return acm.GetAppNameStyle(appName).Render("[" + appName + "]")
}

// GetAppNameStyle returns the style used for an app name label.
func (acm *AppColorMap) GetAppNameStyle(appName string) lipgloss.Style {
	color := acm.GetColorForApp(appName)
	return lipgloss.NewStyle().
		Foreground(color).
		Bold(true)
}

// FormatSummaryWithApp returns the summary with app names formatted and separated
// Returns (formattedAppNames, cleanSummary)
func (acm *AppColorMap) FormatSummaryWithApp(summary string) (string, string) {
	appNames, cleanSummary := GetAppNames(summary)
	if len(appNames) == 0 {
		return "", summary
	}
	// Format all app names and join with space
	var formattedNames []string
	for _, appName := range appNames {
		formattedNames = append(formattedNames, acm.FormatAppName(appName))
	}
	return strings.Join(formattedNames, " "), cleanSummary
}

// FormatSummaryWithHighlightedBracketsGlobal is a convenience function using the global mapper.
func FormatSummaryWithHighlightedBracketsGlobal(summary string, base lipgloss.Style) string {
	return GetGlobalAppColorMap().FormatSummaryWithHighlightedBrackets(summary, base)
}

// FormatSummaryWithHighlightedBracketsAndMatchesGlobal uses the shared app color mapper.
func FormatSummaryWithHighlightedBracketsAndMatchesGlobal(summary, query string, base lipgloss.Style) string {
	return GetGlobalAppColorMap().FormatSummaryWithHighlightedBracketsAndMatches(summary, query, base)
}

// GetStyledAppLabel returns plain app label text plus a style suitable for table cells.
// When multiple app names exist, the first app determines the style and the label text
// contains all extracted app names.
func (acm *AppColorMap) GetStyledAppLabel(summary string) (string, lipgloss.Style, string) {
	appNames, cleanSummary := GetAppNames(summary)
	if len(appNames) == 0 {
		return "", lipgloss.NewStyle(), summary
	}

	label := BuildAppTableLabel(appNames)
	return label, acm.GetAppNameStyle(appNames[0]), cleanSummary
}

// Global app color mapper (singleton)
var globalAppColorMap *AppColorMap
var once sync.Once

// GetGlobalAppColorMap returns the singleton app color mapper
func GetGlobalAppColorMap() *AppColorMap {
	once.Do(func() {
		globalAppColorMap = NewAppColorMap()
	})
	return globalAppColorMap
}

// FormatAppNameGlobal is a convenience function using the global mapper
func FormatAppNameGlobal(appName string) string {
	return GetGlobalAppColorMap().FormatAppName(appName)
}

// FormatSummaryWithAppGlobal is a convenience function using the global mapper
func FormatSummaryWithAppGlobal(summary string) (string, string) {
	return GetGlobalAppColorMap().FormatSummaryWithApp(summary)
}

// GetStyledAppLabelGlobal is a convenience function using the global mapper.
func GetStyledAppLabelGlobal(summary string) (string, lipgloss.Style, string) {
	return GetGlobalAppColorMap().GetStyledAppLabel(summary)
}
