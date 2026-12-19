package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/profiles"
)

var profileCommand = command{name: "profile", group: groupSetup, run: profileCmd,
	usage: "[OPTIONS] SUBCOMMAND [ARGS]...",
	help:  "Create, list, copy, clear, export and import persistent profiles.",
	long: "A profile is <profiles.dir>/<name>/: the Chromium user-data dir plus fingerprint.json, profile.json,\n" +
		"extensions/ and tabs.json. Names: letters, digits, space, '.', '_', '-', up to 64\n" +
		"characters, not starting with '.'. rename, copy, delete, clear, export and\n" +
		"import --force refuse while a session uses the profile. Results are JSON.\n" +
		"-c goes before the subcommand, the other options anywhere after it.\n\n" +
		"autobrowser profile list\n" +
		"autobrowser profile copy work work2\n" +
		"autobrowser profile clear work --cookies --cache\n" +
		"autobrowser profile export work /backup/work.zip\n" +
		"autobrowser profile import /backup/work.zip work-restored\n" +
		"autobrowser profile cookies import work cookies.txt --domain example.com\n" +
		"autobrowser profile cookies export work --format netscape > cookies.txt\n" +
		"autobrowser profile proxy set work socks5://user:pass@host:1080\n" +
		"autobrowser profile proxy test work\n\n" +
		"cookies needs a headless start of the profile, so the profile must not be in use.\n" +
		"Imported session cookies become persistent for 30 days: Chromium drops session\n" +
		"cookies of a persistent profile at the next start. The format of the file is\n" +
		"detected; storageState also sets localStorage, which loads each origin.\n" +
		"A profile proxy (socks5, socks5h or http) is stored in profile.json, password in\n" +
		"plain text, mode 0600. It is used when the profile starts: --proxy and\n" +
		"session.proxy win over it, proxy none turns every proxy off; it wins over\n" +
		"the proxy of the config. export leaves the proxy user and password out unless\n" +
		"--with-secrets.",
	args: []option{
		{"", "create NAME", "", "Create an empty profile."},
		{"", "list", "", "Name, size, lock holder, extension count, last change."},
		{"", "info NAME", "", "List entry plus fingerprint and extensions."},
		{"", "rename OLD NEW", "", "Rename a profile."},
		{"", "copy SRC DST", "", "Copy without caches; the copy gets a new fingerprint."},
		{"", "delete NAME", "", "Delete a profile (asks on a terminal)."},
		{"", "clear NAME", "", "Delete cookies, cache, storage or history."},
		{"", "export NAME [FILE]", "", "Zip without caches and lock. [default FILE: NAME.zip]"},
		{"", "import FILE [NAME]", "", "Unpack a zip. [default NAME: top directory of the zip]"},
		{"", "cookies import NAME FILE", "", "Add cookies of a normal browser: cookies.txt, Cookie-Editor JSON or storageState."},
		{"", "cookies export NAME [FILE]", "", "Write the cookies as JSON or cookies.txt. [default: stdout]"},
		{"", "cookies list NAME", "", "Count the cookies per domain, without values."},
		{"", "proxy set NAME URL", "", "Store the proxy of the profile: socks5://user:pass@host:port."},
		{"", "proxy show NAME", "", "The proxy of the profile, password hidden."},
		{"", "proxy clear NAME", "", "Remove the proxy of the profile."},
		{"", "proxy test NAME", "", "Exit IP, country, timezone and latency through the proxy."},
	},
	opts: []option{
		{"-c", "--config", "<file>", "YAML/JSON config file."},
		{"-y", "--yes", "", "delete: do not ask for confirmation."},
		{"", "--cookies", "", "clear: cookies."},
		{"", "--cache", "", "clear: HTTP, code, GPU and shader caches."},
		{"", "--storage", "", "clear: Local/Session Storage, IndexedDB, Service Workers."},
		{"", "--history", "", "clear: history, visited links, favicons, sessions."},
		{"", "--all", "", "clear: all of the above."},
		{"", "--force", "", "import: replace an existing profile."},
		{"", "--with-secrets", "", "export: keep the proxy user and password in profile.json."},
		{"", "--domain", "<domain>", "cookies: only this domain and its subdomains."},
		{"", "--replace", "", "cookies import: delete the existing cookies first."},
		{"", "--format", "<json|netscape>", "cookies export. [default: json]"},
	}}

// stdin and stdinIsTTY are the confirmation input of `profile delete`.
var (
	stdin      io.Reader = os.Stdin
	stdinIsTTY           = func() bool {
		fi, err := os.Stdin.Stat()
		return err == nil && fi.Mode()&os.ModeCharDevice != 0
	}
)

// profileArgs are the positional arguments of each subcommand: required,
// then optional.
var profileArgs = map[string][2][]string{
	"create": {{"NAME"}}, "list": {}, "info": {{"NAME"}}, "rename": {{"OLD", "NEW"}},
	"copy": {{"SRC", "DST"}}, "delete": {{"NAME"}}, "clear": {{"NAME"}},
	"export": {{"NAME"}, {"FILE"}}, "import": {{"FILE"}, {"NAME"}},
}

func profileCmd(e *env) error {
	fs := newFlags(e, "profile")
	cfg := configFlag(fs)
	if err := fs.Parse(e.args); err != nil {
		return flagError(err)
	}
	if fs.NArg() == 0 {
		return &usageError{"Missing argument 'SUBCOMMAND'."}
	}
	sub := fs.Arg(0)
	if sub == "cookies" {
		return cookiesCmd(e, *cfg, fs.Args()[1:])
	}
	if sub == "proxy" {
		return proxyCmd(e, *cfg, fs.Args()[1:])
	}
	spec, ok := profileArgs[sub]
	if !ok {
		return &usageError{"No such subcommand '" + sub + "'. Use create, list, info, rename, copy, delete, clear, export, import, cookies or proxy."}
	}
	sf := newFlags(e, "profile "+sub)
	yes := sf.Bool("yes", false, "")
	sf.BoolVar(yes, "y", false, "")
	force := sf.Bool("force", false, "")
	withSecrets := sf.Bool("with-secrets", false, "")
	kinds := map[string]*bool{}
	for _, k := range append(append([]string(nil), profiles.ClearKinds...), "all") {
		kinds[k] = sf.Bool(k, false, "")
	}
	// options may follow the arguments: all of them are switches
	var flags, pos []string
	for _, a := range fs.Args()[1:] {
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
		} else {
			pos = append(pos, a)
		}
	}
	if err := sf.Parse(flags); err != nil {
		return flagError(err)
	}
	req, opt := spec[0], spec[1]
	if len(pos) < len(req) {
		return &usageError{"Missing argument '" + req[len(pos)] + "'."}
	}
	if len(pos) > len(req)+len(opt) {
		return &usageError{"Got unexpected extra argument(s) (" + strings.Join(pos[len(req)+len(opt):], " ") + ")"}
	}
	arg := func(i int) string {
		if i < len(pos) {
			return pos[i]
		}
		return ""
	}
	s, err := settingsFromOptions(*cfg, nil)
	if err != nil {
		return err
	}
	root := s.Profiles.Dir
	var res *omap.Map
	switch sub {
	case "create":
		dir, err := profiles.Create(root, arg(0))
		if err != nil {
			return err
		}
		res = omap.New("success", true, "profile", arg(0), "path", dir)
	case "list":
		res = omap.New("success", true, "profiles", profiles.List(root))
	case "info":
		info, err := profiles.Info(root, arg(0))
		if err != nil {
			return err
		}
		res = omap.New("success", true)
		for _, k := range info.Keys() {
			v, _ := info.Get(k)
			res.Set(k, v)
		}
	case "rename":
		dir, err := profiles.Rename(root, arg(0), arg(1))
		if err != nil {
			return err
		}
		res = omap.New("success", true, "profile", arg(1), "from", arg(0), "path", dir)
	case "copy":
		dir, err := profiles.Copy(root, arg(0), arg(1))
		if err != nil {
			return err
		}
		res = omap.New("success", true, "profile", arg(1), "from", arg(0), "path", dir,
			"note", "caches and fingerprint.json are not copied; a new fingerprint is generated at the first start")
	case "delete":
		if err := confirmDelete(e, root, arg(0), *yes); err != nil {
			return err
		}
		dir, err := profiles.Delete(root, arg(0))
		if err != nil {
			return err
		}
		res = omap.New("success", true, "profile", arg(0), "deleted", dir)
	case "clear":
		var list []string
		for _, k := range profiles.ClearKinds {
			if *kinds[k] || *kinds["all"] {
				list = append(list, k)
			}
		}
		if len(list) == 0 {
			return &usageError{"Choose what to clear: --cookies, --cache, --storage, --history or --all."}
		}
		removed, err := profiles.Clear(root, arg(0), list)
		if err != nil {
			return err
		}
		res = omap.New("success", true, "profile", arg(0), "cleared", list, "removed", removed)
	case "export":
		file := arg(1)
		if file == "" {
			file = arg(0) + ".zip"
		}
		n, size, err := exportProfile(root, arg(0), file, *withSecrets)
		if err != nil {
			return err
		}
		res = omap.New("success", true, "profile", arg(0), "file", file, "files", n, "sizeBytes", size)
	case "import":
		dir, err := profiles.Import(root, arg(0), arg(1), *force)
		if err != nil {
			return err
		}
		res = omap.New("success", true, "profile", filepath.Base(dir), "path", dir, "file", arg(0))
	}
	fmt.Fprintln(e.stdout, omap.Marshal(res, 2))
	return nil
}

// confirmDelete asks on a terminal; without one --yes is required.
func confirmDelete(e *env, root, name string, yes bool) error {
	if yes {
		return nil
	}
	dir, err := profiles.CheckExists(root, name)
	if err != nil {
		return err
	}
	if !stdinIsTTY() {
		return &usageError{"Refusing to delete without confirmation: add --yes."}
	}
	fmt.Fprintf(e.stderr, "Delete profile '%s' (%s)? [y/N]: ", name, dir)
	answer, _ := bufio.NewReader(stdin).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
		fmt.Fprintln(e.stderr, "Aborted.")
		return &exitStatus{1}
	}
	return nil
}

// exportProfile writes the zip next to file and renames it into place, so a
// failed export leaves no partial archive.
func exportProfile(root, name, file string, withSecrets bool) (int, int64, error) {
	tmp, err := os.CreateTemp(filepath.Dir(file), ".autobrowser-export-*.zip")
	if err != nil {
		return 0, 0, err
	}
	defer os.Remove(tmp.Name())
	n, err := profiles.Export(root, name, tmp, withSecrets)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return 0, 0, err
	}
	if err := os.Rename(tmp.Name(), file); err != nil {
		return 0, 0, err
	}
	fi, err := os.Stat(file)
	if err != nil {
		return 0, 0, err
	}
	return n, fi.Size(), nil
}
