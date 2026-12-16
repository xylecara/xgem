package video

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Returns a string so that video player can delete the temporary profile directory
// after typing exit, Cmd is also used in the exit to kill the process.
func OpenBrowser() (*exec.Cmd, string, error) {
	profileDir, err := os.MkdirTemp("", "browser-*")
	if err != nil {
		return nil, "", err
	}

	prefs := `user_pref("media.autoplay.default", 0);` + "\n"
	if err := os.WriteFile(filepath.Join(profileDir, "user.js"), []byte(prefs), 0600); err != nil {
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
