# 🎵 Radio Player M3U

[![Release](https://img.shields.io/github/v/release/buzzqw/radioplayer?label=release)](https://github.com/buzzqw/radioplayer/releases/latest)
![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-GPL%20v3-green)
![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20Windows%20%7C%20FreeBSD-lightgrey)

Lettore di stazioni radio da terminale, scritto in **Go**: un singolo binario statico, con interfaccia TUI colorata basata su [Bubble Tea](https://github.com/charmbracelet/bubbletea), metadati in tempo reale, registrazione stream e ricerca integrata su [RadioBrowser.info](https://www.radio-browser.info).

> **Nota:** il progetto è stato riscritto in Go. L'ultima versione Python (3.1.0) è conservata sul branch [`archive/python`](https://github.com/buzzqw/radioplayer/tree/archive/python) e sul tag [`v3.1.0-python`](https://github.com/buzzqw/radioplayer/releases/tag/v3.1.0-python); non riceve più aggiornamenti.

📦 **[Scarica l'ultima versione](https://github.com/buzzqw/radioplayer/releases/latest)** (binari Linux, Windows e FreeBSD con `SHA256SUMS`) · [Tutte le release](https://github.com/buzzqw/radioplayer/releases) · [Changelog](CHANGELOG.md)

---

## 📸 Anteprima

Catture reali della TUI (terminale 120×28).

### Schermata principale (in riproduzione)

```
╭──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  ♫ RADIO PLAYER  v3.1.0                                                 🔔  🔊 ━━━━━─────  50%  ⏱ 01:51  🕒 07:24:56 │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── Now Playing ───────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  ▶ LIVE   📡 SomaFM Groove Salad   Ambient                                                                           │
│ 🎤 Tosca  •  🎼 Have Some Fun (Speak + Spell Version) [00:05]  ▂▁▆▂▄▁▂▃▁▁▄▂                                          │
│ ⚡ 127 kbps  •  MP3  •  Buf 15.7s  •  📦 Cache 100%                                                                  │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── 📻 Stazioni (7) [1–7] ──────────────────────────────────────────╮╭── ✨ Dettagli ──────────────────────────────────╮
│   ── Ambient ──────────────────────────────────────────────────   ││SomaFM Groove Salad                              │
│ ▸ ▶      1 SomaFM Groove Salad                                    ││ Ambient   ☆ Non preferita                       │
│          2 SomaFM Drone Zone                                      ││http://ice1.somafm.com/groovesalad-128-mp3       │
│          3 SomaFM Deep Space One                                  ││────────────────────────────────────             │
│   ── Italia ───────────────────────────────────────────────────   ││EQ: Flat   Auto-Reconn: ON                       │
│          4 IT::Radio Rai1                                         ││Sleep: OFF   Tema: cyber                         │
│          5 IT::Radio Rai3                                         ││Codec: MP3   Rate: 127 kbps   Play: 00:09        │
│   ── Classica ─────────────────────────────────────────────────   │╰─────────────────────────────────────────────────╯
│          6 IT::Radio Rai5 Classica                                │╭── 📜 Brani Recenti ─────────────────────────────╮
│   ── Jazz ─────────────────────────────────────────────────────   ││07:24 Tosca - Have Some Fun (Speak + Spell Ver…  │
│          7 SomaFM Sonic Universe                                  ││07:24 Transponder - Running Binary Nightside     │
│                                                                   ││07:24 Innesti - Overwriting of Spaces            │
╰───────────────────────────────────────────────────────────────────╯╰─────────────────────────────────────────────────╯
╭──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  Spazio  Play/Pausa   x  Stop   n/N  Succ/Prec   +/-  Vol   m  Muto   /  Cerca   g  Gruppi   b  Browser              │
│  a/E  Add/Mod   o/O  M3U/Audio   *  Pref   f  SoloPref   d/u  Del/Undo   e  EQ   r  Rec   z  Sleep   C  Check        │
│  T  Tema   A  Reconn   h  Storia   ?  Aiuto   q  Esci                                                                │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
```

Il pannello **Dettagli** a destra mostra codec, bitrate, EQ, tema e sleep timer; sotto compaiono i **brani recenti**.

### Ricerca (`/`)

Digita `/` per filtrare la playlist: i risultati locali compaiono sopra, quelli trovati su RadioBrowser.info sotto (🌐).

```
╭──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  ♫ RADIO PLAYER  v3.1.0                                                 🔔  🔊 ━━━━━─────  50%  ⏱ 00:16  🕒 07:26:03 │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── Now Playing ───────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  ▶ LIVE   📡 SomaFM Groove Salad   Ambient                                                                           │
│ 🎤 Tosca  •  🎼 Have Some Fun (Speak + Spell Version) [00:10]  ▁▂▁▁▂▂▅▂▂▆▃▁                                          │
│ ⚡ 127 kbps  •  MP3  •  Buf 15.6s  •  📦 Cache 100%                                                                  │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── 🔍 Ricerca /soma (4 locali • 6 online) ─────────────────────────╮╭── ✨ Dettagli ──────────────────────────────────╮
│   ── 📁 Nella Playlist (4) ─────────────────────────────────────  ││SomaFM Groove Salad                              │
│ ▸ ▶     1 SomaFM Groove Salad                                     ││ Ambient   ☆ Non preferita                       │
│         2 SomaFM Drone Zone                                       ││http://ice1.somafm.com/groovesalad-128-mp3       │
│         3 SomaFM Deep Space One                                   ││────────────────────────────────────             │
│         7 SomaFM Sonic Universe                                   ││EQ: Flat   Auto-Reconn: ON                       │
│   ── 🌐 Scoperte Online (6) ───────────────────────────────────   ││Sleep: OFF   Tema: cyber                         │
│   🌐 Soma FM Groove Salad 320K AAC HLS [The United States…]       ││Codec: MP3   Rate: 127 kbps   Play: 00:14        │
│   🌐 BBC Somali Radio [The United Kingdo…]                        ││                                                 │
│   🌐 Somali Super Sport [The United States…]                      ││                                                 │
│   🌐 SomaFM Jolly Old Soul [The United States…]                   ││                                                 │
│   🌐 Translation of the Quran in Somali [Kuwait • 128k]           ││                                                 │
╰───────────────────────────────────────────────────────────────────╯╰─────────────────────────────────────────────────╯
╭──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│ 🔍 CERCA (Stile/Paese/Nome): /soma    (↑/↓ naviga • ↵ ascolta • Tab aggiungi • Esc chiudi)                           │
│  Spazio  Play/Pausa   x  Stop   n/N  Succ/Prec   +/-  Vol   m  Muto   /  Cerca   g  Gruppi   b  Browser              │
│  a/E  Add/Mod   o/O  M3U/Audio   *  Pref   f  SoloPref   d/u  Del/Undo   e  EQ   r  Rec   z  Sleep   C  Check        │
│  T  Tema   A  Reconn   h  Storia   ?  Aiuto   q  Esci                                                                │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
```

### Filtrato per gruppo (`g`)

`g` apre il selettore dei gruppi con il conteggio delle stazioni; `G` cicla tra i gruppi.

```
╭──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  ♫ RADIO PLAYER  v3.1.0                                                 🔔  🔊 ━━━━━─────  50%  ⏱ 02:02  🕒 07:25:07 │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── 📋 Gruppi  (↑/↓, Click, Invio, Esc) ───────────────────────────────────────────────────────────────────────────────╮
│ ▸  Tutti i gruppi                                                                                          7 stazi…  │
│    Ambient                                                                                                 3 stazi…  │
│    Classica                                                                                                1 stazi…  │
│    Italia                                                                                                  2 stazi…  │
│    Jazz                                                                                                    1 stazi…  │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
```

```
╭──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  ♫ RADIO PLAYER  v3.1.0                                                 🔔  🔊 ━━━━━─────  50%  ⏱ 02:05  🕒 07:25:10 │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── Now Playing ───────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  ▶ LIVE   📡 SomaFM Groove Salad   Ambient                                                                           │
│ 🎤 Tosca  •  🎼 Have Some Fun (Speak + Spell Version) [00:20]  ▁▂▁▂▅▂▅▄▁▂▁▁                                          │
│ 💬 📋 Gruppo: Classica                                                                                               │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── 📻 Stazioni  Classica  (1/7) [1–1] ─────────────────────────────╮╭── ✨ Dettagli ──────────────────────────────────╮
│   ── Classica ─────────────────────────────────────────────────   ││IT::Radio Rai5 Classica                          │
│ ▸        6 IT::Radio Rai5 Classica                                ││ Classica   ☆ Non preferita                      │
│                                                                   ││http://icestreaming.rai.it/5.mp3                 │
│                                                                   ││────────────────────────────────────             │
│                                                                   ││EQ: Flat   Auto-Reconn: ON                       │
│                                                                   ││Sleep: OFF   Tema: cyber                         │
│                                                                   ││Codec: MP3   Rate: 127 kbps   Play: 00:24        │
│                                                                   │╰─────────────────────────────────────────────────╯
│                                                                   │╭── 📜 Brani Recenti ─────────────────────────────╮
│                                                                   ││07:24 Tosca - Have Some Fun (Speak + Spell Ver…  │
│                                                                   ││07:24 Transponder - Running Binary Nightside     │
│                                                                   ││07:24 Innesti - Overwriting of Spaces            │
╰───────────────────────────────────────────────────────────────────╯╰─────────────────────────────────────────────────╯
╭──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  Spazio  Play/Pausa   x  Stop   n/N  Succ/Prec   +/-  Vol   m  Muto   /  Cerca   g  Gruppi   b  Browser              │
│  a/E  Add/Mod   o/O  M3U/Audio   *  Pref   f  SoloPref   d/u  Del/Undo   e  EQ   r  Rec   z  Sleep   C  Check        │
│  T  Tema   A  Reconn   h  Storia   ?  Aiuto   q  Esci                                                                │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
```

### Schermata di aiuto (`?`)

```
╭──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  ♫ RADIO PLAYER  v3.1.0                                                 🔔  🔊 ━━━━━─────  50%  ⏱ 01:53  🕒 07:24:58 │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── 💡 Aiuto & Scorciatoie  (Esc o ? per chiudere) ────────────────────────────────────────────────────────────────────╮
│ Tasto           Azione                       Tasto           Azione                                                  │
│ ↑/↓ / Wheel     Seleziona stazione           p / Spazio / ↵  Play/Pausa (o Click)                                    │
│ n / N           Stazione succ/prec           x               Stop                                                    │
│ Shift+↑/↓       Riordina stazione            a / E           Aggiungi / Modifica                                     │
│ o / O           Cambia M3U / Output audio    C               Verifica stato stream                                   │
│ 1-9 + ↵         Vai a stazione numero        g / G           Scegli / Cicla gruppo                                   │
│ *               Aggiungi/rimuovi preferito   f               Solo preferiti                                          │
│ d / u           Rimuovi / annulla            /               Cerca nel M3U                                           │
│ + / -           Volume ± 5%                  m               Muto/Riattiva                                           │
│ e / T           Preset EQ / Tema colori      r               Registra stream (+ .cue)                                │
│ z / A           Sleep timer / Auto-Reconn    t / l           Notifiche / Logging                                     │
│ b               RadioBrowser (F1/F2/F3)      h / s           Cronologia (↵ sintonizza) / Esporta                     │
│ PgUp/PgDn       Salta 5 stazioni             Home/End        Prima/ultima                                            │
│ j + a-z         Salta per iniziale           Esc             Rimuovi filtri / Chiudi                                 │
│ ?               Questo aiuto                 q               Esci                                                    │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
```

### Cronologia brani (`h`)

```
╭──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  ♫ RADIO PLAYER  v3.1.0                                                 🔔  🔊 ━━━━━─────  50%  ⏱ 01:52  🕒 07:24:57 │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── 📜 Cronologia brani  (↑/↓, / filtra, ↵ sintonizza stazione, Esc chiudi) ───────────────────────────────────────────╮
│     #  Artista                      Brano                                       Stazione                      Orar…  │
│ ▸   1  Tosca                        Have Some Fun (Speak + Spell Version)       SomaFM Groove Salad           07:24  │
│     2  Transponder                  Running Binary Nightside                    SomaFM Deep Space One         07:24  │
│     3  Innesti                      Overwriting of Spaces                       SomaFM Drone Zone             07:24  │
│     4  Tosca                        Have Some Fun (Speak + Spell Version)       SomaFM Groove Salad           07:23  │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
```

`Invio` sintonizza la stazione del brano selezionato, `/` filtra, `s` esporta in JSON.

### Ricerca RadioBrowser.info (`b`)

Ricerca globale su 40.000+ stazioni direttamente dal terminale:

```
╭──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│  ♫ RADIO PLAYER  v3.1.0                                                 🔔  🔊 ━━━━━─────  50%  ⏱ 02:01  🕒 07:25:06 │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── 🔍 RadioBrowser.info  ✅ 20 stazioni trovate ──────────────────────────────────────────────────────────────────────╮
│ radio italia                                                                                                         │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── Risultati (20)  [1–15] ────────────────────────────────────────────────────────────────────────────────────────────╮
│    Nome                                                                              Paese       kbps  Codec     ★…  │
│ ▸  Radio Italia Solo Musica Italiana                                                 Italy          0  UNKNO…     …  │
│    Radio Italia Anni 60 - Trentino Alto Adige                                        Italy         64  AAC        …  │
│    Radio Italianissima                                                               Italy          0  MP3        …  │
│    RADIO ITALIANA                                                                    Italy        128  MP3        …  │
│    Radio Italia anni 60                                                              Italy        128  MP3        …  │
│    Radio Italia Sanremo                                                              Italy          0  AAC+       …  │
│    Radio Italia Charleroi                                                            Belgium       96  MP3        …  │
│    Radio Italia Uno                                                                  Italy        128  MP3        …  │
│    Radio Italia Anni 60 (Emilia-Romagna e Marche)                                    Italy        128  MP3        …  │
│    Allzic Radio Italia                                                               France       128  MP3        …  │
│    Radio Italia Network - Network satellite                                          Italy        128  MP3        …  │
│    Lolliradio Italia                                                                 Italy        128  MP3        …  │
│    Radio Italia                                                                      Italy         98  AAC        …  │
│    Crooner Radio Italiano                                                            France       128  MP3        …  │
│    VCR Classica+ Hi-Fi | Venice Classic Radio Italia                                 Italy        192  AAC+       …  │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭── 🎮 Comandi ricerca ────────────────────────────────────────────────────────────────────────────────────────────────╮
│ ↑/↓ Naviga  F1/F2/F3 Voti/Click/Trend  Tab Altri 20  ↵ Aggiungi  Ctrl+P Ferma anteprima  Esc Torna                 │
╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
```

> Le stazioni già presenti nel tuo file M3U vengono segnalate e non vengono duplicate.

---

## ✨ Caratteristiche

| | Funzionalità |
|---|---|
| 📻 | Riproduzione di qualsiasi stream supportato da MPV (MP3, AAC, OGG, HLS…) |
| 🎵 | Metadati automatici via ICY: artista, titolo, timer e **equalizer animato** |
| 📊 | Statistiche live: bitrate, codec, stato del buffer (colorato in base al livello) |
| 🔊 | Volume con **barra visuale** (es. `████████░░`) e controllo istantaneo |
| 📁 | **Filtro per gruppo** M3U (`g` apre il selettore con conteggi, `G` cicla) e separatori di gruppo nel pannello stazioni |
| ⭐ | **Preferiti** (`*`) e vista **solo preferiti** (`f`), salvati nella configurazione |
| 🔍 | Ricerca nel M3U locale (`/`) con evidenziazione del testo che combacia |
| 🔤 | **Jump per lettera** (`a`–`z`): salta alla stazione che inizia con quella lettera |
| 🎚️ | **Preset equalizzatore** (`e`): Flat, Bass Boost, Voice, Classical, Rock |
| 💡 | **Schermata aiuto** (`?`) con tutti i comandi |
| 📐 | **Layout adattivo**: pannelli e numero di stazioni si adattano all'altezza del terminale |
| ⏯️ | Pausa reale via MPV, stop (`x`) e stazione successiva/precedente (`n`/`N`) |
| 🌐 | Ricerca su RadioBrowser.info — 40.000+ stazioni per popolarità |
| ➕ | Aggiunta al M3U da RadioBrowser con controllo duplicati automatico |
| 👂 | Anteprima di una stazione prima di salvarla |
| 🔴 | Registrazione dello stream con ffmpeg, fallback automatico a `stream-record` di MPV |
| 📜 | Cronologia brani (ultimi 100), persistente e esportabile in JSON; brani recenti cliccabili con ricerca nel browser (`↵`) |
| 🔔 | Notifiche desktop native al cambio brano (`notify-send` / Toast) |
| 📝 | Logging su file rotante, attivabile a runtime senza riavvio |
| ⚙️ | **Configurazione persistente** (`~/.config/radioplayer/config.json`) |
| 💾 | Riprende l'ultima **stazione selezionata**; con `--last` anche l'ultima playlist |
| 🖼️ | Icona nel system tray: play/pausa, stop, muto, volume, **stazione prec./succ.** |
| 🛡️ | Pulizia corretta di MPV all'uscita, anche su chiusura forzata (SIGHUP/SIGTERM) |
| ⬆️ | **Aggiornamento automatico**: controllo una volta al giorno, download con verifica SHA-256 e sostituzione del binario (`U`) |

---

## 📊 Risorse utilizzate

Misurate in riproduzione di uno stream MP3 (127 kbps) per 60 secondi, con la TUI aperta e `--ao null`, su AMD Ryzen 7 5800H (16 thread), Linux, mpv installato dal sistema:

| | CPU (60 s) | RAM (RSS) |
| :--- | :--- | :--- |
| `radioplayer` (TUI + controllo) | ~4% di un core | ~22 MB |
| `mpv` (decodifica e rete) | ~2% di un core | ~100 MB |
| **Totale** | **~6% di un core (≈0,4% dell'intera CPU)** | **~120 MB** |

- Il binario pesa circa 12 MB, senza dipendenze di runtime oltre a mpv.
- Il load average della macchina durante il test è rimasto sotto 1,1.
- Con una playlist da 5000 stazioni `radioplayer` usa ~27 MB. La RAM di mpv cresce lentamente con la cache dello stream.
- Il valore di mpv è l'RSS, che conta anche le librerie condivise (libavcodec, libcrypto…): la memoria realmente sua è circa la metà.
- I valori dipendono da stream, driver audio e dimensione del terminale: sono indicativi, non un benchmark.

---

## 🚀 Avvio rapido

```bash
git clone https://github.com/buzzqw/radioplayer.git
cd radioplayer
make build-linux            # oppure: go build -o radioplayer ./cmd/radioplayer
./radioplayer radio.m3u
```

Serve solo **mpv** installato (vedi sotto). Se non specifichi un file, il player cerca i `.m3u` nella cartella corrente e ti fa scegliere se ce ne sono più di uno. Con `--last` riprende l'ultima playlist usata.

---

## 📦 Installazione

### Dipendenze di sistema

| Strumento | Necessario | Uso |
|-----------|-----------|-----|
| `mpv` | ✅ Obbligatorio | Engine di riproduzione audio |
| `ffmpeg` | ⬜ Opzionale | Registrazione stream (`r`) |
| `libnotify` (`notify-send`) | ⬜ Opzionale | Notifiche desktop su Linux |

```bash
# Debian / Ubuntu
sudo apt install mpv ffmpeg libnotify-bin
# Fedora
sudo dnf install mpv ffmpeg libnotify
# Arch / Manjaro
sudo pacman -S mpv ffmpeg libnotify
# FreeBSD
sudo pkg install mpv ffmpeg
```

### Windows

Scarica `radioplayer-windows-amd64.zip` dalla pagina [Releases](https://github.com/buzzqw/radioplayer/releases), estrailo ed esegui `radioplayer.exe`: lo zip include già **`mpv.exe`**, quindi non serve installare nulla. Per usare un altro mpv imposta la variabile d'ambiente `RADIOPLAYER_MPV` con il percorso dell'eseguibile.

Se mpv non viene trovato (per esempio hai scaricato solo `radioplayer.exe`), all'avvio il programma te lo segnala e **propone di scaricarlo** (~34 MB): la build è fissata e viene verificata con SHA-256 prima dell'installazione in `%APPDATA%\radioplayer\mpv`.

Il player cerca mpv, in ordine: `RADIOPLAYER_MPV`, la cartella di `radioplayer` (anche in una sottocartella `mpv/`), la cartella `mpv` nella configurazione (quella del download automatico), il `PATH`. La registrazione con `ffmpeg` resta opzionale e richiede ffmpeg nel `PATH`; senza, si usa `stream-record` di mpv.

### Collegamento nel menu

Al primo avvio, se non esiste già un collegamento, il programma offre di crearlo nel menu Start (Windows) o nel menu delle applicazioni (Linux/FreeBSD, file `~/.local/share/applications/radioplayer.desktop`). Se rifiuti, ti chiede se vuoi che te lo riproponga al prossimo avvio; se rispondi di no, non lo chiede più. Per crearlo in qualsiasi momento:

```bash
radioplayer --install-shortcut
```

### Compilazione

Richiede Go (versione in `go.mod`).

```bash
make build-linux          # dist/radioplayer-linux-amd64
make build-linux-arm64
make build-windows        # dist/radioplayer-windows-amd64.exe (senza mpv)
make package-windows      # dist/radioplayer-windows-amd64.zip (con mpv.exe)
make build-freebsd        # (e build-freebsd-arm64)
make all                  # tutte le piattaforme
make test                 # go vet + go test -race con copertura
make fmt / make lint      # formattazione / controlli statici
make cover                # riepilogo copertura
make install              # esegue ./install.sh
make uninstall            # ./install.sh --uninstall
make release              # crea e pubblica il tag della versione corrente
```

`./install.sh` supporta anche `--uninstall` e `--help`, verifica la versione di
Go richiesta da `go.mod` e la piattaforma (Linux/FreeBSD).

Per installare nel `PATH`: `go install github.com/buzzqw/radioplayer/cmd/radioplayer@latest`.

---

## ▶️ Utilizzo

```bash
radioplayer mie_radio.m3u          # file specifico
radioplayer                        # auto-rileva i .m3u nella cartella corrente
radioplayer --last                 # riprende l'ultima playlist usata
radioplayer --choose               # mostra sempre la scelta della playlist
radioplayer --install-shortcut     # crea il collegamento nel menu ed esce
radioplayer --remove-shortcut      # rimuove il collegamento dal menu ed esce
radioplayer --check-update         # controlla se esiste una versione più recente
radioplayer --no-update-check      # salta il controllo automatico degli aggiornamenti
radioplayer --list stations.m3u    # solo elenco stazioni
radioplayer --version
radioplayer --help

# Opzioni utili
radioplayer --no-tray --no-color --volume 70 stations.m3u
radioplayer --no-emoji stations.m3u     # emoji sostituite da simboli ASCII
radioplayer --no-mouse stations.m3u     # usa solo la tastiera
radioplayer --no-animation stations.m3u # disabilita equalizer e lampeggi
radioplayer --ao null stations.m3u      # test senza audio
radioplayer --debug stations.m3u        # log su file
radioplayer --strict-tls stations.m3u   # vieta il fallback TLS non verificato
```

Se non viene trovato nessun file `.m3u` (cartella corrente, cartella del programma, cartella di configurazione), il programma propone di creare una **playlist di esempio** (`radio.m3u`, 10 stazioni verificate) nella cartella di configurazione, così al primo avvio non resti bloccato.

All'avvio riprende l'ultima stazione selezionata (se ancora presente nella playlist). Premi `p` o `Spazio` per iniziare ad ascoltare.

### Aggiornamenti

All'avvio, al massimo una volta ogni 24 ore, `radioplayer` controlla su GitHub se
esiste una release più recente. Se la trova mostra un avviso nella barra dei
comandi, nell'header e con una notifica desktop; premi `U` per aprire la finestra
di aggiornamento. Da lì puoi:

- **scaricare e installare** la nuova versione: il binario viene scaricato,
  verificato con lo `SHA256SUMS` della release e sostituito in modo atomico
  (su Windows il vecchio file viene rinominato e rimosso al riavvio);
- **aprire la pagina della release** nel browser;
- **ignorare** quella versione (non verrà più proposta);
- chiudere la finestra.

Dopo l'installazione basta chiudere e riavviare `radioplayer`. Il controllo si
disattiva con `--no-update-check` (solo per la sessione) o con
`"check_updates": false` nel file di configurazione. Le build di sviluppo
(`--version` senza tag) non effettuano il controllo automatico.

---

## 📋 Formato file M3U

Il player supporta il formato **M3U esteso** (`#EXTM3U`) con attributi opzionali, inclusi i gruppi (`group-title` / `#EXTGRP`):

```m3u
#EXTM3U

#EXTINF:-1 group-title="Italiana" tvg-logo="https://example.com/logo.png",Radio Deejay
http://deejay.example.com/stream.mp3

#EXTINF:-1 group-title="Classica",Radio Classica
http://classica.example.com/stream

#EXTINF:-1,IT::Radio Rai1
http://icestreaming.rai.it/1.mp3
```

> I gruppi servono anche per il filtro (`g`) e come separatori nel pannello stazioni.

---

## 🎮 Comandi da tastiera

### Riproduzione normale

| Tasto | Azione |
|-------|--------|
| `↑` `↓` · rotella | Seleziona stazione (nella vista filtrata) |
| Click / doppio click | Seleziona / Play-Pausa sulla stazione |
| `Tab` / `Shift+Tab` | Seleziona il brano recente successivo/precedente; `↵` apre la ricerca nel browser |
| Click sul brano recente | Seleziona il brano (doppio click apre subito la ricerca nel browser) |
| `Shift`+`↑` `↓` | Riordina la stazione nella playlist |
| `PgUp` `PgDn` | Salta di 5 stazioni |
| `Home` `End` | Prima / ultima stazione visibile |
| `p` · `Spazio` · `Invio` | Play / Pausa reale |
| `n` `N` | Stazione successiva / precedente (se in riproduzione cambia subito) |
| `x` | Stop |
| `+` `=` · `-` `_` | Volume +5% / −5% |
| `m` | Muto / Riattiva audio |
| `1`–`9` poi `Invio` | Salta alla stazione numero N |
| `j` + `a`–`z` | Salta alla prossima stazione visibile con quella iniziale (funziona per ogni lettera) |
| `a`–`z` | Salto rapido per le iniziali non usate dai comandi |
| `g` | Apre il selettore gruppi (con conteggi) |
| `G` | Cicla rapidamente il filtro gruppo |
| `f` | Mostra / nasconde solo i preferiti |
| `*` | Aggiungi / rimuovi preferito |
| `d` | Rimuovi stazione (premi `d` due volte per confermare) |
| `u` | Annulla l'ultima rimozione (entro 15 secondi) |
| `/` | Ricerca nel M3U locale |
| `e` | Cicla i preset equalizzatore |
| `T` | Cambia tema colori |
| `z` | Sleep timer |
| `A` | Riconnessione automatica ON/OFF |
| `a` · `E` | Aggiungi / modifica stazione (`←`/`→` `Home`/`End` `Delete` nell'editor) |
| `o` · `O` | Cambia file M3U · cambia output audio |
| `C` | Verifica lo stato degli stream |
| `?` | Schermata aiuto (due colonne su schermi larghi; scorribile con `↑` `↓` `PgUp` `PgDn` `Home` `End`) |
| `b` | Apre la ricerca RadioBrowser.info |
| `r` | Avvia / ferma registrazione, con file `.cue` *(richiede ffmpeg)* |
| `t` | Notifiche cambio brano ON/OFF |
| `l` | Log su file ON/OFF |
| `h` | Cronologia brani (`Invio` sintonizza la stazione del brano, `/` filtra) |
| `s` | Esporta la cronologia in JSON |
| `U` | Aggiorna all'ultima release (se disponibile) |
| `Esc` | Chiude gli overlay o rimuove i filtri attivi |
| `q` | Esci |

### Ricerca locale (`/`)

| Tasto | Azione |
|-------|--------|
| *(digita)* | Filtra le stazioni; sotto compaiono anche i risultati online di RadioBrowser |
| `↑` `↓` | Naviga tra i risultati |
| `Invio` | Ascolta la stazione selezionata |
| `Tab` | Aggiunge al M3U una stazione trovata online |
| `⌫` | Cancella l'ultimo carattere |
| `Ctrl+U` | Pulisce il campo di ricerca |
| `Esc` | Chiude la ricerca |

### Ricerca RadioBrowser (`b`)

| Tasto | Azione |
|-------|--------|
| *(digita)* | Cerca — automatica dopo 0,3 s |
| `↑` `↓` | Naviga tra i risultati |
| `PgUp` `PgDn` | Salta di 10 risultati |
| `F1` `F2` `F3` | Ordina per voti / click / trend |
| `Tab` | Carica altri 20 risultati |
| `Invio` | Aggiunge la stazione al M3U |
| `Ctrl+P` | Anteprima / ferma (toggle sulla stessa stazione) |
| `E` | Apre il file M3U attivo nell'editor predefinito; alla chiusura ricarica la playlist |
| *(digita)* | Nome o URL della stazione — spazio incluso; anche `p` e `P` sono testo |
| `⌫` | Cancella l'ultimo carattere |
| `Ctrl+U` | Pulisce il campo di ricerca |
| `Esc` | Torna alla lista |

---

## 🔍 Ricerca RadioBrowser.info

Integra l'API pubblica di [RadioBrowser.info](https://www.radio-browser.info), un database aperto con oltre **40.000 stazioni**.

1. Premi `b` per aprire la modalità sfoglia
2. Digita il nome (anche parziale) o l'URL completo della stazione — ricerca automatica dopo 0,3 s
3. Risultati ordinati per **popolarità** (★ voti)
4. Per ogni stazione: nome, paese, bitrate, codec e voti; sotto la lista è sempre visibile l'URL della stazione selezionata
5. Le stazioni **già presenti** nel M3U sono segnalate con `✓`
6. `Invio` aggiunge (controllo automatico duplicati per URL e nome)
7. `Ctrl+P` ascolta anteprima — premi di nuovo `Ctrl+P` sulla stessa stazione per fermarla
8. `E` apre il file M3U attivo nell'editor predefinito (`$VISUAL`/`$EDITOR`, altrimenti l'editor di sistema) e al ritorno ricarica la playlist dal file

**Feedback visivo:** bordo 🟡 giallo durante la ricerca (spinner), 🟢 verde con risultati, 🔴 rosso se nessun risultato.

---

## ⚙️ Configurazione persistente

Le preferenze vengono salvate in `$XDG_CONFIG_HOME/radioplayer/config.json` (Linux, default `~/.config/radioplayer`), `~/Library/Application Support/radioplayer/config.json` (macOS) o `%APPDATA%/radioplayer/config.json` (Windows) e ripristinate al riavvio:

| Chiave | Descrizione |
|--------|-------------|
| `volume` | Ultimo livello volume |
| `show_song_popups` | Notifiche cambio brano attive |
| `logging_enabled` | Log su file attivo |
| `favorites` | Lista stazioni preferite |
| `group_filter` | Ultimo filtro gruppo attivo |
| `eq_preset_idx` | Ultimo preset equalizzatore |
| `last_m3u` | Ultimo file M3U usato |
| `auto_reconnect` | Riconnessione automatica allo stream con backoff (fino a 5 tentativi) |
| `check_updates` | Controllo automatico degli aggiornamenti, una volta al giorno (default `true`) |
| `last_update_check` | Timestamp Unix dell'ultimo controllo riuscito |
| `skipped_version` | Versione della release che hai scelto di ignorare |

I file `radioplayer.log` e `history.json` risiedono nella stessa directory di configurazione. I valori letti da disco vengono validati: un file danneggiato non impedisce l'avvio.

---

## 🔧 Dipendenze

Il binario Go è statico: non servono runtime o librerie da installare. A runtime servono solo gli strumenti elencati in [Installazione](#-installazione) (`mpv` obbligatorio, `ffmpeg` e `notify-send` opzionali).

---

## 🛠️ Risoluzione problemi

### MPV non trovato all'avvio

```bash
mpv --version        # verifica che mpv sia installato e nel PATH
which mpv            # percorso binario (Linux/macOS)
```

### La musica continua dopo aver chiuso l'app

Se chiudi l'app con `q` il processo MPV viene terminato automaticamente. In caso di chiusura forzata del terminale l'app intercetta `SIGHUP`/`SIGTERM` e pulisce MPV; se proprio resta orfano:

```bash
pkill -x mpv
```

### Nessun metadato (artista/titolo) visualizzato

Alcuni stream non espongono metadati ICY standard. Il player prova due metodi:
1. Lettura diretta dell'header ICY (`icy-metaint`)
2. Interrogazione tramite IPC MPV (`metadata`)

Se entrambi falliscono, lo stream non trasmette metadati — è normale per alcune stazioni.

### Registrazione non disponibile

```bash
ffmpeg -version      # deve rispondere con la versione
# Ubuntu/Debian: sudo apt install ffmpeg
# macOS:         brew install ffmpeg
# Windows:       scarica da https://ffmpeg.org/download.html
```

### L'icona del system tray non appare (Linux)

L'icona usa il protocollo StatusNotifierItem (D-Bus). Su GNOME serve l'estensione **AppIndicator**; su XFCE abilita il plugin **Status Tray** nel pannello. Se la barra non è disponibile il player continua a funzionare in terminale; puoi disattivare il tray con `--no-tray`.

### Notifiche non appaiono (Linux)

```bash
notify-send "Test" "Funziona?"
# Se il comando fallisce:
sudo apt install libnotify-bin   # Ubuntu/Debian
sudo dnf install libnotify       # Fedora
```

### Ricerca RadioBrowser non risponde

La ricerca usa l'API pubblica su HTTPS con failover tra diversi endpoint. Se la verifica del certificato fallisce (CA locale mancante) riprova senza verifica; per impedire questo comportamento usa `--strict-tls`. Se la rete blocca il traffico esterno, la ricerca non sarà disponibile ma il player funzionerà normalmente.

### Frecce di navigazione non funzionano

Usa un terminale che supporta le sequenze ANSI (qualsiasi terminale moderno). Evita IDE senza terminale integrato.

---

## 🧪 Sviluppo e test

```bash
make test       # go vet (linux/windows/freebsd) + go test -race ./...
```

### Versioni e release

Ogni commit riceve automaticamente un tag di versione (`vX.Y.Z`, patch +1) tramite l'hook `.githooks/post-commit`. Per attivarlo dopo il clone:

```bash
make hooks      # core.hooksPath=.githooks e push.followTags=true
make version    # versione corrente derivata da git describe
```

Dopo ogni commit l'hook ricompila anche `dist/radioplayer-linux-amd64` (salta con `RADIOPLAYER_NO_BUILD=1`).

Con `git push` i tag partono insieme ai commit e il workflow `Release` pubblica su GitHub una release con i binari e `SHA256SUMS`. La versione mostrata da `--version` viene iniettata in fase di build dal tag. Per saltare il tag di un singolo commit usa `git -c core.hooksPath=/dev/null commit ...`.

---

## 📜 Licenza

Distribuito sotto la **GNU General Public License v3.0**.

```
Copyright (C) 2025–2026 Andres Zanzani <azanzani@gmail.com>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.
```

---

## 👨‍💻 Autore

**Andres Zanzani**

- 📧 [azanzani@gmail.com](mailto:azanzani@gmail.com)
- 🐙 GitHub: [@buzzqw](https://github.com/buzzqw)

---

## 🤝 Contribuire

1. Fai un fork del repository
2. Crea un branch (`git checkout -b feature/nuova-funzione`)
3. Fai commit delle modifiche
4. Fai push del branch
5. Apri una **Pull Request**

Per bug e richieste di funzionalità usa la sezione [Issues](https://github.com/buzzqw/radioplayer/issues).

---

<div align="center">

🎵 **Buon ascolto!** 🎵

*Fatto con ❤️ e Go*

</div>

---

## ❤️ Sostieni il progetto / Support the project

Se questo progetto ti è utile, puoi offrirmi un caffè su Ko-fi o con PayPal:
ogni contributo aiuta a mantenerlo vivo e aggiornato.

If you find this project useful, you can buy me a coffee on Ko-fi or via PayPal —
every contribution helps keep it alive.

[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support%20me-FF5E5B?style=for-the-badge&logo=ko-fi&logoColor=white)](https://ko-fi.com/buzzqw)
[![PayPal](https://img.shields.io/badge/PayPal-Donate-00457C?style=for-the-badge&logo=paypal&logoColor=white)](https://paypal.me/buzzqw)
