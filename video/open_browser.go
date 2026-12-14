package video

import (
	"net/url"
	"os"
	"os/exec"
	"runtime"
)

func OpenBrowser() (*exec.Cmd, string, error) {
	profileDir, err := os.MkdirTemp("", "browser-*")
	if err != nil {
		return nil, "", err
	}

	rawURL := "http://localhost:4321/"
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return nil, "", err
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("firefox.exe", "-new-window", "--no-remote", "--profile", profileDir, parsed.String())

	case "darwin":
		cmd = exec.Command("open", "-a", "Firefox", "-new-window", "--no-remote", "--profile", profileDir, parsed.String())

	default:
		cmd = exec.Command("firefox", "-new-window", "--no-remote", "--profile", profileDir, parsed.String())

	}

	return cmd, profileDir, cmd.Start()
}
