package issues

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/ui/screens"
)

func TestIsResolveLikeTransition(t *testing.T) {
	tests := []struct {
		name           string
		transitionName string
		toStatusName   string
		want           bool
	}{
		{name: "resolve transition", transitionName: "Resolve Issue", toStatusName: "Resolved", want: true},
		{name: "done status", transitionName: "Complete", toStatusName: "Done", want: true},
		{name: "non resolve", transitionName: "Start Progress", toStatusName: "In Progress", want: false},
	}
	for _, tt := range tests {
		if got := screens.IsResolveLikeTransition(tt.transitionName, tt.toStatusName); got != tt.want {
			t.Fatalf("%s: IsResolveLikeTransition() = %v, want %v", tt.name, got, tt.want)
		}
	}
}
