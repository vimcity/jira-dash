package jira

import (
	"strings"
	"time"
)

func parseJiraTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.000-0700",
		"2006-01-02T15:04:05.000+0000",
		"2006-01-02T15:04:05.000Z0700",
		"2006-01-02T15:04:05.000-07:00",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	// Jira sometimes omits timezone
	if t, err := time.Parse("2006-01-02T15:04:05.000", strings.TrimSuffix(s, "Z")); err == nil {
		return t
	}
	return time.Time{}
}
