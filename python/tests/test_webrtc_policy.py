import json

from autobrowser_client.browser.service import webrtc_policy, write_webrtc_policy
from autobrowser_client.config import load_settings


def test_webrtc_policy_explicit_wins_over_proxy():
    s = load_settings(
        env={},
        overrides={"browser": {"webrtcPolicy": "default"}, "proxy": {"enabled": True, "host": "h"}},
    )
    assert webrtc_policy(s) == "default"


def test_webrtc_policy_proxy_default():
    s = load_settings(env={}, overrides={"proxy": {"enabled": True, "host": "h"}})
    assert webrtc_policy(s) == "disable_non_proxied_udp"


def test_webrtc_policy_none():
    assert webrtc_policy(load_settings(env={})) is None


def test_write_webrtc_policy_merges_existing(tmp_path):
    prefs = tmp_path / "Default" / "Preferences"
    prefs.parent.mkdir()
    prefs.write_text(json.dumps({"a": 1, "webrtc": {"x": 2, "ip_handling_policy": "default"}}))
    write_webrtc_policy(tmp_path, "disable_non_proxied_udp")
    assert json.loads(prefs.read_text()) == {
        "a": 1,
        "webrtc": {"x": 2, "ip_handling_policy": "disable_non_proxied_udp"},
    }


def test_write_webrtc_policy_fresh_and_invalid_json(tmp_path):
    write_webrtc_policy(tmp_path, "default")
    prefs = tmp_path / "Default" / "Preferences"
    assert json.loads(prefs.read_text()) == {"webrtc": {"ip_handling_policy": "default"}}
    prefs.write_text("[1, 2")
    write_webrtc_policy(tmp_path, "default_public_interface_only")
    assert json.loads(prefs.read_text()) == {
        "webrtc": {"ip_handling_policy": "default_public_interface_only"}
    }
