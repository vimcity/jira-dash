package screens

import (
	"testing"
	"time"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/sprintscope"
)

func TestNearbyDashboardSprintsKeepsEveryCurrentSprint(t *testing.T) {
	date := func(value string) *time.Time {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			t.Fatal(err)
		}
		return &parsed
	}
	all := []api.Sprint{
		{ID: "old", Name: "Old", StartDate: date("2023-01-01"), EndDate: date("2023-01-14")},
		{ID: "previous", Name: "Previous", StartDate: date("2024-01-01"), EndDate: date("2024-01-14")},
		{ID: "current-one", Name: "Sprint 1", StartDate: date("2024-01-15"), EndDate: date("2024-01-28")},
		{ID: "current-two", Name: "Sprint 2", StartDate: date("2024-01-15"), EndDate: date("2024-01-28")},
		{ID: "next", Name: "Next", StartDate: date("2024-01-29"), EndDate: date("2024-02-11")},
		{ID: "far-future", Name: "Far Future", StartDate: date("2025-01-01"), EndDate: date("2025-01-14")},
	}

	got := sprintscope.NearbySprints(all, []string{"current-one", "current-two"})
	if len(got) != 4 {
		t.Fatalf("got %d sprints, want previous/two current/next: %#v", len(got), got)
	}
	for i, want := range []string{"previous", "current-one", "current-two", "next"} {
		if got[i].ID != want {
			t.Errorf("sprints[%d].ID = %q, want %q", i, got[i].ID, want)
		}
	}
}
