package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/foxzi/autobrowser-client/go/internal/extensions"
	"github.com/foxzi/autobrowser-client/go/internal/profiles"
)

var extensionCommand = command{name: "extension", group: groupSetup, run: extensionCmd,
	usage: "[OPTIONS] add|list|remove PROFILE [SOURCE|NAME]",
	help:  "Add, list or remove the Chrome extensions of a profile.",
	long: "Extensions live in <profiles.dir>/<profile>/extensions/<name>/ and load on every\n" +
		"session started with the profile. SOURCE is an unpacked directory, a .crx file,\n" +
		"a Chrome Web Store ID or a Web Store URL. Options go before the subcommand.\n" +
		"Google Chrome (engine chrome) does not load extensions from the command line.\n\n" +
		"autobrowser extension add work ./my-extension\n" +
		"autobrowser extension add work ddkjiahejlhfcafbddmgiahcphecmpfh\n" +
		"autobrowser extension list work\n" +
		"autobrowser extension remove work ddkjiahejlhfcafbddmgiahcphecmpfh",
	args: []option{
		{"", "add PROFILE SOURCE", "", "Install or replace an extension."},
		{"", "list PROFILE", "", "List the installed extensions."},
		{"", "remove PROFILE NAME", "", "Delete an extension."},
	},
	opts: []option{{"-c", "--config", "<file>", "YAML/JSON config file."}}}

func extensionCmd(e *env) error {
	fs := newFlags(e, "extension")
	cfg := configFlag(fs)
	if err := fs.Parse(e.args); err != nil {
		return flagError(err)
	}
	if fs.NArg() == 0 {
		return &usageError{"Missing argument 'add|list|remove'."}
	}
	sub, rest := fs.Arg(0), fs.Args()[1:]
	names := map[string][]string{"add": {"PROFILE", "SOURCE"}, "list": {"PROFILE"}, "remove": {"PROFILE", "NAME"}}[sub]
	if names == nil {
		return &usageError{"No such subcommand '" + sub + "'. Use add, list or remove."}
	}
	args, err := parsePositional(newFlags(e, "extension"), rest, names...)
	if err != nil {
		return err
	}
	s, err := settingsFromOptions(*cfg, nil)
	if err != nil {
		return err
	}
	profile := args[0]
	if err := profiles.ValidateName(profile); err != nil {
		return err
	}
	if sub == "add" {
		if err := os.MkdirAll(filepath.Join(s.Profiles.Dir, profile), 0o755); err != nil {
			return err
		}
	}
	dir, err := profiles.CheckExists(s.Profiles.Dir, profile)
	if err != nil {
		return err
	}
	if sub == "list" {
		for _, x := range extensions.List(dir) {
			fmt.Fprintf(e.stdout, "%s\t%s\t%s\n", x.Name, x.Version, x.Title)
		}
		return nil
	}
	// a running session reads the folder only at start; refuse while it runs
	lock := profiles.NewLock(dir)
	if err := lock.Acquire(); err != nil {
		return err
	}
	defer lock.Release()
	if sub == "remove" {
		if err := extensions.Remove(dir, args[1]); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "Removed extension '%s' from profile '%s'\n", args[1], profile)
		return nil
	}
	x, err := extensions.Add(dir, args[1])
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "Added extension '%s' (%s %s) to profile '%s': %s\n", x.Name, x.Title, x.Version, profile, x.Path)
	return nil
}
