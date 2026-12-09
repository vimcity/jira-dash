package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var logFile *os.File

func InitDebugLog() error {
	stateDir := os.Getenv("XDG_STATE_HOME")
	if stateDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		stateDir = filepath.Join(home, ".local", "state")
	}
	stateDir = filepath.Join(stateDir, "jira-tui")
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(stateDir, "debug.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	logFile = file
	DebugLog("session started")
	return nil
}

func DebugLog(format string, args ...interface{}) {
	if logFile != nil {
		_, _ = fmt.Fprintf(logFile, "%s "+format+"\n", append([]interface{}{time.Now().Format(time.RFC3339)}, args...)...)
	}
}

func CloseDebugLog() error {
	if logFile == nil {
		return nil
	}
	err := logFile.Close()
	logFile = nil
	return err
}
