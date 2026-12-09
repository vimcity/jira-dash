package issue_detail

import (
	"os"
	"os/exec"
	"runtime"

	osc52 "github.com/aymanbagabas/go-osc52/v2"
	tea "github.com/charmbracelet/bubbletea"
)

// openInBrowser returns a command to open a URL in the default browser
func copyToClipboard(text string) tea.Cmd {
	return func() tea.Msg {
		if runtime.GOOS != "windows" {
			_, _ = osc52.New(text).WriteTo(os.Stderr)
			return nil
		}

		cmd := exec.Command("clip")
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

func openInBrowser(url string) tea.Cmd {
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

// openFile returns a command to open a local file in Preview (macOS) or the
// system's default viewer on Linux/Windows.
func openFile(filePath string) tea.Cmd {
	return func() tea.Msg {
		switch runtime.GOOS {
		case "darwin":
			cmd := exec.Command("open", "-a", "Preview", filePath)
			_ = cmd.Start()
			return nil
		case "linux":
			cmd := exec.Command("xdg-open", filePath)
			_ = cmd.Start()
			return nil
		case "windows":
			cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", filePath)
			_ = cmd.Start()
			return nil
		default:
			return nil
		}
	}
}
