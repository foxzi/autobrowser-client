package cli

import (
	"fmt"

	"github.com/foxzi/autobrowser-client/go/internal/cloak"
)

var installCommand = command{name: "install", group: groupSetup, run: installCmd,
	help: "Download the browser for the configured engine.",
	long: "Engines: clearcote, fingerprint-chromium and cloakbrowser download their own Chromium build; " +
		"chrome prints the system Google Chrome it found (patchright was removed in 1.0.0). " +
		"browser.executablePath uses a local build instead.\n\n" +
		"AUTOBROWSER_BROWSER_ENGINE=clearcote autobrowser install",
	opts: []option{{"-c", "--config", "<file>", "YAML/JSON config file."}}}

func installCmd(e *env) error {
	fs := newFlags(e, "install")
	cfg := configFlag(fs)
	if err := parse(fs, e.args); err != nil {
		return err
	}
	settings, err := settingsFromOptions(*cfg, nil)
	if err != nil {
		return err
	}
	// patchright is not supported: the same error as starting a browser
	if err := settings.Validate(); err != nil {
		return err
	}
	var path string
	if settings.Browser.Engine == "cloakbrowser" {
		path, err = cloak.EnsureBinary()
	} else {
		execPath := ""
		if settings.Browser.ExecutablePath != nil {
			execPath = *settings.Browser.ExecutablePath
		}
		path, err = cloak.EnsureEngineBinary(settings.Browser.Engine, execPath)
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(e.stdout, path)
	return nil
}
