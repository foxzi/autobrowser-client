import logging

import pytest

from autobrowser_client.browser import binaries
from autobrowser_client.config import FingerprintOptions, load_settings
from autobrowser_client.errors import ConfigError

ALL = FingerprintOptions(
    hardwareConcurrency=8,
    deviceMemory=16,
    brand="Edge",
    brandVersion="140.0.3485.54",
    platformVersion="10.0.0",
    screenWidth=1920,
    screenHeight=1080,
    gpuVendor="NVIDIA",
    gpuRenderer="RTX 3060",
)


@pytest.fixture(autouse=True)
def reset_warned():
    binaries._warned_options.clear()


def test_env():
    env = {
        "AUTOBROWSER_FINGERPRINT_HARDWARE_CONCURRENCY": "8",
        "AUTOBROWSER_FINGERPRINT_DEVICE_MEMORY": "16",
        "AUTOBROWSER_FINGERPRINT_BRAND": "Edge",
        "AUTOBROWSER_FINGERPRINT_BRAND_VERSION": "140.0.3485.54",
        "AUTOBROWSER_FINGERPRINT_PLATFORM_VERSION": "10.0.0",
        "AUTOBROWSER_FINGERPRINT_SCREEN_WIDTH": "1920",
        "AUTOBROWSER_FINGERPRINT_SCREEN_HEIGHT": "1080",
        "AUTOBROWSER_FINGERPRINT_GPU_VENDOR": "NVIDIA",
        "AUTOBROWSER_FINGERPRINT_GPU_RENDERER": "RTX 3060",
    }
    assert load_settings(env=env).browser.fingerprint_options == ALL
    assert load_settings(env={}).browser.fingerprint_options == FingerprintOptions()


def test_safe_dump():
    assert load_settings(env={}).safe_dump()["browser"]["fingerprintOptions"] == {}
    s = load_settings(env={}, overrides={"browser": {"fingerprintOptions": {"brand": "Edge"}}})
    assert s.safe_dump()["browser"]["fingerprintOptions"] == {"brand": "Edge"}


@pytest.mark.parametrize(
    "options",
    [{"hardwareConcurrency": 0}, {"screenWidth": -1}, {"deviceMemory": "x"}, {"unknown": 1}],
)
def test_invalid(options):
    with pytest.raises(ConfigError):
        load_settings(env={}, overrides={"browser": {"fingerprintOptions": options}})


EXPECTED = [
    "--fingerprint-hardware-concurrency=8",
    "--fingerprint-device-memory=16",
    "--fingerprint-brand=Edge",
    "--fingerprint-brand-version=140.0.3485.54",
    "--fingerprint-platform-version=10.0.0",
    "--fingerprint-screen-width=1920",
    "--fingerprint-screen-height=1080",
    "--fingerprint-gpu-vendor=NVIDIA",
    "--fingerprint-gpu-renderer=RTX 3060",
]


@pytest.mark.parametrize("engine", ["clearcote", "cloakbrowser"])
def test_args_full_support(engine):
    assert binaries.fingerprint_option_args(engine, ALL) == EXPECTED


def test_args_fingerprint_chromium_skips_unsupported(caplog):
    with caplog.at_level(logging.WARNING):
        args = binaries.fingerprint_option_args("fingerprint-chromium", ALL)
    assert args == [
        "--fingerprint-hardware-concurrency=8",
        "--fingerprint-memory=16",
        "--fingerprint-brand=Edge",
        "--fingerprint-brand-version=140.0.3485.54",
        "--fingerprint-platform-version=10.0.0",
    ]
    assert [r.getMessage() for r in caplog.records] == [
        f"browser.fingerprintOptions.{k} is not supported by fingerprint-chromium, ignored"
        for k in ("screenWidth", "screenHeight", "gpuVendor", "gpuRenderer")
    ]


def test_args_patchright_warns_once(caplog):
    options = FingerprintOptions(brand="Edge", screenWidth=800)
    with caplog.at_level(logging.WARNING):
        assert binaries.fingerprint_option_args("patchright", options) == []
        assert binaries.fingerprint_option_args("patchright", options) == []
    assert [r.getMessage() for r in caplog.records] == [
        "browser.fingerprintOptions.brand is not supported by patchright, ignored",
        "browser.fingerprintOptions.screenWidth is not supported by patchright, ignored",
    ]


def test_args_unset():
    assert binaries.fingerprint_option_args("clearcote", FingerprintOptions()) == []


def _fp():
    from autobrowser_client.fingerprint.config import FingerprintConfig

    return FingerprintConfig(seed=1, webglVendor="V", webglRenderer="R")


@pytest.mark.parametrize("engine", ["clearcote", "cloakbrowser"])
def test_apply_gpu_options_overrides_webgl(engine):
    fp = _fp()
    out = binaries.apply_gpu_options(fp, engine, ALL)
    assert (out.webgl_vendor, out.webgl_renderer) == ("NVIDIA", "RTX 3060")
    assert (fp.webgl_vendor, fp.webgl_renderer) == ("V", "R")


def test_apply_gpu_options_partial_and_unset():
    out = binaries.apply_gpu_options(_fp(), "clearcote", FingerprintOptions(gpuRenderer="X"))
    assert (out.webgl_vendor, out.webgl_renderer) == ("V", "X")
    out = binaries.apply_gpu_options(_fp(), "clearcote", FingerprintOptions())
    assert (out.webgl_vendor, out.webgl_renderer) == ("V", "R")


@pytest.mark.parametrize("engine", ["patchright", "fingerprint-chromium"])
def test_apply_gpu_options_unsupported_engine(engine):
    out = binaries.apply_gpu_options(_fp(), engine, ALL)
    assert (out.webgl_vendor, out.webgl_renderer) == ("V", "R")
