package screens

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	osc52 "github.com/aymanbagabas/go-osc52/v2"
	tea "github.com/charmbracelet/bubbletea"
)

// OpenInBrowser returns a command to open a URL in the default browser
func OpenInBrowser(url string) tea.Cmd {
	return func() tea.Msg {
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("open", url)
		case "linux":
			cmd = exec.Command("xdg-open", url)
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		default:
			return nil
		}
		_ = cmd.Run()
		return nil
	}
}

// CopyToClipboard returns a command to copy text to the clipboard
func CopyToClipboard(text string) tea.Cmd {
	return func() tea.Msg {
		if runtime.GOOS != "windows" {
			_, _ = osc52.New(text).WriteTo(os.Stderr)
			return nil
		}

		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("pbcopy")
		case "linux":
			cmd = exec.Command("xclip", "-selection", "clipboard")
		case "windows":
			cmd = exec.Command("clip")
		default:
			return nil
		}

		pipe, err := cmd.StdinPipe()
		if err != nil {
			return nil
		}

		if err := cmd.Start(); err != nil {
			return nil
		}

		_, _ = pipe.Write([]byte(text))
		_ = pipe.Close()
		_ = cmd.Wait()

		return nil
	}
}

// ReadFromClipboard reads text from the system clipboard
func ReadFromClipboard() (string, error) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("pbpaste")
	case "linux":
		// Try xclip first, fallback to xsel
		cmd = exec.Command("xclip", "-selection", "clipboard", "-o")
	case "windows":
		cmd = exec.Command("powershell.exe", "-command", "Get-Clipboard")
	default:
		return "", fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return string(output), nil
}
