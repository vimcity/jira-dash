package notify

import (
	"fmt"
	"os"
	"time"
)

// PersonalMachine reports whether this is the user's personal machine, where
// the work Jira inbox stack (poller, notifications, inbox modal) stays dormant.
func PersonalMachine() bool { return os.Getenv("personal") == "1" }

// RelativeAge formats a short human age like pr-notify does ("5m", "3h", "2d").
func RelativeAge(t time.Time, now time.Time) string {
	secs := int(now.Sub(t).Seconds())
	if secs < 0 {
		secs = 0
	}
	switch {
	case secs < 3600:
		return fmt.Sprintf("%dm", secs/60)
	case secs < 86400:
		return fmt.Sprintf("%dh", secs/3600)
	case secs < 604800:
		return fmt.Sprintf("%dd", secs/86400)
	default:
		return fmt.Sprintf("%dw", secs/604800)
	}
}
