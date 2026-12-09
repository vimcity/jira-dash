package widgets

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/logging"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// NotificationType represents the type of notification
type NotificationType int

const (
	NotificationError NotificationType = iota
	NotificationSuccess
	NotificationInfo
)

// Notification represents a temporary message to show to the user
type Notification struct {
	message  string
	kind     NotificationType
	visible  bool
	duration time.Duration
}

// NotificationMsg is sent when it's time to hide the notification
type NotificationMsg struct{}

// NewNotification creates a new notification
func NewNotification() *Notification {
	return &Notification{
		duration: 3 * time.Second,
	}
}

// Show displays a notification with the given message and type
func (n *Notification) Show(message string, kind NotificationType) tea.Cmd {
	logging.DebugLog("notification kind=%d message=%q", kind, message)
	n.message = message
	n.kind = kind
	n.visible = true

	// Return a command that will send NotificationMsg after the duration
	return tea.Tick(n.duration, func(t time.Time) tea.Msg {
		return NotificationMsg{}
	})
}

// ShowWithDuration displays a notification with a custom duration
func (n *Notification) ShowWithDuration(message string, kind NotificationType, duration time.Duration) tea.Cmd {
	n.message = message
	n.kind = kind
	n.visible = true

	// Return a command that will send NotificationMsg after the custom duration
	return tea.Tick(duration, func(t time.Time) tea.Msg {
		return NotificationMsg{}
	})
}

// Hide hides the notification
func (n *Notification) Hide() {
	n.visible = false
	n.message = ""
}

// IsVisible returns whether the notification is currently visible
func (n *Notification) IsVisible() bool {
	return n.visible
}

// Update handles the NotificationMsg to hide the notification
func (n *Notification) Update(msg tea.Msg) tea.Cmd {
	if _, ok := msg.(NotificationMsg); ok {
		n.Hide()
	}
	return nil
}

// View renders the notification
func (n *Notification) View() string {
	if !n.visible {
		return ""
	}

	var bgColor lipgloss.Color
	var icon string

	switch n.kind {
	case NotificationError:
		bgColor = styles.ColorRed
		icon = "✗"
	case NotificationSuccess:
		bgColor = styles.ColorGreen
		icon = "✓"
	case NotificationInfo:
		bgColor = styles.ColorBlue
		icon = "ℹ"
	}

	notificationStyle := lipgloss.NewStyle().
		Background(bgColor).
		Foreground(styles.ColorBase).
		Padding(0, 2).
		Bold(true)

	return notificationStyle.Render(icon + " " + n.message)
}
