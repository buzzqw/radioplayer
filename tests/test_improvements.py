"""Regression tests for hardening: config, threading, IPC and metadata."""

import os
import threading
from unittest.mock import patch

import pytest

from radioplayer import config as config_module
from radioplayer.config import get_config_dir, sanitize_config
from radioplayer.m3u import M3UParser
from radioplayer.metadata import parse_stream_title
from radioplayer.models import RadioStation, UpdateFlags
from radioplayer.mpv_controller import MPVNotFoundError, get_socket_path
from radioplayer.player import RadioPlayer


@pytest.fixture
def player(monkeypatch):
    """Istanza minima, senza filesystem/MPV reali."""
    cfg = config_module.DEFAULT_CONFIG.copy()
    monkeypatch.setattr("radioplayer.player.load_config", lambda: cfg)
    monkeypatch.setattr("radioplayer.player.save_config", lambda cfg: None)
    monkeypatch.setattr(
        "radioplayer.player.MetadataHistory.load", lambda self, path: None
    )
    monkeypatch.setattr(RadioPlayer, "_check_mpv", lambda self: True)
    p = RadioPlayer(use_rich=False)
    p.stations = [RadioStation("Radio A", "http://a/1")]
    return p


class TestConfig:
    def test_sanitize_rejects_unexpected_types(self):
        result = sanitize_config({
            "volume": "non-un-numero",
            "favorites": "non-una-lista",
            "auto_reconnect": False,
            "last_station": 123,
            "eq_preset_idx": -5,
        })
        assert result["volume"] == 50
        assert result["favorites"] == []
        assert result["auto_reconnect"] is False
        assert result["last_station"] is None
        assert result["eq_preset_idx"] == 0

    def test_sanitize_keeps_valid_values(self):
        result = sanitize_config({
            "volume": 73,
            "favorites": ["http://a/1", ""],
            "auto_reconnect": True,
        })
        assert result["volume"] == 73
        assert result["favorites"] == ["http://a/1"]
        assert result["auto_reconnect"] is True

    def test_config_dir_follows_platform(self, monkeypatch):
        monkeypatch.setattr(config_module.platform, "system", lambda: "Windows")
        monkeypatch.setenv("APPDATA", "/tmp/appdata-test")
        assert get_config_dir().as_posix() == "/tmp/appdata-test/radioplayer"

        monkeypatch.setattr(config_module.platform, "system", lambda: "Darwin")
        assert get_config_dir().as_posix().endswith("Library/Application Support/radioplayer")

        monkeypatch.setattr(config_module.platform, "system", lambda: "Linux")
        monkeypatch.setenv("XDG_CONFIG_HOME", "/tmp/xdg-test")
        assert get_config_dir().as_posix() == "/tmp/xdg-test/radioplayer"


class TestMPV:
    def test_missing_mpv_raises_instead_of_exiting(self, monkeypatch):
        monkeypatch.setattr("radioplayer.player.load_config", lambda: {})
        monkeypatch.setattr("radioplayer.player.save_config", lambda cfg: None)
        monkeypatch.setattr(
            "radioplayer.player.MetadataHistory.load", lambda self, path: None
        )
        monkeypatch.setattr(RadioPlayer, "_check_mpv", lambda self: False)
        with pytest.raises(MPVNotFoundError, match="MPV non installato"):
            RadioPlayer(use_rich=False)

    def test_socket_path_is_unique_per_process(self, monkeypatch):
        monkeypatch.setattr("radioplayer.mpv_controller.platform.system", lambda: "Linux")
        assert str(os.getpid()) in get_socket_path()

        monkeypatch.setattr("radioplayer.mpv_controller.platform.system", lambda: "Windows")
        assert str(os.getpid()) in get_socket_path()


class TestUpdateFlags:
    def test_mark_updates_is_thread_safe(self, player):
        player.pending_updates = UpdateFlags.NONE
        flags = (UpdateFlags.SONG, UpdateFlags.STATUS, UpdateFlags.TIMER)

        def worker(flag):
            for _ in range(200):
                player._mark_updates(flag)

        threads = [threading.Thread(target=worker, args=(flag,)) for flag in flags]
        for thread in threads:
            thread.start()
        for thread in threads:
            thread.join()

        assert player.pending_updates == (
            UpdateFlags.SONG | UpdateFlags.STATUS | UpdateFlags.TIMER
        )

    def test_clear_preserves_flags_added_after_snapshot(self, player):
        player.pending_updates = UpdateFlags.NONE
        player._mark_updates(UpdateFlags.STATUS)
        snapshot = player.pending_updates
        player._mark_updates(UpdateFlags.SONG)
        player._clear_updates(snapshot)
        assert player.pending_updates == UpdateFlags.SONG


class TestReconnect:
    def test_disabled_and_attempt_cap(self, player):
        player.auto_reconnect = False
        assert player._reconnect_stream(player._play_generation) is False

        player.auto_reconnect = True
        player._reconnect_attempts = 5
        assert player._reconnect_stream(player._play_generation) is False

    def test_restarts_current_station(self, player, monkeypatch):
        monkeypatch.setattr("radioplayer.player.time.sleep", lambda delay: None)
        player.state.is_playing = True
        player.state.playing_station_index = 0
        player._play_started_at = 0.0

        def fake_play():
            player._play_generation += 1

        monkeypatch.setattr(player, "play_selected", fake_play)
        assert player._reconnect_stream(player._play_generation) is True
        assert player._reconnect_attempts == 1
        assert player.state.selected_station_index == 0


class TestParsing:
    def test_icy_title_with_apostrophe(self):
        assert parse_stream_title("StreamTitle='Guns N' Roses - Sweet Child';")
        assert (
            parse_stream_title("StreamTitle='Guns N' Roses - Sweet Child';")
            == "Guns N' Roses - Sweet Child"
        )
        assert parse_stream_title("StreamTitle='Solo titolo';") == "Solo titolo"
        assert parse_stream_title("StreamTitle='Altro titolo'") == "Altro titolo"
        assert parse_stream_title("nessun titolo") is None

    def test_m3u_accepts_local_relative_paths(self):
        assert M3UParser.is_playable_target("./musica.mp3")
        assert M3UParser.is_playable_target("../stream.ogg")
        assert M3UParser.is_playable_target("http://example.com/stream")
        assert not M3UParser.is_playable_target("not-a-valid-url")


class TestTLS:
    def test_strict_tls_never_downgrades(self, monkeypatch):
        import requests

        from radioplayer.radio_browser import RadioBrowserAPI

        monkeypatch.setattr(RadioBrowserAPI, "_working_base", None)
        api = RadioBrowserAPI(strict_tls=True)
        with patch("radioplayer.radio_browser.requests.get") as get:
            get.side_effect = requests.exceptions.SSLError("certificate verify failed")
            assert api.search("radio-strict") == []

        assert get.call_count == len(RadioBrowserAPI._BASE_URLS)
        assert all(call.kwargs["verify"] is True for call in get.call_args_list)
        assert api.tls_insecure is False
        assert "TLS" in api.last_error

    def test_cli_exposes_strict_tls(self):
        from radioplayer.__main__ import _build_parser

        assert _build_parser().parse_args(["--strict-tls"]).strict_tls is True
