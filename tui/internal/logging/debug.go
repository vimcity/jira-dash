package logging

import (
	"os"
)

var logFile *os.File

// InitDebugLog initializes the debug log file
func InitDebugLog() error {
	// Debug logging disabled - no-op
	return nil
}

// DebugLog writes a debug message to the log file
func DebugLog(format string, args ...interface{}) {
	// Debug logging disabled - no-op
	return
}

// CloseDebugLog closes the debug log file
func CloseDebugLog() error {
	if logFile != nil {
		return logFile.Close()
	}
	return nil
}
