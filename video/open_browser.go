package video

import (
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type BrowserConfig struct {
	Browser string
}

// Returns a string so that video player can delete the temporary profile directory
// after typing exit, Cmd is also used in the exit to kill the process.
func (c *BrowserConfig) OpenBrowser() (*exec.Cmd, string, error) {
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
	switch strings.ToLower(c.Browser) {
	case "firefox":
		var err error
		cmd, err = firefoxStartup(profileDir, parsed)
		if err != nil {
			return nil, "", err
		}
	default:
		err := errors.New("Browser unsupported or configs not initialized yet")
		return nil, "", err
	}

	if err := cmd.Start(); err != nil {
		return nil, "", err
	}
	

	return cmd, profileDir, nil
}

func firefoxStartup(profileDir string, parsed *url.URL) (*exec.Cmd, error) {
	prefs := `user_pref("media.autoplay.default", 0);` + "\n"
	if err := os.WriteFile(filepath.Join(profileDir, "user.js"), []byte(prefs), 0600); err != nil {
		return nil, err
	}

	switch runtime.GOOS {
	case "windows":
	 	return exec.Command("firefox.exe", "-new-window", "--no-remote", "--profile", profileDir, parsed.String()), nil

	case "darwin":
		return exec.Command("open", "-a", "Firefox", "-new-window", "--no-remote", "--profile", profileDir, parsed.String()), nil

	default:
		return exec.Command("firefox", "-new-window", "--no-remote", "--profile", profileDir, parsed.String()), nil

	}
}
