#!/usr/bin/env bash
# install.sh - Compila Radio Player M3U dal sorgente e crea il collegamento nel menu.
#
# Uso:
#   ./install.sh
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

die() {
  echo "Errore: $*" >&2
  exit 1
}

# --- Controlli preliminari -------------------------------------------------

command -v "$GO_BIN" >/dev/null 2>&1 || die "Go non trovato. Installa Go (vedi go.mod) o imposta la variabile GO."

if [ ! -f go.mod ]; then
  die "go.mod non trovato in $SCRIPT_DIR. Esegui lo script dalla root del progetto."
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

DESKTOP_FILE="$XDG_DATA_HOME/applications/$APP.desktop"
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
