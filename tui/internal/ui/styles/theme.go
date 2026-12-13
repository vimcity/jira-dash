package styles

import "github.com/charmbracelet/lipgloss"

// Color palette (Catppuccin Frappé)
var (
	ColorBase      = lipgloss.Color("#303446")
	ColorMantle    = lipgloss.Color("#292c3c")
	ColorCrust     = lipgloss.Color("#232634")
	ColorHighlight = lipgloss.Color("#414559") // Surface0 — elevated row/panel fill
	ColorText      = lipgloss.Color("#c6d0f5")
	ColorSubtext   = lipgloss.Color("#a5adce")
	ColorBlue      = lipgloss.Color("#8caaee")
	ColorLavender  = lipgloss.Color("#babbf1")
	ColorGreen     = lipgloss.Color("#a6d189")
	ColorGreenIcon = lipgloss.Color("#81b165") // Darker green for icons
	ColorYellow    = lipgloss.Color("#e5c890")
	ColorRed       = lipgloss.Color("#e78284")
	ColorMauve     = lipgloss.Color("#ca9ee6")
	ColorPink      = lipgloss.Color("#f4b8e4")
	ColorTeal      = lipgloss.Color("#81c8be")
	ColorPeach     = lipgloss.Color("#ef9f76")
	ColorMaroon    = lipgloss.Color("#ea999c")
	ColorSapphire  = lipgloss.Color("#85c1dc")
	// Cool slate for receding/secondary text. Neutral grays read warm/yellow
	// against the blue-violet background (and collided with the peach actor
	// color), so the dimmed tier stays in the cool family.
	ColorOverlay0 = lipgloss.Color("#737994")
)

// Title style
var Title = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorMauve).
	Padding(0, 1).
	MarginBottom(1)

// Active tab style
var ActiveTab = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorBase).
	Background(ColorBlue).
	Padding(0, 1).
	MarginRight(1)

// Inactive tab style
var InactiveTab = lipgloss.NewStyle().
	Foreground(ColorLavender).
	Background(ColorHighlight).
	Padding(0, 1).
	MarginRight(1)

// Ad-hoc tab style (distinct from saved views)
var AdhocTab = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorBase).
	Background(ColorYellow).
	Padding(0, 1).
	MarginRight(1)

// Divider style
var Divider = lipgloss.NewStyle().
	Foreground(ColorSubtext).
	Render("─")

// Footer style
var Footer = lipgloss.NewStyle().
	Foreground(ColorSubtext).
	Background(ColorMantle).
	Padding(0, 1).
	MarginTop(1)

// Screen container
var ScreenContainer = lipgloss.NewStyle().
	Padding(1, 2)

// Panel styles
var Panel = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(ColorBlue).
	Padding(1, 2)

var PanelTitle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorBlue).
	MarginBottom(1)

// List item styles
var ListItem = lipgloss.NewStyle().
	Foreground(ColorText).
	PaddingLeft(2)

var SelectedListItem = lipgloss.NewStyle().
	Foreground(ColorBase).
	Background(ColorBlue).
	Bold(true).
	PaddingLeft(2)

// Status colors
var StatusTodo = lipgloss.NewStyle().
	Foreground(ColorSubtext).
	Bold(true)

var StatusInProgress = lipgloss.NewStyle().
	Foreground(ColorYellow).
	Bold(true)

var StatusInReview = lipgloss.NewStyle().
	Foreground(ColorBlue).
	Bold(true)

var StatusDone = lipgloss.NewStyle().
	Foreground(ColorGreen).
	Bold(true)

// Priority colors
var PriorityHigh = lipgloss.NewStyle().
	Foreground(ColorRed).
	Bold(true)

var PriorityMedium = lipgloss.NewStyle().
	Foreground(ColorYellow).
	Bold(true)

var PriorityLow = lipgloss.NewStyle().
	Foreground(ColorSubtext)

// Helper styles
var Success = lipgloss.NewStyle().
	Foreground(ColorGreen).
	Bold(true)

var Error = lipgloss.NewStyle().
	Foreground(ColorRed).
	Bold(true)

var Warning = lipgloss.NewStyle().
	Foreground(ColorYellow).
	Bold(true)

var Info = lipgloss.NewStyle().
	Foreground(ColorBlue)

// Subtle text
var Subtle = lipgloss.NewStyle().
	Foreground(ColorSubtext)

// Key binding hint
var KeyHint = lipgloss.NewStyle().
	Foreground(ColorMauve).
	Bold(true)
