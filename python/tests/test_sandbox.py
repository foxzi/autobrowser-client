import pytest

from autobrowser_client.browser import binaries, service
from autobrowser_client.config import load_settings
from autobrowser_client.errors import BrowserStartError


class _FakeChromium:
    def __init__(self, error: str) -> None:
        self.calls: list[dict] = []
        self.error = error

    def launch(self, **kwargs):
        self.calls.append(kwargs)
        raise RuntimeError(self.error)

    launch_persistent_context = launch


class _FakePlaywright:
    def __init__(self, error: str) -> None:
        self.chromium = _FakeChromium(error)

    def start(self):
        return self

    def stop(self) -> None:
        pass


def _launch(
    monkeypatch, engine: str, env: dict[str, str], euid: int = 1000, error: str = "stop"
):
    fake = _FakePlaywright(error)
    monkeypatch.setattr(service, "sync_playwright", lambda: fake)
    monkeypatch.setattr(service, "_euid", lambda: euid)
    monkeypatch.setattr(binaries, "ensure_binary", lambda *a: "/bin/chrome")
    import cloakbrowser.download

    monkeypatch.setattr(cloakbrowser.download, "ensure_binary", lambda: "/bin/chrome")
    settings = load_settings(env={"AUTOBROWSER_BROWSER_ENGINE": engine, **env})
    session = service.BrowserSession("s1", settings)
    with pytest.raises(BrowserStartError) as exc:
        session._start()
    return fake.chromium.calls, str(exc.value)


@pytest.mark.parametrize(
    "engine", ["patchright", "cloakbrowser", "clearcote", "fingerprint-chromium"]
)
@pytest.mark.parametrize(
    "env,euid,sandboxed",
    [
        ({}, 1000, True),
        ({"AUTOBROWSER_BROWSER_SANDBOX": "false"}, 1000, False),
        ({}, 0, False),
        ({"AUTOBROWSER_BROWSER_SANDBOX": "false"}, 0, False),
    ],
)
def test_launch_sandbox(monkeypatch, engine, env, euid, sandboxed):
    calls, _ = _launch(monkeypatch, engine, env, euid)
    assert calls
    for kwargs in calls:
        # Playwright adds --no-sandbox once when chromium_sandbox is False
        assert kwargs["chromium_sandbox"] is sandboxed
        assert "--no-sandbox" not in (kwargs.get("args") or [])


def test_user_no_sandbox_kept(monkeypatch):
    # launchArgs are passed as they are, even with the sandbox on
    calls, _ = _launch(monkeypatch, "cloakbrowser", {})
    assert "--no-sandbox" not in calls[0]["args"]
    fake = _FakePlaywright("stop")
    monkeypatch.setattr(service, "sync_playwright", lambda: fake)
    settings = load_settings(
        overrides={"browser": {"launchArgs": ["--no-sandbox"]}},
        env={"AUTOBROWSER_BROWSER_ENGINE": "cloakbrowser"},
    )
    with pytest.raises(BrowserStartError):
        service.BrowserSession("s2", settings)._start()
    assert fake.chromium.calls[0]["args"].count("--no-sandbox") == 1


def test_no_usable_sandbox_hint(monkeypatch):
    _, msg = _launch(
        monkeypatch,
        "clearcote",
        {},
        error="FATAL:zygote_host_impl_linux.cc(128)] No usable sandbox!",
    )
    assert msg.endswith("\n" + service.SANDBOX_HINT)
    _, msg = _launch(
        monkeypatch, "clearcote", {}, error="The SUID sandbox helper binary was found, but is not configured correctly."
    )
    assert msg.endswith("\n" + service.SANDBOX_HINT)
    _, msg = _launch(monkeypatch, "clearcote", {})
    assert msg == "stop"


def test_root_warning_once(monkeypatch, caplog):
    monkeypatch.setattr(service, "_root_warned", False)
    assert service._no_sandbox(True, 0)
    assert service._no_sandbox(True, 0)
    assert not service._no_sandbox(True, 1000)
    assert service._no_sandbox(False, 1000)
    assert service._no_sandbox(True, None) is False
    assert sum("Running as root" in r.message for r in caplog.records) == 1
