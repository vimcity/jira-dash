package issues

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

func (i *Issues) openHistoryDropdown(mode string) (tea.Model, tea.Cmd) {
	history := i.jqlHistory
	if mode == "filter" {
		history = i.searchHistory
	}
	items := history.GetRecentItems(100)
	if len(items) == 0 {
		return i, i.notification.Show("No recent queries", widgets.NotificationInfo)
	}
	queries := make([]string, 0, len(items))
	for index := len(items) - 1; index >= 0; index-- {
		queries = append(queries, items[index].Query)
	}
	i.historyDropdownMode = mode
	i.historyDropdown.Open(queries)
	if mode == "jql" {
		i.showJQLSuggestions = false
		i.jqlSuggestions = nil
	}
	return i, nil
}

// handleJQLModalInput processes keyboard input for JQL modal.
func (i *Issues) handleJQLModalInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		if i.showJQLSuggestions {
			i.showJQLSuggestions = false
			i.jqlSuggestions = nil
			return i, nil
		}
		i.showJQLModal = false
		i.jqlInput.Reset()
		i.jqlInputValue = ""
		i.jqlCursorPos = 0
		i.jqlHistory.Reset()
		return i, nil

	case "ctrl+x":
		i.showJQLModal = false
		i.jqlInput.Reset()
		i.jqlInputValue = ""
		i.jqlCursorPos = 0
		i.currentJQL = ""
		i.jqlHistory.Reset()
		if len(i.cachedStartupIssues) > 0 {
			i.issues = make([]api.Issue, len(i.cachedStartupIssues))
			copy(i.issues, i.cachedStartupIssues)
			i.applyFilters()
		}
		return i, i.notification.Show("Cleared JQL and closed modal", widgets.NotificationSuccess)

	case "ctrl+up":
		return i.openHistoryDropdown("jql")

	case "up":
		if i.showJQLSuggestions && len(i.jqlSuggestions) > 0 {
			i.jqlSuggestionIndex--
			if i.jqlSuggestionIndex < 0 {
				i.jqlSuggestionIndex = len(i.jqlSuggestions) - 1
			}
		}
		return i, nil

	case "down":
		if i.showJQLSuggestions && len(i.jqlSuggestions) > 0 {
			i.jqlSuggestionIndex++
			if i.jqlSuggestionIndex >= len(i.jqlSuggestions) {
				i.jqlSuggestionIndex = 0
			}
		}
		return i, nil

	case "tab":
		if i.showJQLSuggestions && len(i.jqlSuggestions) > 0 {
			i.acceptJQLSuggestion()
			i.updateJQLSuggestions()
			return i, nil
		}
		i.updateJQLSuggestions()
		return i, nil

	case "enter":
		if i.showJQLSuggestions && len(i.jqlSuggestions) > 0 {
			i.acceptJQLSuggestion()
			i.updateJQLSuggestions()
			return i, nil
		}
		if i.jqlInputValue == "" {
			return i, nil
		}
		i.jqlLoading = true
		i.currentJQL = i.jqlInputValue
		i.currentPage = 1
		i.isLoadingMore = false
		i.jqlHistory.SetValue(i.jqlInputValue)
		i.jqlHistory.HandleEnter()
		return i, i.searchIssuesJQL(i.jqlInputValue, 50)

	case "backspace":
	case "ctrl+u":
		i.jqlInput.Reset()
		i.jqlInput.Focus()
		i.jqlInputValue = ""
		i.jqlCursorPos = 0
		i.showJQLSuggestions = false
		i.jqlSuggestions = nil
		i.jqlHistory.Reset()
		return i, nil

	default:
		return i.updateJQLTextInput(msg)
	}
	return i.updateJQLTextInput(msg)
}

func (i *Issues) updateJQLTextInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	i.jqlHistory.Reset()
	var cmd tea.Cmd
	i.jqlInput, cmd = i.jqlInput.Update(msg)
	i.syncJQLInputState()
	i.updateJQLSuggestions()
	return i, cmd
}

func (i *Issues) syncJQLInputState() {
	i.jqlInputValue = strings.ReplaceAll(i.jqlInput.Value(), "\n", " ")
	if i.jqlInputValue != i.jqlInput.Value() {
		cursor := i.jqlInput.CursorOffset()
		i.jqlInput.SetValue(i.jqlInputValue)
		if cursor > len([]rune(i.jqlInputValue)) {
			cursor = len([]rune(i.jqlInputValue))
		}
		i.jqlInput.SetCursor(cursor)
	}
	i.jqlCursorPos = i.jqlInput.CursorOffset()
	if i.jqlCursorPos > len([]rune(i.jqlInputValue)) {
		i.jqlCursorPos = len([]rune(i.jqlInputValue))
	}
}

func isWordSeparator(r rune) bool {
	return r == ' ' || r == '\t' || r == '(' || r == ')' || r == '"' ||
		r == ',' || r == '&' || r == '|' || r == '=' || r == '~' ||
		r == '<' || r == '>' || r == '!'
}

func (i *Issues) getCurrentWordBounds() (int, int) {
	runes := []rune(i.jqlInputValue)
	start := i.jqlCursorPos
	for start > 0 && !isWordSeparator(runes[start-1]) {
		start--
	}
	end := i.jqlCursorPos
	for end < len(runes) && !isWordSeparator(runes[end]) {
		end++
	}
	return start, end
}

func (i *Issues) getCurrentWord() string {
	runes := []rune(i.jqlInputValue)
	start, _ := i.getCurrentWordBounds()
	if start < i.jqlCursorPos {
		return string(runes[start:i.jqlCursorPos])
	}
	return ""
}

func (i *Issues) getJQLContext() string {
	prefix := i.jqlInputValue[:i.jqlCursorPos]
	trimmed := strings.TrimSpace(prefix)
	if trimmed == "" {
		return "field"
	}
	if hasUnclosedQuote(prefix) {
		return "value"
	}

	start, _ := i.getCurrentWordBounds()
	beforeCurrent := strings.TrimSpace(i.jqlInputValue[:start])
	currentWord := strings.ToUpper(strings.TrimSpace(i.getCurrentWord()))

	switch {
	case expectsField(beforeCurrent):
		return "field"
	case expectsOperator(beforeCurrent):
		return "operator"
	case expectsValue(beforeCurrent):
		return "value"
	}

	if currentWord != "" {
		if isKeywordPrefix(currentWord) {
			return "keyword"
		}
		if isOperatorPrefix(currentWord) {
			return "operator"
		}
	}

	if hasTrailingWhitespace(prefix) {
		switch {
		case expectsField(trimmed):
			return "field"
		case expectsOperator(trimmed):
			return "operator"
		case expectsValue(trimmed):
			return "value"
		case looksLikeCompleteCondition(trimmed):
			return "keyword"
		}
	}

	if looksLikeCompleteCondition(trimmed) {
		return "keyword"
	}

	return "all"
}

func (i *Issues) updateJQLSuggestions() {
	currentWord := strings.ToLower(i.getCurrentWord())
	context := i.getJQLContext()

	var candidates []string
	switch context {
	case "field":
		candidates = append(candidates, jqlFields...)
	case "operator":
		candidates = append(candidates, jqlOperators...)
	case "value":
		candidates = append(candidates, jqlFunctions...)
		candidates = append(candidates, jqlCommonValues...)
	case "keyword":
		candidates = append(candidates, jqlKeywords...)
	default:
		candidates = append(candidates, jqlFields...)
		candidates = append(candidates, jqlFunctions...)
		candidates = append(candidates, jqlOperators...)
		candidates = append(candidates, jqlKeywords...)
	}

	prefixMatches := []string{}
	containsMatches := []string{}
	fuzzyMatches := []string{}
	for _, candidate := range candidates {
		switch rankJQLCandidate(currentWord, candidate) {
		case 0:
			prefixMatches = append(prefixMatches, candidate)
		case 1:
			containsMatches = append(containsMatches, candidate)
		case 2:
			fuzzyMatches = append(fuzzyMatches, candidate)
		}
	}

	i.jqlSuggestions = append(i.jqlSuggestions[:0], prefixMatches...)
	i.jqlSuggestions = append(i.jqlSuggestions, containsMatches...)
	i.jqlSuggestions = append(i.jqlSuggestions, fuzzyMatches...)
	if len(i.jqlSuggestions) > jqlSuggestionMaxLines {
		i.jqlSuggestions = i.jqlSuggestions[:jqlSuggestionMaxLines]
	}
	i.showJQLSuggestions = len(i.jqlSuggestions) > 0
	i.jqlSuggestionIndex = 0
}

func (i *Issues) acceptJQLSuggestion() {
	if !i.showJQLSuggestions || len(i.jqlSuggestions) == 0 {
		return
	}

	suggestion := i.jqlSuggestions[i.jqlSuggestionIndex]
	currentWord := i.getCurrentWord()
	if currentWord != "" {
		start, _ := i.getCurrentWordBounds()
		deleteCount := len([]rune(currentWord))
		runes := []rune(i.jqlInputValue)
		i.jqlInputValue = string(append(runes[:start], runes[i.jqlCursorPos:]...))
		i.jqlCursorPos -= deleteCount
	}

	runes := []rune(i.jqlInputValue)
	suggestionRunes := []rune(suggestion)
	newRunes := append(runes[:i.jqlCursorPos], append(suggestionRunes, runes[i.jqlCursorPos:]...)...)
	i.jqlInputValue = string(newRunes)
	i.jqlCursorPos += len(suggestionRunes)

	runes = []rune(i.jqlInputValue)
	if i.jqlCursorPos == len(runes) || runes[i.jqlCursorPos] != ' ' {
		newRunes = append(runes[:i.jqlCursorPos], append([]rune{' '}, runes[i.jqlCursorPos:]...)...)
		i.jqlInputValue = string(newRunes)
		i.jqlCursorPos++
	}

	i.jqlInput.SetValue(i.jqlInputValue)
	i.jqlInput.SetCursor(i.jqlCursorPos)
	i.showJQLSuggestions = false
	i.jqlSuggestions = nil
}

func hasTrailingWhitespace(s string) bool {
	return len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t')
}

func hasUnclosedQuote(s string) bool {
	return strings.Count(s, "\"")%2 == 1
}

func hasPhraseSuffix(s string, phrases []string) bool {
	upper := strings.ToUpper(strings.TrimSpace(s))
	for _, phrase := range phrases {
		if upper == phrase || strings.HasSuffix(upper, " "+phrase) || strings.HasSuffix(upper, "("+phrase) {
			return true
		}
	}
	return false
}

func expectsField(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || strings.HasSuffix(trimmed, "(") {
		return true
	}
	return hasPhraseSuffix(trimmed, []string{"AND", "OR", "NOT"})
}

func expectsOperator(s string) bool {
	trimmed := strings.TrimSpace(s)
	for _, field := range jqlFields {
		if hasPhraseSuffix(trimmed, []string{strings.ToUpper(field)}) {
			return true
		}
	}
	return false
}

func expectsValue(s string) bool {
	trimmed := strings.TrimSpace(s)
	upperOps := make([]string, 0, len(jqlOperators))
	for _, op := range jqlOperators {
		upperOps = append(upperOps, strings.ToUpper(op))
	}
	return hasPhraseSuffix(trimmed, upperOps)
}

func looksLikeCompleteCondition(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || expectsField(trimmed) || expectsOperator(trimmed) || expectsValue(trimmed) {
		return false
	}
	return strings.ContainsAny(trimmed, "=~<>") || strings.Contains(strings.ToUpper(trimmed), " IS ")
}

func isKeywordPrefix(s string) bool {
	normalized := normalizeJQLToken(s)
	for _, keyword := range jqlKeywords {
		if strings.HasPrefix(normalizeJQLToken(keyword), normalized) {
			return true
		}
	}
	return false
}

func isOperatorPrefix(s string) bool {
	normalized := normalizeJQLToken(s)
	for _, op := range jqlOperators {
		if strings.HasPrefix(normalizeJQLToken(op), normalized) {
			return true
		}
	}
	return false
}

func normalizeJQLToken(s string) string {
	replacer := strings.NewReplacer(" ", "", "\t", "", "\"", "", "(", "", ")", "", ",", "")
	return strings.ToLower(replacer.Replace(s))
}

func rankJQLCandidate(input string, candidate string) int {
	if input == "" {
		return 0
	}
	normalizedInput := normalizeJQLToken(input)
	normalizedCandidate := normalizeJQLToken(candidate)
	if strings.HasPrefix(normalizedCandidate, normalizedInput) {
		return 0
	}
	if strings.Contains(normalizedCandidate, normalizedInput) {
		return 1
	}
	if isSubsequence(normalizedInput, normalizedCandidate) {
		return 2
	}
	return -1
}

func isSubsequence(needle string, haystack string) bool {
	if needle == "" {
		return true
	}
	idx := 0
	for _, r := range haystack {
		if idx < len(needle) && byte(r) == needle[idx] {
			idx++
		}
	}
	return idx == len(needle)
}
