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
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// App is the root Bubble Tea model. Saved JQL views live inside one shared issue table.
type App struct {
	width     int
	height    int
	apiClient *api.Client
	dashboard tea.Model
	help      *screens.Help
}

// NewApp builds the app with a shared API client.
func NewApp() *App {
	apiClient := api.DefaultClient()
	keybindings.Load()
	return &App{
		apiClient: apiClient,
		dashboard: screens.NewDashboardWithClient(apiClient),
	}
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

// Init fetches backend config before starting the saved-query table.
func (a *App) Init() tea.Cmd {
	return fetchConfigCmd(a.apiClient)
}

func (a *App) routeActiveViewUpdate(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	a.dashboard, cmd = a.dashboard.Update(msg)
	return cmd
}

func (a *App) currentViewHasActiveModal() bool {
	if checker, ok := a.dashboard.(interface{ HasActiveModal() bool }); ok {
		return checker.HasActiveModal()
	}
	return false
}

func (a *App) issueDetailHostsContextHelp() bool {
	if checker, ok := a.dashboard.(interface{ IsIssueDetailVisible() bool }); ok {
		return checker.IsIssueDetailVisible()
	}
	return false
}

// Update routes keys and messages through the shared saved-query table.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case configFetchedMsg:
		cmds := []tea.Cmd{a.dashboard.Init(), checkScheduledRefreshCmd()}
		// Deep link (jira-tui --open ABC-123): jump straight to the issue detail.
		if key := strings.TrimSpace(os.Getenv("JIRA_TUI_OPEN_ISSUE")); key != "" {
			if opener, ok := a.dashboard.(interface{ OpenIssueByKey(string) tea.Cmd }); ok {
				cmds = append(cmds, opener.OpenIssueByKey(key))
			}
		}
		return a, tea.Batch(cmds...)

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
			if msg.String() == bindings.Quit && a.currentViewHasActiveModal() {
				return a, a.routeActiveViewUpdate(msg)
			}
			return a, tea.Quit
		}
		if keybindings.Is(msg.String(), bindings.Help) {
			a.help = screens.NewHelp(a.currentHelpScope())
			a.help.Update(tea.WindowSizeMsg{Width: a.width, Height: a.height})
			return a, a.help.Init()
		}

		return a, a.routeActiveViewUpdate(msg)

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		contentHeight := a.height - styles.AppFooterHeight
		if contentHeight < 1 {
			contentHeight = 1
		}
		constrainedMsg := tea.WindowSizeMsg{Width: msg.Width, Height: contentHeight}
		a.dashboard, _ = a.dashboard.Update(constrainedMsg)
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

	if isMsg || isCmd {
		var cmd tea.Cmd
		a.dashboard, cmd = a.dashboard.Update(msg)
		cmds = append(cmds, cmd)
	}

	return a, tea.Batch(cmds...)
}

func (a *App) currentHelpScope() screens.HelpScope {
	if a.issueDetailHostsContextHelp() {
		return screens.HelpScopeIssueDetail
	}
	return screens.HelpScopeDashboard
}

// View draws header, active screen, footer.
func (a *App) View() string {
	if a.width == 0 {
		return "Initializing..."
	}
	if a.help != nil {
		return a.help.View()
	}
	content := a.dashboard.View()
	availableHeight := a.height - styles.AppFooterHeight
	if availableHeight < 1 {
		availableHeight = 1
	}
	contentStyle := lipgloss.NewStyle().Width(a.width).Height(availableHeight)
	content = contentStyle.Render(content)
	return lipgloss.JoinVertical(lipgloss.Left, content, a.renderFooter())
}

func (a *App) renderFooter() string {
	help := "?: help"
	return styles.Footer.Render(
		lipgloss.NewStyle().Width(a.width).Render(help),
	)
}
