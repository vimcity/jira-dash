package widgets

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const (
	maxHistoryItems = 100 // Maximum number of history items to keep
	historyFilename = ".jira-tui-history.json"
)

// SearchHistory manages search query history with navigation
type SearchHistory struct {
	items        []HistoryItem
	currentIndex int    // -1 means no history navigation, 0+ means navigating history
	tempInput    string // Temporary storage for current input when navigating
	historyFile  string
}

// HistoryItem represents a single history entry
type HistoryItem struct {
	Query     string    `json:"query"`
	Timestamp time.Time `json:"timestamp"`
	Context   string    `json:"context"` // e.g., "issues-summary", "issues-status"
}

// historyData is the structure saved to disk
type historyData struct {
	Items []HistoryItem `json:"items"`
}

// NewSearchHistory creates a new search history manager
func NewSearchHistory() *SearchHistory {
	h := &SearchHistory{
		items:        []HistoryItem{},
		currentIndex: -1,
		tempInput:    "",
	}

	// Get history file path (in user's home directory)
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "/tmp"
	}
	h.historyFile = filepath.Join(homeDir, historyFilename)

	// Load history from disk
	h.loadFromDisk()

	return h
}

// AddItem adds a new search query to history
func (h *SearchHistory) AddItem(query string, context string) {
	if query == "" {
		return
	}

	// Don't add if it's the same as the most recent item
	if len(h.items) > 0 && h.items[len(h.items)-1].Query == query {
		return
	}

	item := HistoryItem{
		Query:     query,
		Timestamp: time.Now(),
		Context:   context,
	}

	h.items = append(h.items, item)

	// Limit history size
	if len(h.items) > maxHistoryItems {
		h.items = h.items[len(h.items)-maxHistoryItems:]
	}

	// Reset navigation state
	h.currentIndex = -1
	h.tempInput = ""

	// Save to disk
	h.saveToDisk()
}

// NavigateUp moves to the previous (older) history item
// Returns the history item query or empty string if at start
func (h *SearchHistory) NavigateUp(currentInput string) string {
	if len(h.items) == 0 {
		return ""
	}

	// First time navigating up - save current input
	if h.currentIndex == -1 {
		h.tempInput = currentInput
		h.currentIndex = len(h.items) - 1
		return h.items[h.currentIndex].Query
	}

	// Already navigating - go to previous (older) item
	if h.currentIndex > 0 {
		h.currentIndex--
		return h.items[h.currentIndex].Query
	}

	// At the oldest item, stay there
	return h.items[h.currentIndex].Query
}

// NavigateUpContext moves to older history item within context.
func (h *SearchHistory) NavigateUpContext(currentInput string, context string) string {
	items := h.GetFilteredItems(context)
	if len(items) == 0 {
		return ""
	}
	if h.currentIndex == -1 {
		h.tempInput = currentInput
		h.currentIndex = len(items) - 1
		return items[h.currentIndex].Query
	}
	if h.currentIndex > 0 {
		h.currentIndex--
	}
	return items[h.currentIndex].Query
}

// NavigateDown moves to the next (newer) history item
// Returns the history item query or original input if at end
func (h *SearchHistory) NavigateDown() string {
	if h.currentIndex == -1 {
		// Not navigating history
		return ""
	}

	// Move to next (newer) item
	if h.currentIndex < len(h.items)-1 {
		h.currentIndex++
		return h.items[h.currentIndex].Query
	}

	// At the end, return to original input
	h.currentIndex = -1
	return h.tempInput
}

// NavigateDownContext moves to newer history item within context.
func (h *SearchHistory) NavigateDownContext(context string) string {
	items := h.GetFilteredItems(context)
	if h.currentIndex == -1 {
		return ""
	}
	if h.currentIndex < len(items)-1 {
		h.currentIndex++
		return items[h.currentIndex].Query
	}
	h.currentIndex = -1
	return h.tempInput
}

// ResetNavigation resets the navigation state
func (h *SearchHistory) ResetNavigation() {
	h.currentIndex = -1
	h.tempInput = ""
}

// IsNavigating returns true if currently navigating history
func (h *SearchHistory) IsNavigating() bool {
	return h.currentIndex != -1
}

// GetFilteredItems returns history items matching a context
func (h *SearchHistory) GetFilteredItems(context string) []HistoryItem {
	if context == "" {
		return h.items
	}

	filtered := []HistoryItem{}
	for _, item := range h.items {
		if item.Context == context {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// GetRecentItems returns the N most recent history items
func (h *SearchHistory) GetRecentItems(n int) []HistoryItem {
	if n <= 0 {
		return []HistoryItem{}
	}

	if n > len(h.items) {
		n = len(h.items)
	}

	return h.items[len(h.items)-n:]
}

// GetRecentItemsByContext returns N most recent items for context.
func (h *SearchHistory) GetRecentItemsByContext(context string, n int) []HistoryItem {
	items := h.GetFilteredItems(context)
	if n <= 0 || len(items) == 0 {
		return []HistoryItem{}
	}
	if n > len(items) {
		n = len(items)
	}
	return items[len(items)-n:]
}

// Clear removes all history items
func (h *SearchHistory) Clear() {
	h.items = []HistoryItem{}
	h.currentIndex = -1
	h.tempInput = ""
	h.saveToDisk()
}

// saveToDisk saves history to JSON file
func (h *SearchHistory) saveToDisk() {
	data := historyData{
		Items: h.items,
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return
	}

	os.WriteFile(h.historyFile, jsonData, 0644)
}

// loadFromDisk loads history from JSON file
func (h *SearchHistory) loadFromDisk() {
	data, err := os.ReadFile(h.historyFile)
	if err != nil {
		// File doesn't exist or can't be read - that's ok
		return
	}

	var histData historyData
	err = json.Unmarshal(data, &histData)
	if err != nil {
		// Invalid JSON - clear file and start fresh
		return
	}

	h.items = histData.Items
}

// GetStats returns statistics about the history
func (h *SearchHistory) GetStats() HistoryStats {
	contextCounts := make(map[string]int)
	for _, item := range h.items {
		contextCounts[item.Context]++
	}

	return HistoryStats{
		TotalItems:    len(h.items),
		ContextCounts: contextCounts,
	}
}

// HistoryStats contains statistics about search history
type HistoryStats struct {
	TotalItems    int
	ContextCounts map[string]int
}

// SearchHistoryInput manages input with search history navigation
type SearchHistoryInput struct {
	value    string
	history  *SearchHistory
	context  string
	maxItems int
}

// NewSearchHistoryInput creates a new input manager with history
func NewSearchHistoryInput(context string) *SearchHistoryInput {
	return &SearchHistoryInput{
		value:    "",
		history:  NewSearchHistory(),
		context:  context,
		maxItems: maxHistoryItems,
	}
}

// SetValue sets the current input value
func (s *SearchHistoryInput) SetValue(value string) {
	s.value = value
}

// GetValue returns the current input value
func (s *SearchHistoryInput) GetValue() string {
	return s.value
}

// HandleUp handles up arrow key press (navigate to older history)
func (s *SearchHistoryInput) HandleUp() {
	historyValue := s.history.NavigateUpContext(s.value, s.context)
	if historyValue != "" {
		s.value = historyValue
	}
}

// HandleDown handles down arrow key press (navigate to newer history)
func (s *SearchHistoryInput) HandleDown() {
	historyValue := s.history.NavigateDownContext(s.context)
	if historyValue != "" || !s.history.IsNavigating() {
		s.value = historyValue
	}
}

// HandleChar handles a regular character input
func (s *SearchHistoryInput) HandleChar(ch string) {
	s.history.ResetNavigation()
	s.value += ch
}

// HandleBackspace handles backspace key press
func (s *SearchHistoryInput) HandleBackspace() {
	s.history.ResetNavigation()
	if len(s.value) > 0 {
		s.value = s.value[:len(s.value)-1]
	}
}

// HandleEnter handles enter key press (commit to history)
func (s *SearchHistoryInput) HandleEnter() {
	if s.value != "" {
		s.history.AddItem(s.value, s.context)
		s.trimContextItems()
	}
}

// Reset resets the input to empty state
func (s *SearchHistoryInput) Reset() {
	s.value = ""
	s.history.ResetNavigation()
}

// IsNavigatingHistory returns true if currently navigating history
func (s *SearchHistoryInput) IsNavigatingHistory() bool {
	return s.history.IsNavigating()
}

// GetHistory returns the underlying history manager
func (s *SearchHistoryInput) GetHistory() *SearchHistory {
	return s.history
}

// GetRecentItems returns recent items for input context.
func (s *SearchHistoryInput) GetRecentItems(n int) []HistoryItem {
	return s.history.GetRecentItemsByContext(s.context, n)
}

// SetMaxItems limits number of stored items for this context.
func (s *SearchHistoryInput) SetMaxItems(n int) {
	if n <= 0 {
		n = 1
	}
	s.maxItems = n
	s.trimContextItems()
}

func (s *SearchHistoryInput) trimContextItems() {
	if s.maxItems <= 0 {
		return
	}
	items := s.history.items
	indices := make([]int, 0)
	for idx, item := range items {
		if item.Context == s.context {
			indices = append(indices, idx)
		}
	}
	if len(indices) <= s.maxItems {
		return
	}
	removeCount := len(indices) - s.maxItems
	remove := make(map[int]struct{}, removeCount)
	for _, idx := range indices[:removeCount] {
		remove[idx] = struct{}{}
	}
	filtered := make([]HistoryItem, 0, len(items)-removeCount)
	for idx, item := range items {
		if _, drop := remove[idx]; drop {
			continue
		}
		filtered = append(filtered, item)
	}
	s.history.items = filtered
	s.history.ResetNavigation()
	s.history.saveToDisk()
}
