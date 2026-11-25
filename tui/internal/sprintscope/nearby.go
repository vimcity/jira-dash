package sprintscope

import (
	"sort"
	"time"

	"github.com/vimcity/jira-dash/internal/api"
)

// NearbySprints returns active sprints plus the nearest previous and next sprint
// groups relative to the active date range. If no active sprint is known, it
// returns no values rather than exposing the board's full sprint history.
func NearbySprints(all []api.Sprint, currentIDs []string) []api.Sprint {
	current := make(map[string]bool, len(currentIDs))
	for _, id := range currentIDs {
		current[id] = true
	}

	var currentStart, currentEnd *time.Time
	for _, sprint := range all {
		if !current[sprint.ID] {
			continue
		}
		if sprint.StartDate != nil && (currentStart == nil || sprint.StartDate.Before(*currentStart)) {
			currentStart = sprint.StartDate
		}
		if sprint.EndDate != nil && (currentEnd == nil || sprint.EndDate.After(*currentEnd)) {
			currentEnd = sprint.EndDate
		}
	}

	var previousEnd, nextStart *time.Time
	for _, sprint := range all {
		if sprint.StartDate == nil || sprint.EndDate == nil || current[sprint.ID] {
			continue
		}
		if currentStart != nil && sprint.EndDate.Before(*currentStart) && (previousEnd == nil || sprint.EndDate.After(*previousEnd)) {
			previousEnd = sprint.EndDate
		}
		if currentEnd != nil && sprint.StartDate.After(*currentEnd) && (nextStart == nil || sprint.StartDate.Before(*nextStart)) {
			nextStart = sprint.StartDate
		}
	}

	selected := make(map[string]bool, len(currentIDs)+2)
	for _, id := range currentIDs {
		selected[id] = true
	}
	for _, sprint := range all {
		if previousEnd != nil && sprint.EndDate != nil && sprint.EndDate.Equal(*previousEnd) {
			selected[sprint.ID] = true
		}
		if nextStart != nil && sprint.StartDate != nil && sprint.StartDate.Equal(*nextStart) {
			selected[sprint.ID] = true
		}
	}

	result := make([]api.Sprint, 0, len(selected))
	for _, sprint := range all {
		if selected[sprint.ID] {
			result = append(result, sprint)
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].StartDate == nil || result[j].StartDate == nil {
			return result[i].Name < result[j].Name
		}
		return result[i].StartDate.Before(*result[j].StartDate)
	})
	return result
}
