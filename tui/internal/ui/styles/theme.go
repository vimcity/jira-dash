package styles

import "github.com/charmbracelet/lipgloss"

// Shared colors and styles are rebuilt together by ApplyTheme. Read and update
// them only on the UI goroutine; retained widget styles need their own refresh.
var (
	ColorBase      lipgloss.Color
	ColorMantle    lipgloss.Color
	ColorCrust     lipgloss.Color
	ColorHighlight lipgloss.Color
	ColorText      lipgloss.Color
	ColorSubtext   lipgloss.Color
	ColorBlue      lipgloss.Color
	ColorLavender  lipgloss.Color
	ColorGreen     lipgloss.Color
	ColorGreenIcon lipgloss.Color
	ColorYellow    lipgloss.Color
	ColorRed       lipgloss.Color
	ColorMauve     lipgloss.Color
	ColorPink      lipgloss.Color
	ColorTeal      lipgloss.Color
	ColorPeach     lipgloss.Color
	ColorMaroon    lipgloss.Color
	ColorSapphire  lipgloss.Color
	ColorOverlay0  lipgloss.Color

	Title            lipgloss.Style
	ActiveTab        lipgloss.Style
	InactiveTab      lipgloss.Style
	AdhocTab         lipgloss.Style
	Divider          string
	Footer           lipgloss.Style
	ScreenContainer  lipgloss.Style
	Panel            lipgloss.Style
	PanelTitle       lipgloss.Style
	ListItem         lipgloss.Style
	SelectedListItem lipgloss.Style
	StatusTodo       lipgloss.Style
	StatusInProgress lipgloss.Style
	StatusInReview   lipgloss.Style
	StatusDone       lipgloss.Style
	PriorityHigh     lipgloss.Style
	PriorityMedium   lipgloss.Style
	PriorityLow      lipgloss.Style
	Success          lipgloss.Style
	Error            lipgloss.Style
	Warning          lipgloss.Style
	Info             lipgloss.Style
	Subtle           lipgloss.Style
	KeyHint          lipgloss.Style
)

func rebuildSharedStyles() {
	// Title style
	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorMauve).
		Padding(0, 1).
		MarginBottom(1)

	// Active tab style
	ActiveTab = lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorBase).
		Background(ColorBlue).
		Padding(0, 1).
		MarginRight(1)

	// Inactive tab style
	InactiveTab = lipgloss.NewStyle().
		Foreground(ColorLavender).
		Background(ColorHighlight).
		Padding(0, 1).
		MarginRight(1)

	// Ad-hoc tab style (distinct from saved views)
	AdhocTab = lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorBase).
		Background(ColorYellow).
		Padding(0, 1).
		MarginRight(1)

	// Divider style
	Divider = lipgloss.NewStyle().
		Foreground(ColorSubtext).
		Render("─")

	// Footer style
	Footer = lipgloss.NewStyle().
		Foreground(ColorSubtext).
		Background(ColorMantle).
		Padding(0, 1).
		MarginTop(1)

	// Screen container
	ScreenContainer = lipgloss.NewStyle().
		Padding(1, 2)

	// Panel styles
	Panel = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorBlue).
		Padding(1, 2)

	PanelTitle = lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorBlue).
		MarginBottom(1)

	// List item styles
	ListItem = lipgloss.NewStyle().
		Foreground(ColorText).
		PaddingLeft(2)

	SelectedListItem = lipgloss.NewStyle().
		Foreground(ColorBase).
		Background(ColorBlue).
		Bold(true).
		PaddingLeft(2)

	// Status colors
	StatusTodo = lipgloss.NewStyle().
		Foreground(ColorSubtext).
		Bold(true)

	StatusInProgress = lipgloss.NewStyle().
		Foreground(ColorYellow).
		Bold(true)

	StatusInReview = lipgloss.NewStyle().
		Foreground(ColorBlue).
		Bold(true)

	StatusDone = lipgloss.NewStyle().
		Foreground(ColorGreen).
		Bold(true)

	// Priority colors
	PriorityHigh = lipgloss.NewStyle().
		Foreground(ColorRed).
		Bold(true)

	PriorityMedium = lipgloss.NewStyle().
		Foreground(ColorYellow).
		Bold(true)

	PriorityLow = lipgloss.NewStyle().
		Foreground(ColorSubtext)

	// Helper styles
	Success = lipgloss.NewStyle().
		Foreground(ColorGreen).
		Bold(true)

	Error = lipgloss.NewStyle().
		Foreground(ColorRed).
		Bold(true)

	Warning = lipgloss.NewStyle().
		Foreground(ColorYellow).
		Bold(true)

	Info = lipgloss.NewStyle().
		Foreground(ColorBlue)

	// Subtle text
	Subtle = lipgloss.NewStyle().
		Foreground(ColorSubtext)

	// Key binding hint
	KeyHint = lipgloss.NewStyle().
		Foreground(ColorMauve).
		Bold(true)
}
