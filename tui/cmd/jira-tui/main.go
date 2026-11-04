package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/jira"
	"github.com/vimcity/jira-dash/internal/logging"
	"github.com/vimcity/jira-dash/internal/server"
	"github.com/vimcity/jira-dash/internal/ui"
)

func main() {
	config.LoadDotEnv()

	if err := logging.InitDebugLog(); err != nil {
		fmt.Printf("Warning: failed to initialize debug log: %v\n", err)
	}
	defer logging.CloseDebugLog()

	logging.DebugLog("TUI Starting up")

	if err := maybeStartEmbeddedServer(); err != nil {
		log.Printf("embedded server: %v", err)
	}

	app := ui.NewApp()
	logging.DebugLog("App created, starting Tea program")

	p := tea.NewProgram(
		app,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running app: %v\n", err)
		logging.DebugLog("Error running app: %v", err)
		os.Exit(1)
	}
	logging.DebugLog("TUI exiting normally")
}

// maybeStartEmbeddedServer starts the Go REST API on localhost when JIRA_BACKEND_URL is not set.
func maybeStartEmbeddedServer() error {
	if os.Getenv("JIRA_BACKEND_URL") != "" {
		return nil
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	jc := jira.NewClient(cfg)
	h := server.New(jc, cfg)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: h}
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("embedded http server: %v", err)
		}
	}()
	base := "http://" + ln.Addr().String()
	if err := os.Setenv("JIRA_BACKEND_URL", base); err != nil {
		return err
	}
	log.Printf("embedded Jira API: %s (set JIRA_BACKEND_URL to use an external backend instead)", base)
	return nil
}
