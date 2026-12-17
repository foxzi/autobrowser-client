package cloak

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// chromeCandidates are the standard install paths of Google Chrome and
// Chromium per OS; on Linux the names are looked up in PATH.
func chromeCandidates(goos, home string) []string {
	switch goos {
	case "darwin":
		var out []string
		for _, root := range []string{"/Applications", filepath.Join(home, "Applications")} {
			out = append(out,
				filepath.Join(root, "Google Chrome.app/Contents/MacOS/Google Chrome"),
				filepath.Join(root, "Chromium.app/Contents/MacOS/Chromium"))
		}
		return out
	case "windows":
		var out []string
		for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
			if dir := os.Getenv(env); dir != "" {
				out = append(out,
					filepath.Join(dir, `Google\Chrome\Application\chrome.exe`),
					filepath.Join(dir, `Chromium\Application\chrome.exe`))
			}
		}
		return out
	}
	return []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"}
}

// FindChrome returns the system Google Chrome or Chromium for the chrome engine.
func FindChrome() (string, error) {
	home, _ := os.UserHomeDir()
	for _, c := range chromeCandidates(runtime.GOOS, home) {
		if !filepath.IsAbs(c) {
			if p, err := exec.LookPath(c); err == nil {
				return p, nil
			}
			continue
		}
		if exists(c) {
			return c, nil
		}
	}
	return "", fmt.Errorf("Google Chrome or Chromium not found for browser.engine=chrome; " +
		"install Google Chrome (https://www.google.com/chrome/) or set browser.executablePath " +
		"(AUTOBROWSER_BROWSER_EXECUTABLE_PATH) to the browser executable")
}
