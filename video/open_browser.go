package video

import (
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/xylecara/xgem/configs"
)

var ErrUnsupportedBrowser = errors.New("Browser unsupported or configs not initialized yet")

type BrowserConfig struct {
	Browser string
}

// Returns a string so that video player can delete the temporary profile directory
// after typing exit, Cmd is also used in the exit to kill the process.
func (c *BrowserConfig) OpenBrowser(userConfigs configs.Configs) (*exec.Cmd, string, error) {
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
		cmd, err = firefoxStartup(profileDir, parsed)
		if err != nil {
			return nil, "", err
		}

	case "chrome", "edge", "ms-edge", "brave":
		browserBin, err := c.osChromiumPathFinder()
		if err != nil {
			return nil, "", err
		}

		cmd, err = chromiumStartup(browserBin, profileDir, parsed)
		if err != nil {
			return nil, "", err
		}

	case "custom":
		cmd = exec.Command(userConfigs.CustomBrowserPath)
	
	default:
		return nil, "", ErrUnsupportedBrowser
	}

	if err := cmd.Start(); err != nil {
		return nil, "", err
	}
	

	return cmd, profileDir, nil
}

// Chromium OS helper function
func (b *BrowserConfig) osChromiumPathFinder() (string, error) {
	switch runtime.GOOS {
	case "windows":
		switch strings.ToLower(b.Browser) {
			case "chrome":
				return "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe", nil
				
			case "ms-edge", "edge":
				return "C:\\Program Files\\Microsoft\\Edge\\Application\\msedge.exe", nil
			
			case "brave":
				return "C:\\Program Files\\BraveSoftware\\Brave-Browser\\Application\\brave.exe", nil

			default:
				return "", ErrUnsupportedBrowser
		}

	case "darwin":
		switch strings.ToLower(b.Browser) {
			case "chrome":
				return "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", nil
	
			case "ms-edge", "edge":
				return "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge", nil
			
			case "brave":
				return "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser", nil
			
			default:
				return "", ErrUnsupportedBrowser
		}

	default:
		switch strings.ToLower(b.Browser) {
			case "chrome":
				return "google-chrome", nil
	
			case "ms-edge", "edge":
				return "microsoft-edge", nil
			
			case "brave":
				return "brave-browser", nil
			
			default:
				return "", ErrUnsupportedBrowser
		}
	}
}



// Browser startups
func firefoxStartup(profileDir string, parsed *url.URL) (*exec.Cmd, error) {
	prefs := `user_pref("media.autoplay.default", 0);` + "\n"
	if err := os.WriteFile(filepath.Join(profileDir, "user.js"), []byte(prefs), 0600); err != nil {
		return nil, err
	}

	switch runtime.GOOS {
	case "windows":
	 	return exec.Command("firefox.exe", "-new-window", "--no-remote", "--profile", profileDir, parsed.String()), nil

	case "darwin":
		return exec.Command("/Applications/Firefox.app/Contents/MacOS/firefox", "-new-window", "--no-remote", "--profile", profileDir, parsed.String()), nil

	default:
		return exec.Command("firefox", "-new-window", "--no-remote", "--profile", profileDir, parsed.String()), nil

	}
}

func chromiumStartup(browserBin, profileDir string, parsed *url.URL) (*exec.Cmd, error) {
	return exec.Command(browserBin, "--user-data-dir=" + profileDir, "--autoplay-policy=no-user-gesture-required", parsed.String()), nil
}

