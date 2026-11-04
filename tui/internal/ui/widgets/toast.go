package widgets

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// ToastType represents the type/severity of a toast notification
type ToastType int

const (
	ToastInfo ToastType = iota
	ToastSuccess
	ToastWarning
	ToastError
)

// ToastPosition determines where toasts appear on screen
type ToastPosition int

const (
	ToastTopRight ToastPosition = iota
	ToastTopLeft
	ToastBottomRight
	ToastBottomLeft
	ToastTopCenter
	ToastBottomCenter
)

// ToastAction represents an actionable button in a toast
type ToastAction struct {
	Label string
	Key   string // Keyboard shortcut (e.g., "y", "n")
	Style lipgloss.Style
}

// Toast represents a single toast notification
type Toast struct {
	ID           string
	Message      string
	Type         ToastType
	Duration     time.Duration
	Actions      []ToastAction
	Progress     float64 // 0.0 to 1.0 for progress indicator
	ShowProgress bool
	createdAt    time.Time
	expiresAt    time.Time
}

// ToastManager manages multiple toast notifications
type ToastManager struct {
	toasts   []Toast
	position ToastPosition
	width    int
	height   int
	nextID   int
}

// ToastExpiredMsg is sent when a toast should be removed
type ToastExpiredMsg struct {
	ID string
}

// ToastActionMsg is sent when user clicks a toast action
type ToastActionMsg struct {
	ToastID string
	Action  string
}

// NewToastManager creates a new toast manager
func NewToastManager(position ToastPosition) *ToastManager {
	return &ToastManager{
		toasts:   []Toast{},
		position: position,
		width:    80,
		height:   30,
		nextID:   0,
	}
}

// SetDimensions sets the screen dimensions for positioning
func (tm *ToastManager) SetDimensions(width, height int) {
	tm.width = width
	tm.height = height
}

// Show adds a new toast notification
func (tm *ToastManager) Show(message string, toastType ToastType, duration time.Duration) tea.Cmd {
	tm.nextID++
	id := fmt.Sprintf("toast-%d", tm.nextID)

	if duration == 0 {
		duration = 3 * time.Second
	}

	now := time.Now()
	toast := Toast{
		ID:        id,
		Message:   message,
		Type:      toastType,
		Duration:  duration,
		createdAt: now,
		expiresAt: now.Add(duration),
	}

	tm.toasts = append(tm.toasts, toast)

	// Return command to expire this toast
	return tea.Tick(duration, func(t time.Time) tea.Msg {
		return ToastExpiredMsg{ID: id}
	})
}

// ShowWithActions shows a toast with action buttons
func (tm *ToastManager) ShowWithActions(message string, toastType ToastType, duration time.Duration, actions []ToastAction) tea.Cmd {
	tm.nextID++
	id := fmt.Sprintf("toast-%d", tm.nextID)

	if duration == 0 {
		// Toasts with actions should stay longer by default
		duration = 10 * time.Second
	}

	now := time.Now()
	toast := Toast{
		ID:        id,
		Message:   message,
		Type:      toastType,
		Duration:  duration,
		Actions:   actions,
		createdAt: now,
		expiresAt: now.Add(duration),
	}

	tm.toasts = append(tm.toasts, toast)

	return tea.Tick(duration, func(t time.Time) tea.Msg {
		return ToastExpiredMsg{ID: id}
	})
}

// ShowProgress shows a toast with a progress indicator
func (tm *ToastManager) ShowProgress(message string, progress float64) string {
	tm.nextID++
	id := fmt.Sprintf("toast-%d", tm.nextID)

	toast := Toast{
		ID:           id,
		Message:      message,
		Type:         ToastInfo,
		Duration:     0, // Manual dismissal
		ShowProgress: true,
		Progress:     progress,
		createdAt:    time.Now(),
	}

	tm.toasts = append(tm.toasts, toast)
	return id
}

// UpdateProgress updates the progress of a toast
func (tm *ToastManager) UpdateProgress(id string, progress float64) {
	for i := range tm.toasts {
		if tm.toasts[i].ID == id {
			tm.toasts[i].Progress = progress
			if progress >= 1.0 {
				// Auto-dismiss when complete
				tm.Dismiss(id)
			}
			return
		}
	}
}

// Dismiss manually dismisses a toast by ID
func (tm *ToastManager) Dismiss(id string) {
	filtered := []Toast{}
	for _, toast := range tm.toasts {
		if toast.ID != id {
			filtered = append(filtered, toast)
		}
	}
	tm.toasts = filtered
}

// DismissAll clears all toasts
func (tm *ToastManager) DismissAll() {
	tm.toasts = []Toast{}
}

// Update handles messages for the toast manager
func (tm *ToastManager) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case ToastExpiredMsg:
		tm.Dismiss(msg.ID)
		return nil
	case tea.KeyMsg:
		// Check if key matches any action in visible toasts
		for _, toast := range tm.toasts {
			for _, action := range toast.Actions {
				if msg.String() == action.Key {
					// Dismiss the toast and send action message
					tm.Dismiss(toast.ID)
					return func() tea.Msg {
						return ToastActionMsg{
							ToastID: toast.ID,
							Action:  action.Key,
						}
					}
				}
			}
		}
	}
	return nil
}

// View renders all toasts
func (tm *ToastManager) View() string {
	if len(tm.toasts) == 0 {
		return ""
	}

	var renderedToasts []string
	for _, toast := range tm.toasts {
		renderedToasts = append(renderedToasts, tm.renderToast(toast))
	}

	// Stack toasts vertically
	stack := strings.Join(renderedToasts, "\n\n")

	// Position the stack based on ToastPosition
	return tm.positionToasts(stack)
}

// renderToast renders a single toast
func (tm *ToastManager) renderToast(toast Toast) string {
	// Choose colors and icon based on type
	var bgColor, borderColor lipgloss.Color
	var icon string

	switch toast.Type {
	case ToastInfo:
		bgColor = styles.ColorBase
		borderColor = styles.ColorBlue
		icon = "ℹ"
	case ToastSuccess:
		bgColor = styles.ColorBase
		borderColor = styles.ColorGreen
		icon = "✓"
	case ToastWarning:
		bgColor = styles.ColorBase
		borderColor = styles.ColorYellow
		icon = "⚠"
	case ToastError:
		bgColor = styles.ColorBase
		borderColor = styles.ColorRed
		icon = "✗"
	}

	// Build toast content
	iconStyle := lipgloss.NewStyle().
		Foreground(borderColor).
		Bold(true)

	var content strings.Builder
	content.WriteString(iconStyle.Render(icon) + " " + toast.Message)

	// Add progress bar if enabled
	if toast.ShowProgress {
		content.WriteString("\n")
		barWidth := 30
		filled := int(toast.Progress * float64(barWidth))
		empty := barWidth - filled

		filledBar := strings.Repeat("█", filled)
		emptyBar := strings.Repeat("░", empty)

		progressStyle := lipgloss.NewStyle().Foreground(borderColor)
		emptyStyle := lipgloss.NewStyle().Foreground(styles.ColorSubtext)

		bar := progressStyle.Render(filledBar) + emptyStyle.Render(emptyBar)
		percentage := fmt.Sprintf(" %d%%", int(toast.Progress*100))
		content.WriteString(bar + percentage)
	}

	// Add actions if present
	if len(toast.Actions) > 0 {
		content.WriteString("\n\n")
		var actionButtons []string
		for _, action := range toast.Actions {
			buttonStyle := lipgloss.NewStyle().
				Foreground(borderColor).
				Bold(true)

			// Use custom style if provided
			if action.Style.String() != "" {
				buttonStyle = action.Style
			}

			button := fmt.Sprintf("[%s] %s", action.Key, action.Label)
			actionButtons = append(actionButtons, buttonStyle.Render(button))
		}
		content.WriteString(strings.Join(actionButtons, " • "))
	}

	// Style the toast container
	toastStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Background(bgColor).
		Padding(1, 2).
		Width(40) // Fixed width for consistent appearance

	return toastStyle.Render(content.String())
}

// positionToasts positions the toast stack based on configuration
func (tm *ToastManager) positionToasts(content string) string {
	// lipgloss.Place will handle all the positioning automatically

	// Calculate position
	var horizontal, vertical lipgloss.Position

	switch tm.position {
	case ToastTopRight:
		horizontal = lipgloss.Right
		vertical = lipgloss.Top
	case ToastTopLeft:
		horizontal = lipgloss.Left
		vertical = lipgloss.Top
	case ToastBottomRight:
		horizontal = lipgloss.Right
		vertical = lipgloss.Bottom
	case ToastBottomLeft:
		horizontal = lipgloss.Left
		vertical = lipgloss.Bottom
	case ToastTopCenter:
		horizontal = lipgloss.Center
		vertical = lipgloss.Top
	case ToastBottomCenter:
		horizontal = lipgloss.Center
		vertical = lipgloss.Bottom
	}

	// Place content at position
	return lipgloss.Place(
		tm.width,
		tm.height,
		horizontal,
		vertical,
		content,
	)
}

// GetActiveCount returns the number of visible toasts
func (tm *ToastManager) GetActiveCount() int {
	return len(tm.toasts)
}

// HasActions returns true if any visible toast has actions
func (tm *ToastManager) HasActions() bool {
	for _, toast := range tm.toasts {
		if len(toast.Actions) > 0 {
			return true
		}
	}
	return false
}

// ToastHelpers provides convenient toast creation functions
var ToastHelpers = struct {
	InfoDuration    time.Duration
	SuccessDuration time.Duration
	WarningDuration time.Duration
	ErrorDuration   time.Duration
}{
	InfoDuration:    3 * time.Second,
	SuccessDuration: 2 * time.Second,
	WarningDuration: 5 * time.Second,
	ErrorDuration:   8 * time.Second,
}

// Quick creates a quick info toast (2 seconds)
func (tm *ToastManager) Quick(message string) tea.Cmd {
	return tm.Show(message, ToastInfo, 2*time.Second)
}

// Info creates an info toast
func (tm *ToastManager) Info(message string) tea.Cmd {
	return tm.Show(message, ToastInfo, ToastHelpers.InfoDuration)
}

// Success creates a success toast
func (tm *ToastManager) Success(message string) tea.Cmd {
	return tm.Show(message, ToastSuccess, ToastHelpers.SuccessDuration)
}

// Warning creates a warning toast
func (tm *ToastManager) Warning(message string) tea.Cmd {
	return tm.Show(message, ToastWarning, ToastHelpers.WarningDuration)
}

// Error creates an error toast
func (tm *ToastManager) Error(message string) tea.Cmd {
	return tm.Show(message, ToastError, ToastHelpers.ErrorDuration)
}

// Confirm creates a confirmation toast with Yes/No actions
func (tm *ToastManager) Confirm(message string, onConfirm func()) tea.Cmd {
	actions := []ToastAction{
		{Label: "Yes", Key: "y", Style: lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true)},
		{Label: "No", Key: "n", Style: lipgloss.NewStyle().Foreground(styles.ColorRed).Bold(true)},
	}
	return tm.ShowWithActions(message, ToastWarning, 0, actions)
}
