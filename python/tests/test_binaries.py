import hashlib
import io
import tarfile

import pytest

from autobrowser_client.browser import binaries
from autobrowser_client.config import load_settings
from autobrowser_client.errors import BrowserStartError, ConfigError


def test_engine_and_executable_path_from_env():
    s = load_settings(
        env={
            "AUTOBROWSER_BROWSER_ENGINE": "clearcote",
            "AUTOBROWSER_BROWSER_EXECUTABLE_PATH": "/opt/cc/chrome",
        }
    )
    assert s.browser.engine == "clearcote"
    assert s.browser.executable_path == "/opt/cc/chrome"
    s = load_settings(
        overrides={
            "browser": {"engine": "fingerprint-chromium", "executablePath": "/x"}
        },
        env={},
    )
    assert s.browser.engine == "fingerprint-chromium"
    assert s.browser.executable_path == "/x"
    with pytest.raises(ConfigError):
        load_settings(overrides={"browser": {"engine": "firefox"}}, env={})


def test_build_args_maps_geo_to_timezone_and_accept_lang():
    args = binaries.build_args(
        ["--fingerprint=42", "--fingerprint-platform=linux"],
        True,
        "Europe/Berlin",
        "de-DE",
    )
    assert "--no-sandbox" not in args
    assert "--fingerprint=42" in args
    assert "--fingerprint-platform=linux" in args
    assert "--timezone=Europe/Berlin" in args
    assert "--accept-lang=de-DE" in args
    assert not any(
        a.startswith(("--fingerprint-timezone", "--fingerprint-locale", "--lang"))
        for a in args
    )
    assert "--ignore-gpu-blocklist" not in args
    assert "--ignore-gpu-blocklist" in binaries.build_args([], False)


def _fake_archive(tmp_path):
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode="w:xz") as t:
        data = b"#!/bin/sh\n"
        info = tarfile.TarInfo("build-1/chrome")
        info.size = len(data)
        info.mode = 0o755
        t.addfile(info, io.BytesIO(data))
    path = tmp_path / "build.tar.xz"
    path.write_bytes(buf.getvalue())
    return path, hashlib.sha256(buf.getvalue()).hexdigest()


def test_checksum_and_extract(tmp_path):
    archive, sha = _fake_archive(tmp_path)
    binaries.verify_checksum(archive, sha)
    with pytest.raises(BrowserStartError, match="Checksum"):
        binaries.verify_checksum(archive, "0" * 64)
    binaries.check_listed(f"{sha}  build.tar.xz\n", "build.tar.xz", sha)
    with pytest.raises(BrowserStartError, match="differs"):
        binaries.check_listed(f"{'1' * 64}  build.tar.xz\n", "build.tar.xz", sha)
    with pytest.raises(BrowserStartError, match="not listed"):
        binaries.check_listed("", "build.tar.xz", sha)
    binaries.extract(archive, tmp_path / "x")
    assert (tmp_path / "x" / "chrome").read_bytes() == b"#!/bin/sh\n"


def test_ensure_binary(tmp_path, monkeypatch):
    archive, sha = _fake_archive(tmp_path)
    monkeypatch.setattr(binaries, "cache_dir", lambda: tmp_path / "cache")
    monkeypatch.setattr(binaries, "platform_tag", lambda: "linux-x64")
    monkeypatch.setattr(binaries.platform, "system", lambda: "Linux")
    monkeypatch.setitem(
        binaries.ENGINES,
        "fingerprint-chromium",
        {
            "version": "1.0",
            "base": "http://x",
            "checksums": None,
            "assets": {"linux-x64": ("build.tar.xz", sha)},
        },
    )
    monkeypatch.setattr(
        binaries, "_download", lambda url, dest: dest.write_bytes(archive.read_bytes())
    )
    path = binaries.ensure_binary("fingerprint-chromium")
    assert path == str(tmp_path / "cache" / "fingerprint-chromium-1.0" / "chrome")
    assert binaries.ensure_binary("fingerprint-chromium") == path  # cached

    assert binaries.ensure_binary("clearcote", path) == path
    with pytest.raises(BrowserStartError, match="does not exist"):
        binaries.ensure_binary("clearcote", str(tmp_path / "missing"))
    monkeypatch.setattr(binaries, "platform_tag", lambda: "darwin-arm64")
    with pytest.raises(BrowserStartError, match="not available for darwin-arm64"):
        binaries.ensure_binary("clearcote")
