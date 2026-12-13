package notify

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// PersonalMachine reports whether this is the user's personal machine, where
// the work Jira inbox stack (poller, notifications, inbox modal) stays dormant.
func PersonalMachine() bool { return os.Getenv("personal") == "1" }

// Send delivers one notification through the configured backend.
// Backends: "auto" (rex mailbox, then osascript), "rex", "osascript", "stdout".
func Send(backend, title, body string) error {
	if backend == "stdout" || backend == "" && os.Getenv("JIRA_NOTIFY_STDOUT") != "" {
		fmt.Printf("[notify] %s: %s\n", title, body)
		return nil
	}
	if backend == "" {
		backend = "auto"
	}
	if backend == "auto" || backend == "rex" {
		ok, err := sendRex(title, body)
		if err != nil {
			if backend == "rex" {
				return err
			}
		} else if ok {
			return nil
		}
		if backend == "rex" {
			return fmt.Errorf("rex notification backend failed")
		}
	}
	script := fmt.Sprintf("display notification %s with title %s", appleScriptString(body), appleScriptString(title))
	exec.Command("osascript", "-e", script).Run() // best effort
	return nil
}

func appleScriptString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// rexSessionLabel is the dedicated Rex window that tails the notification
// mailbox; escape sequences written to the file land on that terminal's output
// stream, which the terminal renderer turns into a native notification.
const rexSessionLabel = "jira-inbox"

func mailboxPath(dir string) string { return filepath.Join(dir, "notify.log") }

func sendRex(title, body string) (bool, error) {
	dir, err := Dir()
	if err != nil {
		return false, err
	}
	mailbox := mailboxPath(dir)
	if !rexSessionExists() {
		cmd := exec.Command("rex", "new", rexSessionLabel,
			"--window", "inbox", "--keep-open", "--shell=none", "--json",
			"--", "tail", "-n", "0", "-f", mailbox)
		if err := cmd.Run(); err != nil {
			return false, err
		}
	}
	f, err := os.OpenFile(mailbox, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false, err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "\033]777;notify;%s;%s\a\n", title, body)
	return err == nil, err
}

func rexSessionExists() bool {
	out, err := exec.Command("rex", "ls", "--json").Output()
	if err != nil {
		return false
	}
	var listing struct {
		Sessions []struct {
			Label string `json:"label"`
		} `json:"sessions"`
	}
	if json.Unmarshal(out, &listing) != nil {
		return false
	}
	for _, s := range listing.Sessions {
		if s.Label == rexSessionLabel {
			return true
		}
	}
	return false
}

// RelativeAge formats a short human age like pr-notify does ("5m", "3h", "2d").
// Shorten truncates s to at most n runes with an ellipsis, for display paths
// (CLI lists, native notifications) where full comment bodies would flood.
func Shorten(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	if n < 2 {
		return string(r[:n])
	}
	return string(r[:n-1]) + "…"
}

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
