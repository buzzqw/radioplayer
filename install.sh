#!/usr/bin/env bash
# install.sh - Compila Radio Player M3U dal sorgente e crea il collegamento nel menu.
#
# Uso:
#   ./install.sh
#   ./install.sh --uninstall
#
# Variabili opzionali:
#   BINDIR=/percorso/bin     dove installare l'eseguibile (default: ~/.local/bin)
#   XDG_DATA_HOME=...        base per il collegamento nel menu (default: ~/.local/share)
#   GO=go                    compilatore Go da usare

set -euo pipefail

APP="radioplayer"
PKG="./cmd/radioplayer"
MODULE="github.com/buzzqw/radioplayer"

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

GO_BIN="${GO:-go}"
BINDIR="${BINDIR:-$HOME/.local/bin}"
XDG_DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
export XDG_DATA_HOME

DESKTOP_FILE="$XDG_DATA_HOME/applications/$APP.desktop"
ICON_FILE="$XDG_DATA_HOME/icons/hicolor/64x64/apps/$APP.png"

die() {
  echo "Errore: $*" >&2
  exit 1
}

usage() {
  cat <<USAGE
Uso: ./install.sh [--uninstall] [--help]

Senza opzioni compila il sorgente, installa l'eseguibile in BINDIR
(default: ~/.local/bin) e crea il collegamento nel menu applicazioni.

  --uninstall   rimuove eseguibile, collegamento e icona
  --help        mostra questo aiuto
USAGE
}

case "${1:-}" in
  --help|-h)
    usage
    exit 0
    ;;
  --uninstall)
    if [ -x "$BINDIR/$APP" ]; then
      "$BINDIR/$APP" --remove-shortcut >/dev/null 2>&1 || true
    fi
    rm -f "$BINDIR/$APP" "$DESKTOP_FILE" "$ICON_FILE"
    if command -v update-desktop-database >/dev/null 2>&1; then
      update-desktop-database "$XDG_DATA_HOME/applications" >/dev/null 2>&1 || true
    fi
    echo "Disinstallazione completata."
    exit 0
    ;;
  "")
    ;;
  *)
    usage >&2
    die "opzione sconosciuta: $1"
    ;;
esac

OS_NAME="$(uname -s 2>/dev/null || echo unknown)"
case "$OS_NAME" in
  Linux|FreeBSD) ;;
  *)
    die "piattaforma non supportata per il collegamento nel menu: $OS_NAME (supportate: Linux, FreeBSD)"
    ;;
esac

# --- Controlli preliminari -------------------------------------------------

command -v "$GO_BIN" >/dev/null 2>&1 || die "Go non trovato. Installa Go (vedi go.mod) o imposta la variabile GO."

if [ ! -f go.mod ]; then
  die "go.mod non trovato in $SCRIPT_DIR. Esegui lo script dalla root del progetto."
fi

clean_version() {
  printf '%s' "$1" | sed 's/[^0-9.].*$//'
}

version_ge() {
  local r c
  r="$(clean_version "$1")"
  c="$(clean_version "$2")"
  [ -n "$r" ] && [ -n "$c" ] || return 0
  local r1=0 r2=0 r3=0 c1=0 c2=0 c3=0
  IFS=. read -r r1 r2 r3 <<<"$r"
  IFS=. read -r c1 c2 c3 <<<"$c"
  r1=${r1:-0}; r2=${r2:-0}; r3=${r3:-0}
  c1=${c1:-0}; c2=${c2:-0}; c3=${c3:-0}
  [ "$c1" -gt "$r1" ] && return 0
  [ "$c1" -lt "$r1" ] && return 1
  [ "$c2" -gt "$r2" ] && return 0
  [ "$c2" -lt "$r2" ] && return 1
  [ "$c3" -ge "$r3" ]
}

REQUIRED_GO="$(awk '$1 == "go" { print $2; exit }' go.mod)"
CURRENT_GO="$("$GO_BIN" env GOVERSION 2>/dev/null | sed 's/^go//')"
if [ -n "$REQUIRED_GO" ] && [ -n "$CURRENT_GO" ] && ! version_ge "$REQUIRED_GO" "$CURRENT_GO"; then
  die "Go $CURRENT_GO è troppo vecchio: serve Go $REQUIRED_GO o successivo (vedi go.mod)."
fi

if command -v git >/dev/null 2>&1 && git rev-parse --git-dir >/dev/null 2>&1; then
  VERSION="$(git describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude '*-python' 2>/dev/null | sed 's/^v//' || true)"
else
  VERSION=""
fi
if [ -z "$VERSION" ]; then
  VERSION="dev"
fi

if ! command -v mpv >/dev/null 2>&1; then
  echo "Avviso: mpv non è nel PATH. È necessario per riprodurre l'audio."
  echo "         Debian/Ubuntu: sudo apt install mpv"
  echo "         Fedora:        sudo dnf install mpv"
  echo "         Arch:          sudo pacman -S mpv"
  echo
fi

# --- Compilazione ---------------------------------------------------------

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "Compilazione di $APP (versione $VERSION)..."

CGO_ENABLED=0 "$GO_BIN" build \
  -trimpath \
  -ldflags="-s -w -X ${MODULE}/internal/models.Version=${VERSION}" \
  -o "$TMP_DIR/$APP" \
  "$PKG"

# --- Installazione dell'eseguibile ---------------------------------------

mkdir -p "$BINDIR"
install -m 0755 "$TMP_DIR/$APP" "$BINDIR/$APP"

echo "Eseguibile installato in: $BINDIR/$APP"

# --- Collegamento nel menu ------------------------------------------------

echo "Creazione del collegamento nel menu..."
if ! "$BINDIR/$APP" --install-shortcut; then
  die "Impossibile creare il collegamento nel menu."
fi

if [ -f "$DESKTOP_FILE" ]; then
  echo "Collegamento installato in: $DESKTOP_FILE"
else
  echo "Avviso: il file .desktop atteso non è stato trovato in $DESKTOP_FILE"
fi

# Aggiorna la cache del menu, se disponibile (non è un errore se manca).
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$XDG_DATA_HOME/applications" >/dev/null 2>&1 || true
fi

case ":$PATH:" in
  *":$BINDIR:"*) ;;
  *)
    echo
    echo "Nota: $BINDIR non è nel PATH."
    echo "Per usare '$APP' dal terminale aggiungi questa riga a ~/.bashrc (o ~/.zshrc):"
    echo "  export PATH=\"$BINDIR:\$PATH\""
    ;;
esac

echo
echo "Installazione completata."
echo "Avvia dal menu \"Radio Player\" oppure esegui: $BINDIR/$APP"
