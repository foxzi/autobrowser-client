"""Pinned browser builds for the clearcote and fingerprint-chromium engines.

Both accept the cloakbrowser flags --fingerprint and --fingerprint-platform,
but take timezone and locale as --timezone and --accept-lang.
"""

from __future__ import annotations

import hashlib
import logging
import os
import platform
import random
import shutil
import tarfile
import tempfile
import urllib.request
import zipfile
from pathlib import Path

from autobrowser_client.config import FingerprintOptions
from autobrowser_client.errors import BrowserStartError

logger = logging.getLogger(__name__)

# Playwright defaults dropped for these builds, as for cloakbrowser
IGNORE_DEFAULT_ARGS = ["--enable-automation", "--enable-unsafe-swiftshader"]

# engine -> pinned release; assets map a platform tag to (file name, sha256).
# checksums: upstream checksum file whose entry must match the pinned sha256.
ENGINES: dict[str, dict] = {
    "clearcote": {
        "version": "151.0.7922.108",
        "base": "https://github.com/clearcotelabs/clearcote-browser/releases/download/v0.1.0-pre.26",
        "checksums": "SHA256SUMS.txt",
        "assets": {
            "linux-x64": (
                "clearcote-151.0.7922.108-linux-x64.tar.xz",
                "6c06f95783410d09799828b93f7bb26ac8174354b87f580827c8bcf1f2226b7e",
            ),
            "linux-arm64": (
                "clearcote-151.0.7922.108-linux-arm64.tar.xz",
                "61a230e24de91128b96587790d6b974a8dfab95b2c8ff3be33023824d844b61d",
            ),
            "windows-x64": (
                "clearcote-151.0.7922.108-windows-x64.zip",
                "a3e3455c4c2da6187c9224563d99651a0cfd1a2bac5f70c2f9a19366c4c541cd",
            ),
        },
    },
    "fingerprint-chromium": {
        "version": "150.0.7871.186",
        "base": "https://github.com/adryfish/fingerprint-chromium/releases/download/150.0.7871.186",
        "checksums": None,  # upstream publishes no checksums
        "assets": {
            "linux-x64": (
                "ungoogled-chromium-150.0.7871.186-1-x86_64_linux.tar.xz",
                "48eff860053efd9ad498d51370f0a1f59f983df39c02a72ad2a8682cdead4055",
            ),
            "windows-x64": (
                "ungoogled-chromium_150.0.7871.186-1.1_windows_x64.zip",
                "4d549c326e51ebbabf562fd365eb5380d9d4a81200da2c60f075c688d9a77e03",
            ),
        },
    },
}

_PLATFORMS = {
    ("Linux", "x86_64"): "linux-x64",
    ("Linux", "aarch64"): "linux-arm64",
    ("Windows", "AMD64"): "windows-x64",
    ("Windows", "x86_64"): "windows-x64",
}


def platform_tag() -> str:
    system, machine = platform.system(), platform.machine()
    return _PLATFORMS.get((system, machine), f"{system.lower()}-{machine.lower()}")


def cache_dir() -> Path:
    return Path.home() / ".autobrowser" / "browsers"


def binary_path(engine: str) -> Path:
    exe = "chrome.exe" if platform.system() == "Windows" else "chrome"
    return cache_dir() / f"{engine}-{ENGINES[engine]['version']}" / exe


def ensure_binary(engine: str, executable_path: str | None = None) -> str:
    """Path of the engine browser; downloads and verifies the pinned build when missing."""
    if executable_path:
        if not Path(executable_path).exists():
            raise BrowserStartError(
                f"browser.executablePath does not exist: {executable_path}"
            )
        return executable_path
    spec = ENGINES[engine]
    tag = platform_tag()
    if tag not in spec["assets"]:
        raise BrowserStartError(
            f"{engine} is not available for {tag}; set browser.executablePath to a local build"
        )
    binary = binary_path(engine)
    if binary.exists():
        return str(binary)

    name, sha = spec["assets"][tag]
    binary.parent.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=binary.parent.parent) as tmp:
        archive = Path(tmp) / name
        logger.info("Downloading %s %s", engine, f"{spec['base']}/{name}")
        _download(f"{spec['base']}/{name}", archive)
        verify_checksum(archive, sha)
        if spec["checksums"]:
            sums = urllib.request.urlopen(
                f"{spec['base']}/{spec['checksums']}", timeout=60
            ).read()
            check_listed(sums.decode(), name, sha)
        staging = Path(tmp) / "x"
        extract(archive, staging)
        staged = staging / binary.name
        if not staged.exists():
            raise BrowserStartError(f"{binary.name} not found in {name}")
        staged.chmod(staged.stat().st_mode | 0o755)
        try:
            os.rename(staging, binary.parent)
        except OSError:
            if not binary.exists():  # keep a complete install made concurrently
                raise
    logger.info("Binary ready: %s", binary)
    return str(binary)


def _download(url: str, dest: Path) -> None:
    with urllib.request.urlopen(url, timeout=60) as resp, open(dest, "wb") as f:
        shutil.copyfileobj(resp, f, 1 << 20)


def verify_checksum(path: Path, expected: str) -> None:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    if h.hexdigest() != expected:
        raise BrowserStartError(
            f"Checksum verification failed for {path.name}: expected {expected}, got {h.hexdigest()}"
        )


def check_listed(sums: str, name: str, expected: str) -> None:
    """The upstream checksum file must list name with the pinned sha256."""
    for line in sums.splitlines():
        parts = line.split()
        if len(parts) == 2 and parts[1].lstrip("*") == name:
            if parts[0].lower() != expected:
                raise BrowserStartError(
                    f"{name}: upstream checksum {parts[0]} differs from pinned {expected}"
                )
            return
    raise BrowserStartError(f"{name} is not listed in the upstream checksums")


def extract(archive: Path, dest: Path) -> None:
    """Unpack .tar.xz/.zip into dest and flatten a single top-level directory."""
    dest.mkdir()
    if archive.name.endswith(".zip"):
        with zipfile.ZipFile(archive) as z:
            z.extractall(dest)
    else:
        with tarfile.open(archive, "r:xz") as t:
            # the extraction filter exists from Python 3.11.4
            if hasattr(tarfile, "tar_filter"):
                t.extractall(dest, filter="tar")
            else:
                t.extractall(dest)
    entries = list(dest.iterdir())
    if len(entries) == 1 and entries[0].is_dir():
        inner = entries[0]
        for child in inner.iterdir():
            child.rename(dest / child.name)
        inner.rmdir()


def build_args(
    extra: list[str],
    headless: bool,
    timezone: str | None = None,
    locale: str | None = None,
) -> list[str]:
    """Defaults < extra < timezone/locale, deduplicated by the text before "=".

    --no-sandbox is left out: Playwright adds it according to browser.sandbox.
    """
    seen: dict[str, str] = {}

    def put(arg: str) -> None:
        seen[arg.split("=", 1)[0]] = arg

    put(f"--fingerprint={random.randint(10000, 99999)}")
    put(
        "--fingerprint-platform="
        + ("macos" if platform.system() == "Darwin" else "windows")
    )
    if not headless or platform.system() == "Windows":
        put("--ignore-gpu-blocklist")
    for arg in extra:
        put(arg)
    if timezone:
        put(f"--timezone={timezone}")
    if locale:
        put(f"--accept-lang={locale}")
    return list(seen.values())


# (config key, FingerprintOptions field, switch, switch on fingerprint-chromium or None)
_FINGERPRINT_OPTIONS = [
    ("hardwareConcurrency", "hardware_concurrency", "--fingerprint-hardware-concurrency", "--fingerprint-hardware-concurrency"),
    ("deviceMemory", "device_memory", "--fingerprint-device-memory", "--fingerprint-memory"),
    ("brand", "brand", "--fingerprint-brand", "--fingerprint-brand"),
    ("brandVersion", "brand_version", "--fingerprint-brand-version", "--fingerprint-brand-version"),
    ("platformVersion", "platform_version", "--fingerprint-platform-version", "--fingerprint-platform-version"),
    ("screenWidth", "screen_width", "--fingerprint-screen-width", None),
    ("screenHeight", "screen_height", "--fingerprint-screen-height", None),
    ("gpuVendor", "gpu_vendor", "--fingerprint-gpu-vendor", None),
    ("gpuRenderer", "gpu_renderer", "--fingerprint-gpu-renderer", None),
]
_warned_options: set[tuple[str, str]] = set()


def fingerprint_option_args(engine: str, options: FingerprintOptions) -> list[str]:
    """--switch=value for each set browser.fingerprintOptions entry the engine supports.

    An unsupported entry (patchright: all) is skipped with a warning, once per process.
    """
    args: list[str] = []
    for key, field, switch, fpc_switch in _FINGERPRINT_OPTIONS:
        value = getattr(options, field)
        if value is None:
            continue
        name = {
            "fingerprint-chromium": fpc_switch,
            "clearcote": switch,
            "cloakbrowser": switch,
        }.get(engine)
        if name is None:
            if (engine, key) not in _warned_options:
                _warned_options.add((engine, key))
                logger.warning(
                    "browser.fingerprintOptions.%s is not supported by %s, ignored", key, engine
                )
            continue
        args.append(f"{name}={value}")
    return args


def apply_gpu_options(fp_config, engine: str, options: FingerprintOptions):
    """Return fp_config with the WebGL vendor/renderer of gpuVendor/gpuRenderer.

    The JS fingerprint (a profile's fingerprint.json) overrides WebGL, so it would hide
    the engine's --fingerprint-gpu-* switches. Only for engines that got those switches;
    the saved fingerprint.json is not changed.
    """
    args = fingerprint_option_args(engine, options)
    update = {}
    if options.gpu_vendor is not None and f"--fingerprint-gpu-vendor={options.gpu_vendor}" in args:
        update["webgl_vendor"] = options.gpu_vendor
    if options.gpu_renderer is not None and f"--fingerprint-gpu-renderer={options.gpu_renderer}" in args:
        update["webgl_renderer"] = options.gpu_renderer
    return fp_config.model_copy(update=update) if update else fp_config
