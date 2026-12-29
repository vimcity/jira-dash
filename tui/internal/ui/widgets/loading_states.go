package widgets

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// LoadingStateType defines the type of loading indicator
type LoadingStateType int

const (
	LoadingSpinner    LoadingStateType = iota // Spinning indicator
	LoadingSkeleton                           // Skeleton placeholder
	LoadingProgress                           // Progress bar
	LoadingFullScreen                         // Full-screen overlay
)

// LoadingState manages animated loading indicators
type LoadingState struct {
	spinner      spinner.Model
	stateType    LoadingStateType
	message      string
	progress     float64 // 0.0 to 1.0 for progress bars
	shimmerPhase int     // For animated skeleton screens
}

// NewLoadingState creates a new loading state indicator
func NewLoadingState(stateType LoadingStateType, message string) *LoadingState {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(styles.ColorMauve)

	return &LoadingState{
		spinner:   s,
		stateType: stateType,
		message:   message,
		progress:  0.0,
	}
}

// Update handles spinner ticks and shimmer animation
func (l *LoadingState) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		l.spinner, cmd = l.spinner.Update(msg)
		// Increment shimmer phase for skeleton animation
		l.shimmerPhase = (l.shimmerPhase + 1) % 8
		return cmd
	}
	return nil
}

// Init initializes the loading state
func (l *LoadingState) Init() tea.Cmd {
	return l.spinner.Tick
}

// SetProgress updates the progress (0.0 to 1.0)
func (l *LoadingState) SetProgress(progress float64) {
	if progress < 0 {
		progress = 0
	}
	if progress > 1.0 {
		progress = 1.0
	}
	l.progress = progress
}

// SetMessage updates the loading message
func (l *LoadingState) SetMessage(message string) {
	l.message = message
}

// View renders the loading indicator
func (l *LoadingState) View() string {
	l.spinner.Style = lipgloss.NewStyle().Foreground(styles.ColorMauve)
	switch l.stateType {
	case LoadingSpinner:
		return l.renderSpinner()
	case LoadingSkeleton:
		return l.renderSkeleton()
	case LoadingProgress:
		return l.renderProgress()
	case LoadingFullScreen:
		return l.renderOverlay()
	default:
		return l.renderSpinner()
	}
}

// renderSpinner renders a simple spinner with message
func (l *LoadingState) renderSpinner() string {
	return l.spinner.View() + " " + l.message
}

// renderSkeleton renders animated skeleton placeholder
func (l *LoadingState) renderSkeleton() string {
	// Create shimmer effect by cycling through different shades
	shimmerChars := []string{"░", "▒", "▓", "█", "▓", "▒", "░", " "}
	char := shimmerChars[l.shimmerPhase]

	shimmerStyle := lipgloss.NewStyle().
		Foreground(styles.ColorSubtext)

	// Build skeleton lines
	var lines []string
	lines = append(lines, shimmerStyle.Render(strings.Repeat(char, 80)))
	lines = append(lines, shimmerStyle.Render(strings.Repeat(char, 60)))
	lines = append(lines, shimmerStyle.Render(strings.Repeat(char, 70)))
	lines = append(lines, "")
	lines = append(lines, shimmerStyle.Render(strings.Repeat(char, 75)))
	lines = append(lines, shimmerStyle.Render(strings.Repeat(char, 65)))

	return strings.Join(lines, "\n")
}

// renderProgress renders a progress bar
func (l *LoadingState) renderProgress() string {
	barWidth := 40
	filledWidth := int(l.progress * float64(barWidth))
	emptyWidth := barWidth - filledWidth

	filledBar := strings.Repeat("█", filledWidth)
	emptyBar := strings.Repeat("░", emptyWidth)

	filledStyle := lipgloss.NewStyle().Foreground(styles.ColorGreen)
	emptyStyle := lipgloss.NewStyle().Foreground(styles.ColorMantle)

	bar := filledStyle.Render(filledBar) + emptyStyle.Render(emptyBar)
	percentage := fmt.Sprintf(" %d%%", int(l.progress*100))

	// Message above the bar
	messageStyle := lipgloss.NewStyle().
		Foreground(styles.ColorText).
		Bold(true)

	return messageStyle.Render(l.message) + "\n" +
		bar + percentage
}

// renderOverlay renders a full-screen loading overlay
func (l *LoadingState) renderOverlay() string {
	// Create content with spinner and message
	content := lipgloss.NewStyle().
		Foreground(styles.ColorMauve).
		Bold(true).
		Render(l.spinner.View() + " " + l.message)

	// Wrap in modal-style box
	return RenderModal(ModalConfig{
		Content:      content,
		Width:        50,
		ShowBackdrop: false,
	})
}

// SkeletonTable renders a skeleton placeholder for a table
func SkeletonTable(rows int, width int) string {
	shimmerStyle := lipgloss.NewStyle().
		Foreground(styles.ColorSubtext)

	// Header
	header := shimmerStyle.Render(strings.Repeat("▓", width))

	// Separator
	separator := shimmerStyle.Render(strings.Repeat("─", width))

	// Rows with varying lengths for natural look
	var lines []string
	lines = append(lines, header)
	lines = append(lines, separator)

	for i := 0; i < rows; i++ {
		// Vary the row length slightly for more natural appearance
		rowWidth := width - (i % 3 * 5)
		if rowWidth < 10 {
			rowWidth = width
		}
		row := shimmerStyle.Render(strings.Repeat("░", rowWidth))
		lines = append(lines, row)
	}

	return strings.Join(lines, "\n")
}

// SkeletonCard renders a skeleton placeholder for a card
func SkeletonCard(width int, height int) string {
	shimmerStyle := lipgloss.NewStyle().
		Foreground(styles.ColorSubtext)

	cardStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorSubtext).
		Padding(1, 2).
		Width(width).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Build content lines
	var lines []string
	lines = append(lines, shimmerStyle.Render(strings.Repeat("█", width-4))) // Title
	lines = append(lines, "")
	for i := 0; i < height-3; i++ {
		lineWidth := width - 4 - (i%2)*10
		if lineWidth < 10 {
			lineWidth = width - 4
		}
		lines = append(lines, shimmerStyle.Render(strings.Repeat("░", lineWidth)))
	}

	return cardStyle.Render(strings.Join(lines, "\n"))
}

// ProgressBar creates a standalone progress bar component
type ProgressBar struct {
	width          int
	progress       float64
	message        string
	showPercentage bool
	style          ProgressBarStyle
}

// ProgressBarStyle defines visual style for progress bars
type ProgressBarStyle int

const (
	ProgressBarDefault  ProgressBarStyle = iota // Green with percentage
	ProgressBarSubtle                           // Muted colors
	ProgressBarGradient                         // Color changes with progress
)

// NewProgressBar creates a new progress bar
func NewProgressBar(width int, message string) *ProgressBar {
	return &ProgressBar{
		width:          width,
		progress:       0.0,
		message:        message,
		showPercentage: true,
		style:          ProgressBarDefault,
	}
}

// SetProgress updates the progress (0.0 to 1.0)
func (p *ProgressBar) SetProgress(progress float64) {
	if progress < 0 {
		progress = 0
	}
	if progress > 1.0 {
		progress = 1.0
	}
	p.progress = progress
}

// SetMessage updates the message
func (p *ProgressBar) SetMessage(message string) {
	p.message = message
}

// SetStyle sets the visual style
func (p *ProgressBar) SetStyle(style ProgressBarStyle) {
	p.style = style
}

// View renders the progress bar
func (p *ProgressBar) View() string {
	barWidth := p.width
	if p.showPercentage {
		barWidth = p.width - 5 // Reserve space for percentage
	}

	filledWidth := int(p.progress * float64(barWidth))
	emptyWidth := barWidth - filledWidth

	// Choose colors based on style
	var filledColor, emptyColor lipgloss.Color
	switch p.style {
	case ProgressBarDefault:
		filledColor = styles.ColorGreen
		emptyColor = styles.ColorMantle
	case ProgressBarSubtle:
		filledColor = styles.ColorSubtext
		emptyColor = styles.ColorMantle
	case ProgressBarGradient:
		// Color changes with progress
		if p.progress < 0.33 {
			filledColor = styles.ColorYellow
		} else if p.progress < 0.66 {
			filledColor = styles.ColorBlue
		} else {
			filledColor = styles.ColorGreen
		}
		emptyColor = styles.ColorMantle
	default:
		filledColor = styles.ColorGreen
		emptyColor = styles.ColorMantle
	}

	filledBar := strings.Repeat("█", filledWidth)
	emptyBar := strings.Repeat("░", emptyWidth)

	filledStyle := lipgloss.NewStyle().Foreground(filledColor)
	emptyStyle := lipgloss.NewStyle().Foreground(emptyColor)

	bar := filledStyle.Render(filledBar) + emptyStyle.Render(emptyBar)

	if p.showPercentage {
		percentage := fmt.Sprintf(" %3d%%", int(p.progress*100))
		bar += percentage
	}

	// Add message if provided
	if p.message != "" {
		messageStyle := lipgloss.NewStyle().
			Foreground(styles.ColorText).
			Bold(true)
		return messageStyle.Render(p.message) + "\n" + bar
	}

	return bar
}

// LoadingOverlay creates a full-screen loading overlay with backdrop
func LoadingOverlay(message string, width int, height int) string {
	// Create spinner
	spinnerStyle := lipgloss.NewStyle().
		Foreground(styles.ColorMauve).
		Bold(true)

	messageStyle := lipgloss.NewStyle().
		Foreground(styles.ColorText)

	content := spinnerStyle.Render("⠋") + " " + messageStyle.Render(message)

	return RenderModal(ModalConfig{
		Content:      content,
		Width:        50,
		TermWidth:    width,
		TermHeight:   height,
		ShowBackdrop: false,
	})
}

// MultiStepProgress renders a multi-step progress indicator
type MultiStepProgress struct {
	steps       []string
	currentStep int
	width       int
}

// NewMultiStepProgress creates a multi-step progress indicator
func NewMultiStepProgress(steps []string, width int) *MultiStepProgress {
	return &MultiStepProgress{
		steps:       steps,
		currentStep: 0,
		width:       width,
	}
}

// SetCurrentStep sets the active step (0-indexed)
func (m *MultiStepProgress) SetCurrentStep(step int) {
	if step < 0 {
		step = 0
	}
	if step >= len(m.steps) {
		step = len(m.steps) - 1
	}
	m.currentStep = step
}

// View renders the multi-step progress
func (m *MultiStepProgress) View() string {
	if len(m.steps) == 0 {
		return ""
	}

	var parts []string

	for i, step := range m.steps {
		var icon, text string

		if i < m.currentStep {
			// Completed step
			icon = lipgloss.NewStyle().
				Foreground(styles.ColorGreen).
				Render("✓")
			text = lipgloss.NewStyle().
				Foreground(styles.ColorSubtext).
				Render(step)
		} else if i == m.currentStep {
			// Current step
			icon = lipgloss.NewStyle().
				Foreground(styles.ColorMauve).
				Bold(true).
				Render("◉")
			text = lipgloss.NewStyle().
				Foreground(styles.ColorMauve).
				Bold(true).
				Render(step)
		} else {
			// Future step
			icon = lipgloss.NewStyle().
				Foreground(styles.ColorSubtext).
				Render("○")
			text = lipgloss.NewStyle().
				Foreground(styles.ColorSubtext).
				Render(step)
		}

		stepStr := fmt.Sprintf("%s %d. %s", icon, i+1, text)
		parts = append(parts, stepStr)
	}

	return strings.Join(parts, "\n")
}

// PulsingDot creates a simple pulsing indicator
type PulsingDot struct {
	phase int
	color lipgloss.Color
}

// NewPulsingDot creates a pulsing dot indicator
func NewPulsingDot(color lipgloss.Color) *PulsingDot {
	return &PulsingDot{
		phase: 0,
		color: color,
	}
}

// Update updates the animation phase
func (p *PulsingDot) Update() {
	p.phase = (p.phase + 1) % 4
}

// View renders the pulsing dot
func (p *PulsingDot) View() string {
	dots := []string{"⠁", "⠂", "⠄", "⡀"}
	dotStyle := lipgloss.NewStyle().Foreground(p.color)
	return dotStyle.Render(dots[p.phase])
}

// InlineSpinner creates a simple inline loading indicator
func InlineSpinner(phase int) string {
	chars := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	idx := phase % len(chars)
	spinnerStyle := lipgloss.NewStyle().Foreground(styles.ColorMauve)
	return spinnerStyle.Render(chars[idx])
}

// ShimmerText creates animated shimmer effect on text
func ShimmerText(text string, phase int) string {
	// Cycle through different intensities using existing Catppuccin colors
	colors := []lipgloss.Color{
		styles.ColorMantle,
		styles.ColorCrust,
		styles.ColorMantle,
		styles.ColorSubtext,
		styles.ColorMantle,
		styles.ColorCrust,
	}
	idx := phase % len(colors)
	return lipgloss.NewStyle().Foreground(colors[idx]).Render(text)
}

// LoadingStates provides common loading state messages
var LoadingStates = struct {
	FetchingIssues     string
	CreatingIssue      string
	UpdatingIssue      string
	DeletingIssue      string
	LoadingSubtasks    string
	LoadingTransitions string
	LoadingTeamMembers string
	Connecting         string
	Authenticating     string
	Syncing            string
}{
	FetchingIssues:     "Fetching issues...",
	CreatingIssue:      "Creating issue...",
	UpdatingIssue:      "Updating issue...",
	DeletingIssue:      "Deleting issue...",
	LoadingSubtasks:    "Loading subtasks...",
	LoadingTransitions: "Loading transitions...",
	LoadingTeamMembers: "Loading team members...",
	Connecting:         "Connecting to Jira...",
	Authenticating:     "Authenticating...",
	Syncing:            "Syncing data...",
}

// EstimatedTime provides time estimates for common operations
func EstimatedTime(operation string) time.Duration {
	estimates := map[string]time.Duration{
		LoadingStates.FetchingIssues:     2 * time.Second,
		LoadingStates.CreatingIssue:      3 * time.Second,
		LoadingStates.UpdatingIssue:      2 * time.Second,
		LoadingStates.DeletingIssue:      2 * time.Second,
		LoadingStates.LoadingSubtasks:    1 * time.Second,
		LoadingStates.LoadingTransitions: 1 * time.Second,
		LoadingStates.LoadingTeamMembers: 1 * time.Second,
		LoadingStates.Connecting:         3 * time.Second,
		LoadingStates.Authenticating:     2 * time.Second,
		LoadingStates.Syncing:            5 * time.Second,
	}

	if dur, ok := estimates[operation]; ok {
		return dur
	}
	return 2 * time.Second // Default estimate
}
