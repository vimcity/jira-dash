package ui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/helpkeys"
	"github.com/vimcity/jira-dash/internal/ui/keybindings"
	"github.com/vimcity/jira-dash/internal/ui/messages"
	"github.com/vimcity/jira-dash/internal/ui/screens"
	"github.com/vimcity/jira-dash/internal/ui/screens/issues"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// Screen is the top-level tab (Dashboard or Issues).
type Screen int

const (
	DashboardScreen Screen = iota
	IssuesScreen
)

// App is the root Bubble Tea model.
type App struct {
	currentScreen Screen
	width         int
	height        int
	apiClient     *api.Client
	dashboard     tea.Model
	issues        tea.Model
	help          *screens.Help
	refreshTicker *time.Ticker
	refreshDone   chan bool
	lastRefresh   time.Time
}

// NewApp builds the app with a shared API client.
func NewApp() *App {
	apiClient := api.DefaultClient()
	keybindings.Load()
	return &App{
		currentScreen: DashboardScreen,
		apiClient:     apiClient,
		dashboard:     screens.NewDashboardWithClient(apiClient),
	}
}

func (a *App) ensureIssues() *issues.Issues {
	if a.issues == nil {
		a.issues = issues.NewIssuesWithClient(a.apiClient)
	}
	return a.issues.(*issues.Issues)
}

func (a *App) activateScreen(screen Screen) tea.Cmd {
	if screen != IssuesScreen || a.issues != nil {
		return nil
	}

	issuesScreen := a.ensureIssues()
	contentHeight := a.height - styles.AppHeaderHeight - styles.AppFooterHeight
	if contentHeight < 1 {
		contentHeight = 1
	}
	issuesScreen.Update(tea.WindowSizeMsg{Width: a.width, Height: contentHeight})
	return issuesScreen.Init()
}

type configFetchedMsg struct{ err error }

func fetchConfigCmd(client *api.Client) tea.Cmd {
	return func() tea.Msg {
		err := client.FetchConfig()
		return configFetchedMsg{err: err}
	}
}

func shouldRefreshNow() bool {
	schedule := strings.TrimSpace(os.Getenv("JIRA_TUI_REFRESH_TIME"))
	if schedule == "" {
		return false
	}
	parts := strings.Split(schedule, ":")
	if len(parts) != 2 {
		return false
	}
	hour, err := strconv.Atoi(parts[0])
	if err != nil || hour < 0 || hour > 23 {
		return false
	}
	minute, err := strconv.Atoi(parts[1])
	if err != nil || minute < 0 || minute > 59 {
		return false
	}
	location := time.Local
	if timezone := strings.TrimSpace(os.Getenv("JIRA_TUI_REFRESH_TIMEZONE")); timezone != "" {
		location, err = time.LoadLocation(timezone)
		if err != nil {
			return false
		}
	}
	now := time.Now().In(location)
	if now.Weekday() == time.Saturday || now.Weekday() == time.Sunday {
		return false
	}
	return now.Hour() == hour && now.Minute() == minute
}

type scheduledRefreshCheckMsg struct{}

func checkScheduledRefreshCmd() tea.Cmd {
	return func() tea.Msg {
		if shouldRefreshNow() {
			return messages.ScheduledRefreshMsg{}
		}
		return scheduledRefreshCheckMsg{}
	}
}

// Init starts parallel loading for dashboard and issues.
func (a *App) Init() tea.Cmd {
	return tea.Batch(
		fetchConfigCmd(a.apiClient),
		a.dashboard.Init(),
		checkScheduledRefreshCmd(),
	)
}

func (a *App) routeActiveScreenUpdate(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch a.currentScreen {
	case DashboardScreen:
		a.dashboard, cmd = a.dashboard.Update(msg)
	case IssuesScreen:
		if a.issues != nil {
			a.issues, cmd = a.issues.Update(msg)
		}
	}
	return cmd
}

func (a *App) currentScreenHasActiveModal() bool {
	var screen tea.Model
	switch a.currentScreen {
	case DashboardScreen:
		screen = a.dashboard
	case IssuesScreen:
		screen = a.issues
	default:
		return false
	}
	if checker, ok := screen.(interface{ HasActiveModal() bool }); ok {
		return checker.HasActiveModal()
	}
	return false
}

func (a *App) issueDetailHostsContextHelp() bool {
	switch a.currentScreen {
	case DashboardScreen:
		if h, ok := a.dashboard.(interface{ IsIssueDetailVisible() bool }); ok {
			return h.IsIssueDetailVisible()
		}
	case IssuesScreen:
		if h, ok := a.issues.(interface{ IsIssueDetailVisible() bool }); ok {
			return h.IsIssueDetailVisible()
		}
	}
	return false
}

// Update routes keys and broadcasts data messages to both screens.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if a.help != nil {
			if msg.String() == "ctrl+c" {
				return a, tea.Quit
			}
			if msg.String() == "esc" {
				a.help = nil
				return a, nil
			}
			updatedHelp, cmd := a.help.Update(msg)
			a.help = updatedHelp.(*screens.Help)
			return a, cmd
		}

		bindings := keybindings.Current()
		if helpkeys.IsContextHelpKey(msg) && a.issueDetailHostsContextHelp() {
			a.help = screens.NewHelp(screens.HelpScopeIssueDetail)
			a.help.Update(tea.WindowSizeMsg{Width: a.width, Height: a.height})
			return a, a.help.Init()
		}

		if msg.String() == "ctrl+c" || keybindings.Is(msg.String(), bindings.Quit) {
			if msg.String() == bindings.Quit && a.currentScreenHasActiveModal() {
				return a, a.routeActiveScreenUpdate(msg)
			}
			return a, tea.Quit
		}
		if keybindings.Is(msg.String(), bindings.Help) {
			a.help = screens.NewHelp(a.currentHelpScope())
			a.help.Update(tea.WindowSizeMsg{Width: a.width, Height: a.height})
			return a, a.help.Init()
		}

		switch msg.String() {
		case "shift+tab":
			if a.currentScreenHasActiveModal() {
				return a, a.routeActiveScreenUpdate(msg)
			}
			if a.currentScreen == DashboardScreen {
				a.currentScreen = IssuesScreen
			} else {
				a.currentScreen = DashboardScreen
			}
			return a, a.activateScreen(a.currentScreen)

		case "tab":
			if a.currentScreenHasActiveModal() {
				return a, a.routeActiveScreenUpdate(msg)
			}
			if a.currentScreen == DashboardScreen {
				a.currentScreen = IssuesScreen
			} else {
				a.currentScreen = DashboardScreen
			}
			return a, a.activateScreen(a.currentScreen)
		}

		var cmd tea.Cmd
		switch a.currentScreen {
		case DashboardScreen:
			a.dashboard, cmd = a.dashboard.Update(msg)
		case IssuesScreen:
			if a.issues != nil {
				a.issues, cmd = a.issues.Update(msg)
			}
		}
		return a, cmd

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		contentHeight := a.height - styles.AppHeaderHeight - styles.AppFooterHeight
		if contentHeight < 1 {
			contentHeight = 1
		}
		constrainedMsg := tea.WindowSizeMsg{Width: msg.Width, Height: contentHeight}
		a.dashboard, _ = a.dashboard.Update(constrainedMsg)
		if a.issues != nil {
			a.issues, _ = a.issues.Update(constrainedMsg)
		}
		if a.help != nil {
			updatedHelp, _ := a.help.Update(msg)
			a.help = updatedHelp.(*screens.Help)
		}
		return a, nil
	}

	if _, ok := msg.(scheduledRefreshCheckMsg); ok {
		cmds = append(cmds, tea.Tick(1*time.Minute, func(time.Time) tea.Msg {
			return checkScheduledRefreshCmd()()
		}))
		return a, tea.Batch(cmds...)
	}

	msgType := fmt.Sprintf("%T", msg)
	isMsg := strings.HasSuffix(msgType, "Msg") && !strings.Contains(msgType, "Cmd")
	isCmd := strings.HasSuffix(msgType, "Cmd") || strings.Contains(msgType, "Cmd")

	if isMsg {
		var dashCmd, issuesCmd tea.Cmd
		a.dashboard, dashCmd = a.dashboard.Update(msg)
		if a.issues != nil {
			a.issues, issuesCmd = a.issues.Update(msg)
		}
		cmds = append(cmds, dashCmd, issuesCmd)
	} else if isCmd {
		var cmd tea.Cmd
		switch a.currentScreen {
		case DashboardScreen:
			a.dashboard, cmd = a.dashboard.Update(msg)
		case IssuesScreen:
			if a.issues != nil {
				a.issues, cmd = a.issues.Update(msg)
			}
		}
		cmds = append(cmds, cmd)
	}

	return a, tea.Batch(cmds...)
}

func (a *App) currentHelpScope() screens.HelpScope {
	if a.issueDetailHostsContextHelp() {
		return screens.HelpScopeIssueDetail
	}
	switch a.currentScreen {
	case DashboardScreen:
		return screens.HelpScopeDashboard
	case IssuesScreen:
		return screens.HelpScopeIssues
	default:
		return screens.HelpScopeAll
	}
}

// View draws header, active screen, footer.
func (a *App) View() string {
	if a.width == 0 {
		return "Initializing..."
	}
	if a.help != nil {
		return a.help.View()
	}
	header := a.renderHeader()
	var content string
	switch a.currentScreen {
	case DashboardScreen:
		content = a.dashboard.View()
	case IssuesScreen:
		if a.issues == nil {
			content = "Loading Issues..."
		} else {
			content = a.issues.View()
		}
	}
	availableHeight := a.height - styles.AppHeaderHeight - styles.AppFooterHeight
	if availableHeight < 1 {
		availableHeight = 1
	}
	contentStyle := lipgloss.NewStyle().Width(a.width).Height(availableHeight)
	content = contentStyle.Render(content)
	return lipgloss.JoinVertical(lipgloss.Left, header, content, a.renderFooter())
}

func (a *App) renderHeader() string {
	tabs := []struct {
		screen Screen
		name   string
		icon   string
		model  tea.Model
	}{
		{DashboardScreen, "Dashboard", "󰕮", a.dashboard},
		{IssuesScreen, "Issues", "󰸗", a.issues},
	}

	var renderedTabs []string
	for _, tab := range tabs {
		renderedTabs = append(renderedTabs, a.renderTabLabel(tab.screen, tab.name, tab.icon, tab.model))
	}

	title := styles.Title.Render(" Jira TUI")
	tabRow := lipgloss.JoinHorizontal(lipgloss.Top, renderedTabs...)
	return lipgloss.JoinVertical(lipgloss.Left, title, tabRow, "")
}

func (a *App) renderTabLabel(screen Screen, name, icon string, model tea.Model) string {
	label := icon + " " + name
	if loader, ok := model.(interface {
		IsTabLoading() bool
		TabSpinnerFrame() string
	}); ok && loader.IsTabLoading() {
		label = loader.TabSpinnerFrame() + name
	}

	if a.currentScreen == screen {
		return styles.ActiveTab.Render(label)
	}
	return styles.InactiveTab.Render(label)
}

func (a *App) renderFooter() string {
	help := "?: help"
	return styles.Footer.Render(
		lipgloss.NewStyle().Width(a.width).Render(help),
	)
}
