package issue_detail

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/vimcity/jira-dash/internal/api"
)

func TestFocusCommentScrollsAndBars(t *testing.T) {
	d := NewIssueDetailWithClient(nil)
	d.width, d.height = 100, 40
	d.activeTab = "details"
	d.loading = false
	d.issue = &api.Issue{Key: "X-1", Summary: "test"}
	// More comments than fit the viewport so a real scroll is needed to see
	// the last one.
	for i := 1; i <= 12; i++ {
		d.comments = append(d.comments, api.Comment{
			ID:      fmt.Sprintf("c%d", i),
			Body:    fmt.Sprintf("body of comment %d", i),
			Created: time.Now(),
			Author:  api.User{DisplayName: fmt.Sprintf("User %d", i)},
		})
	}
	d.focusCommentID = "c12"

	out := d.View()
	if !strings.Contains(out, "▌") {
		t.Error("focused comment should be marked with a bar")
	}
	if d.scrollOffset <= 0 {
		t.Errorf("scrollOffset = %d, want > 0 (jumped to focused comment)", d.scrollOffset)
	}
	if !d.focusScrollDone {
		t.Error("focus scroll should be applied")
	}

	// A manual scroll releases the highlight.
	d.scrollOffset = 0
	d.focusCommentID = ""
	out = d.View()
	if strings.Contains(out, "▌") {
		t.Error("bar should clear once focus is released")
	}
}
