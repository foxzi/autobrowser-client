package cloak

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// engineAsset is a pinned release file: its name and sha256.
type engineAsset struct {
	name string
	sha  string
}

// engineSpec is a pinned release of a browser built for the clearcote or
// fingerprint-chromium engine. checksums is the upstream checksum file whose
// entry must match the pinned sha256 (empty when upstream publishes none).
type engineSpec struct {
	version   string
	base      string
	checksums string
	assets    map[string]engineAsset
}

// engineSpecs mirrors ENGINES of python/autobrowser_client/browser/binaries.py.
var engineSpecs = map[string]*engineSpec{
	"clearcote": {
		version:   "151.0.7922.108",
		base:      "https://github.com/clearcotelabs/clearcote-browser/releases/download/v0.1.0-pre.26",
		checksums: "SHA256SUMS.txt",
		assets: map[string]engineAsset{
			"linux-x64": {"clearcote-151.0.7922.108-linux-x64.tar.xz",
				"6c06f95783410d09799828b93f7bb26ac8174354b87f580827c8bcf1f2226b7e"},
			"linux-arm64": {"clearcote-151.0.7922.108-linux-arm64.tar.xz",
				"61a230e24de91128b96587790d6b974a8dfab95b2c8ff3be33023824d844b61d"},
			"windows-x64": {"clearcote-151.0.7922.108-windows-x64.zip",
				"a3e3455c4c2da6187c9224563d99651a0cfd1a2bac5f70c2f9a19366c4c541cd"},
		},
	},
	"fingerprint-chromium": {
		version: "150.0.7871.186",
		base:    "https://github.com/adryfish/fingerprint-chromium/releases/download/150.0.7871.186",
		assets: map[string]engineAsset{
			"linux-x64": {"ungoogled-chromium-150.0.7871.186-1-x86_64_linux.tar.xz",
				"48eff860053efd9ad498d51370f0a1f59f983df39c02a72ad2a8682cdead4055"},
			"windows-x64": {"ungoogled-chromium_150.0.7871.186-1.1_windows_x64.zip",
				"4d549c326e51ebbabf562fd365eb5380d9d4a81200da2c60f075c688d9a77e03"},
		},
	},
}

// enginesCacheDir and engineTag are variables for tests.
var (
	enginesCacheDir = func() string {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, ".autobrowser", "browsers")
	}
	engineTag = func() string {
		switch runtime.GOOS + "/" + runtime.GOARCH {
		case "linux/amd64":
			return "linux-x64"
		case "linux/arm64":
			return "linux-arm64"
		case "windows/amd64":
			return "windows-x64"
		}
		return runtime.GOOS + "-" + runtime.GOARCH
	}
)

// EnsureEngineBinary is ensure_binary of browser/binaries.py: the path of the
// clearcote, fingerprint-chromium or chrome browser. A non-empty
// executablePath is used as is; chrome looks for the system browser; otherwise
// the pinned build is downloaded, verified and cached.
func EnsureEngineBinary(engine, executablePath string) (string, error) {
	if executablePath != "" {
		if !exists(executablePath) {
			return "", fmt.Errorf("browser.executablePath does not exist: %s", executablePath)
		}
		return executablePath, nil
	}
	if engine == "chrome" {
		return FindChrome()
	}
	spec, ok := engineSpecs[engine]
	if !ok {
		return "", fmt.Errorf("unknown browser engine: %s", engine)
	}
	tag := engineTag()
	asset, ok := spec.assets[tag]
	if !ok {
		return "", fmt.Errorf("%s is not available for %s; set browser.executablePath to a local build", engine, tag)
	}
	exe := "chrome"
	if runtime.GOOS == "windows" {
		exe = "chrome.exe"
	}
	root := enginesCacheDir()
	dir := filepath.Join(root, engine+"-"+spec.version)
	binary := filepath.Join(dir, exe)
	if exists(binary) {
		return binary, nil
	}

	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(root, "download-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	archive := filepath.Join(tmp, asset.name)
	if err := downloadFile(spec.base+"/"+asset.name, archive); err != nil {
		return "", err
	}
	// own message: verifyChecksum points at the CloakBrowser issue tracker
	if err := verifyChecksum(archive, asset.sha); err != nil {
		return "", fmt.Errorf("Checksum verification failed for %s: expected %s", asset.name, asset.sha)
	}
	if spec.checksums != "" {
		sums, err := httpGet(spec.base + "/" + spec.checksums)
		if err != nil {
			return "", err
		}
		got, ok := parseChecksums(string(sums))[asset.name]
		if !ok {
			return "", fmt.Errorf("%s is not listed in the upstream checksums", asset.name)
		}
		if got != asset.sha {
			return "", fmt.Errorf("%s: upstream checksum %s differs from pinned %s", asset.name, got, asset.sha)
		}
	}
	if err := extractArchive(archive, dir, binary); err != nil {
		return "", err
	}
	if !exists(binary) {
		return "", fmt.Errorf("%s not found in %s", exe, asset.name)
	}
	return binary, nil
}
