"""Gestione configurazione persistente."""

import copy
import json
import logging
import os
import platform
import tempfile
from pathlib import Path
from typing import Any, Dict

logger = logging.getLogger("RadioPlayer")

DEFAULT_CONFIG: Dict[str, Any] = {
    "volume": 50,
    "show_song_popups": True,
    "logging_enabled": False,
    "last_m3u": None,
    "favorites": [],
    "favorites_only": False,
    "group_filter": None,
    "last_station": None,
    "eq_preset_idx": 0,
    "auto_reconnect": True,
}


def get_config_dir() -> Path:
    """Directory di configurazione specifica per piattaforma.

    Linux/BSD rispettano XDG_CONFIG_HOME, macOS usa Application Support e
    Windows usa APPDATA: il vecchio percorso ``~/.config`` era errato su
    macOS e Windows, dove veniva documentata la cartella utente nativa.
    """
    system = platform.system()
    if system == "Windows":
        appdata = os.environ.get("APPDATA")
        base = Path(appdata) if appdata else Path.home() / "AppData" / "Roaming"
        return base / "radioplayer"
    if system == "Darwin":
        return Path.home() / "Library" / "Application Support" / "radioplayer"
    xdg = os.environ.get("XDG_CONFIG_HOME")
    base = Path(xdg) if xdg else Path.home() / ".config"
    return base / "radioplayer"


CONFIG_DIR = get_config_dir()
CONFIG_FILE = CONFIG_DIR / "config.json"


def _as_bool(value: Any, default: bool) -> bool:
    if isinstance(value, bool):
        return value
    if isinstance(value, (int, float)):
        return bool(value)
    if isinstance(value, str):
        return value.strip().lower() in ("1", "true", "yes", "on")
    return default


def _as_int(value: Any, default: int) -> int:
    try:
        return int(value)
    except (TypeError, ValueError):
        return default


def _as_optional_str(value: Any) -> Any:
    if value is None or isinstance(value, str):
        return value
    return None


def sanitize_config(data: Any) -> Dict[str, Any]:
    """Normalizza i valori letti da disco, scartando tipi inattesi.

    Un file manipolato o vecchio non deve poter far crashare il player
    (es. ``favorites`` come stringa invece che lista).
    """
    config = copy.deepcopy(DEFAULT_CONFIG)
    if not isinstance(data, dict):
        return config

    config["volume"] = max(0, min(100, _as_int(data.get("volume"), 50)))
    config["show_song_popups"] = _as_bool(data.get("show_song_popups"), True)
    config["logging_enabled"] = _as_bool(data.get("logging_enabled"), False)
    config["auto_reconnect"] = _as_bool(data.get("auto_reconnect"), True)
    config["favorites_only"] = _as_bool(data.get("favorites_only"), False)
    config["last_m3u"] = _as_optional_str(data.get("last_m3u"))
    config["group_filter"] = _as_optional_str(data.get("group_filter"))
    config["last_station"] = _as_optional_str(data.get("last_station"))
    config["eq_preset_idx"] = max(0, _as_int(data.get("eq_preset_idx"), 0))

    favorites = data.get("favorites")
    if isinstance(favorites, (list, tuple, set)):
        config["favorites"] = [str(item) for item in favorites if item]
    return config


def load_config() -> Dict[str, Any]:
    """Carica la configurazione da file JSON."""
    if CONFIG_FILE.exists():
        try:
            data = json.loads(CONFIG_FILE.read_text(encoding="utf-8"))
            config = sanitize_config(data)
            logger.info(f"Configurazione caricata da {CONFIG_FILE}")
            return config
        except (json.JSONDecodeError, OSError, UnicodeDecodeError) as e:
            logger.warning(f"Errore lettura config: {e}")
    return copy.deepcopy(DEFAULT_CONFIG)


def save_config(config: Dict[str, Any]) -> None:
    """Salva la configurazione su file JSON in modo atomico."""
    tmp_path = None
    try:
        CONFIG_DIR.mkdir(parents=True, exist_ok=True)
        fd, tmp_name = tempfile.mkstemp(
            dir=str(CONFIG_DIR), prefix=".config-", suffix=".tmp"
        )
        tmp_path = Path(tmp_name)
        with os.fdopen(fd, "w", encoding="utf-8") as f:
            json.dump(config, f, indent=2, ensure_ascii=False)
            f.flush()
            os.fsync(f.fileno())
        os.replace(tmp_path, CONFIG_FILE)
        logger.info(f"Configurazione salvata in {CONFIG_FILE}")
    except (OSError, TypeError) as e:
        logger.error(f"Errore salvataggio config: {e}")
        if tmp_path is not None:
            try:
                tmp_path.unlink(missing_ok=True)
            except OSError:
                pass
