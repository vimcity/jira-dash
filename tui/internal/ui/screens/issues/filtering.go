package issues

import (
	"sort"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/utils"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

// applyFilters filters the issues list based on active filter criteria
// and updates the issueTable with filtered results
func (i *Issues) applyFilters() {
	i.filtered = []api.Issue{}

	for _, issue := range i.issues {
		// The default issues view omits subtasks, but an explicit JQL query must
		// display every issue returned by Jira. Otherwise the success count can
		// disagree with the table (for example, a subtask-only query reports
		// matches while the table says no issues were found).
		if i.currentJQL == "" && !issue.IssueType.ShowInIssueTable() {
			continue
		}

		// Apply summary filter. Terms are matched independently; partial matches
		// remain visible, with issues matching more terms ranked first.
		if i.filterValue != "" && utils.FuzzyMatchScore(issue.Summary, issue.Key, i.filterValue) < 0 {
			continue
		}

		// Apply status filter (fuzzy match)
		if i.statusFilter != "" {
			if !utils.FuzzyMatch(issue.Status.Name, i.statusFilter) {
				continue
			}
		}

		// Apply issue type filter (fuzzy match on type name: Bug, Story, Spike, etc.)
		if i.issueTypeFilter != "" {
			if !utils.FuzzyMatch(issue.IssueType.Name, i.issueTypeFilter) {
				continue
			}
		}

		// Apply assignee filter (fuzzy match or "unassigned")
		if i.assigneeFilter != "" {
			if issue.Assignee == nil {
				// Only match if filter is "unassigned"
				if !utils.FuzzyMatch("unassigned", i.assigneeFilter) {
					continue
				}
			} else {
				// Try multiple matching strategies:
				// 1. Fuzzy match on full display name
				// 2. Fuzzy match on each word in the name
				// 3. Contains match (case insensitive)
				matched := false

				displayName := issue.Assignee.DisplayName

				// Strategy 1: Fuzzy match on full name
				if utils.FuzzyMatch(displayName, i.assigneeFilter) {
					matched = true
				}

				// Strategy 2: Match against individual words (split by space and comma)
				if !matched {
					// Replace commas with spaces and split
					words := splitByDelimiters(displayName, ", ")
					for _, word := range words {
						if utils.FuzzyMatch(word, i.assigneeFilter) {
							matched = true
							break
						}
					}
				}

				// Strategy 3: Simple contains check
				if !matched && utils.ContainsIgnoreCase(displayName, i.assigneeFilter) {
					matched = true
				}

				if !matched {
					continue
				}
			}
		}

		// Apply reporter filter (fuzzy match on reporter display name, similar to assignee)
		if i.reporterFilter != "" {
			// Reporter should always be present in Jira, but check for empty/missing
			// (Reporter is User not *User, so it can't be nil, but could be empty struct)
			matched := false

			// Get reporter display name - check if it's empty
			displayName := issue.Reporter.DisplayName
			if displayName == "" {
				// Reporter has no display name - skip this issue
				continue
			}

			// Strategy 1: Fuzzy match on full name
			if utils.FuzzyMatch(displayName, i.reporterFilter) {
				matched = true
			}

			// Strategy 2: Match against individual words (split by space and comma)
			if !matched {
				words := splitByDelimiters(displayName, ", ")
				for _, word := range words {
					if utils.FuzzyMatch(word, i.reporterFilter) {
						matched = true
						break
					}
				}
			}

			// Strategy 3: Simple contains check
			if !matched && utils.ContainsIgnoreCase(displayName, i.reporterFilter) {
				matched = true
			}

			if !matched {
				continue
			}
		}

		// Apply labels filter (fuzzy match any label in the issue)
		if i.labelsFilter != "" {
			matched := false
			for _, label := range issue.Labels {
				if utils.FuzzyMatch(label, i.labelsFilter) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}

		i.filtered = append(i.filtered, issue)
	}

	// Keep the user's table sort when filtering or loading additional pages.
	if i.sortColumn != widgets.ColUpdated || !i.sortDesc {
		widgets.SortAPIIssuesByColumn(i.filtered, i.sortColumn, i.sortDesc)
	}

	// Relevance is the primary order for summary searches. The selected table
	// sort remains the stable tie-breaker, so explicit sorting still works.
	if i.filterValue != "" {
		sort.SliceStable(i.filtered, func(left, right int) bool {
			return utils.FuzzyMatchScore(i.filtered[left].Summary, i.filtered[left].Key, i.filterValue) >
				utils.FuzzyMatchScore(i.filtered[right].Summary, i.filtered[right].Key, i.filterValue)
		})
	}

	// Update bubble-table with filtered issues.
	i.issueTable.SetSummaryFilter(i.filterValue)
	i.issueTable.SetIssues(i.filtered)
}

// mergeIssues appends issues not already present, preserving the existing order.
// Paginated API calls return the full result set up to maxResults, so deduplication
// prevents previously loaded issues from being duplicated on each load-more action.
func mergeIssues(existing, incoming []api.Issue) []api.Issue {
	positions := make(map[string]int, len(existing)+len(incoming))
	merged := make([]api.Issue, 0, len(existing)+len(incoming))
	for _, issue := range existing {
		positions[issue.Key] = len(merged)
		merged = append(merged, issue)
	}
	for _, issue := range incoming {
		if idx, ok := positions[issue.Key]; ok {
			merged[idx] = issue
			continue
		}
		positions[issue.Key] = len(merged)
		merged = append(merged, issue)
	}
	return merged
}

// getVisibleRowCount calculates how many table rows can fit in the viewport
func (i *Issues) getVisibleRowCount() int {
	// i.height is already the app content height. Reserve only the optional JQL
	// line, table header, and borders; contextual help no longer consumes space.
	screenOverhead := 7
	if i.currentJQL != "" {
		screenOverhead += 2
	}
	availableHeight := i.height - screenOverhead

	if availableHeight < 5 {
		return 5 // Minimum visible rows
	}

	return availableHeight
}

// splitByDelimiters splits a string by any of the given delimiters
func splitByDelimiters(s, delimiters string) []string {
	var words []string
	var currentWord []rune

	for _, r := range s {
		isDelimiter := false
		for _, d := range delimiters {
			if r == d {
				isDelimiter = true
				break
			}
		}

		if isDelimiter {
			if len(currentWord) > 0 {
				words = append(words, string(currentWord))
				currentWord = nil
			}
		} else {
			currentWord = append(currentWord, r)
		}
	}

	if len(currentWord) > 0 {
		words = append(words, string(currentWord))
	}

	return words
}
