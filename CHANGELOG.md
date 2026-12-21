# Changelog

## 4.0.18 — 2026-12-21

### Novità

- **Ricerca RadioBrowser** (`b`): con `E` si apre il file M3U attivo
  nell'editor predefinito; quando l'editor viene chiuso, la playlist viene
  ricaricata dal file e il Browse aggiorna le stazioni già presenti.

## 4.0.17 — 2026-12-21

### Novità

- **Ricerca RadioBrowser** (`b`): l'anteprima si avvia con `Ctrl+P`, così è
  possibile digitare liberamente `p`/`P` nel campo di ricerca (es. "Play Radio").
  Sotto i risultati viene mostrato l'URL della stazione selezionata e la ricerca
  accetta anche l'URL completo dello stream oltre al nome.

## 4.0.16 — 2026-12-21

### Novità

- Pannello **Brani Recenti** interattivo: `Tab`/`Shift+Tab` o click per
  selezionare un brano, `↑`/`↓` per spostarsi, `Invio` (o doppio click) per
  aprire il browser con la ricerca del brano.

## 4.0.15 — 2026-12-21

### Usabilità e prestazioni

- Guida `?` su due colonne sugli schermi larghi: tutte le scorciatoie sono
  visibili a 110×30 senza scorrere; su schermi stretti resta a colonna singola.
- `Ctrl+U` pulisce il campo corrente in editor stazione, ricerca locale,
  ricerca RadioBrowser e ricerca cronologia.
- Cache dei box UI con chiave hash compatta: meno memoria occupata dai
  frammenti renderizzati e dalle chiavi di memoizzazione.

## 4.0.14 — 2026-12-21

### Correzioni e sicurezza

- Centralizzato l'elenco dei temi in `internal/theme`: il tema `contrast` non
  viene più perso al riavvio.
- Redatte credenziali, query string e frammenti dagli URL nei log.
- Risolte due data race: cache di `mpv.Binary()`/`ResetBinary()` e fallback TLS
  del client RadioBrowser.
- Scrittura atomica anche per configurazione, cronologia e playlist M3U;
  configurazione e cronologia salvate con permessi `0600`.
- Limite massimo di dimensione per il download degli aggiornamenti e di mpv,
  con client HTTP e timeout espliciti.
- `SanitizeConfig` accetta solo stringhe per i preferiti e rimuove i duplicati.

### Strumenti e qualità

- Nuovi target `make fmt`, `lint`, `cover`, `install`, `uninstall`, `release`.
- `install.sh`: controllo piattaforma e versione Go, opzioni `--help` e
  `--uninstall`.
- CI: verifica moduli (`go mod verify`, `go mod tidy -diff`), `shellcheck`,
  copertura e `govulncheck` con versione fissata.
- Fuzz test per parser M3U, configurazione, query RadioBrowser e metadati ICY.
- Test extra per tema config, URL redatti, scritture atomiche, download
  oversized e concorrenza di `mpv.Binary()`.
- Clock iniettabile nel modello UI per test deterministici.

## 4.0.13 — 2026-12-21

### Correzioni

- **Barra comandi**: tutte le scorciatoie sono nuovamente sempre visibili,
  riordinate in gruppi logici (riproduzione, ricerca, playlist, strumenti) con
  separatori visivi.

## 4.0.12 — 2026-12-21

### Novità

- **Interfaccia**: barra comandi compatta espandibile con `F1`, aiuto a
  sezioni scorrevole, pannello dettagli più chiaro, feed dei brani recenti
  visibile anche su terminali ridotti, header responsive e tema `contrast`.
- **Editor stazione**: cursore navigabile con `←`/`→`, `Home`/`End`, `Ctrl+A/E`
  e `Delete`, inserimento e cancellazione in mezzo al testo.
- **Ricerca**: tabella RadioBrowser adattiva, colonna dedicata per le stazioni
  già presenti, indicazione dell'ordinamento attivo e highlight Unicode corretto.
- **Mouse**: click su playlist, dispositivi audio e cronologia; doppio click
  sulla stazione per Play/Pausa.
- **Accessibilità**: nuove opzioni `--no-emoji`, `--no-mouse` e
  `--no-animation`.
- **Terminale**: titolo impostato su `RadioPlayer`; rimosso il ridimensionamento
  forzato della finestra all'avvio.
- Aggiunto `install.sh` per compilare dal sorgente e installare eseguibile e
  collegamento nel menu.

## 4.0.11 — 2026-12-04

### Novità

- **Aggiornamento automatico**: all'avvio (al massimo una volta ogni 24 ore)
  `radioplayer` controlla se esiste una release più recente e lo segnala con un
  avviso nella TUI e una notifica desktop. Con `U` si apre la finestra da cui
  scaricare e installare l'aggiornamento, aprire la pagina della release o
  ignorare quella versione.
- Il download verifica lo `SHA256SUMS` della release e sostituisce il binario in
  modo atomico; su Windows il vecchio eseguibile viene rimosso al riavvio.
- Nuova opzione `--no-update-check` e chiavi di configurazione `check_updates`,
  `last_update_check`, `skipped_version`. Le build di sviluppo non effettuano il
  controllo automatico.

## 4.0.8 — 2026-12-03

### Build

- L'hook `post-commit` ricompila anche il binario Linux
  (`dist/radioplayer-linux-amd64`) dopo aver creato il tag, così il binario
  locale è sempre aggiornato. `RADIOPLAYER_NO_BUILD=1` salta la build; un
  eventuale errore finisce in `dist-build.log` e non blocca il commit.

## 4.0.7 — 2026-12-03

### Novità

- Se non esiste nessun file M3U, all'avvio il programma propone di creare una
  playlist di esempio (`radio.m3u`, 10 stazioni verificate, incorporata nel
  binario) nella cartella di configurazione, invece di fermarsi con un errore.
  La cartella di configurazione è ora tra quelle in cui vengono cercati i `.m3u`.

## 4.0.6 — 2026-12-03

### Sicurezza

- Dipendenze: aggiornati `brotli` (1.2.7) e `klauspost/compress` (1.20.2), che
  correggono due vulnerabilità segnalate da `govulncheck` (allocazione
  eccessiva e panic nella decompressione), usate dalla libreria 7z.

## 4.0.5 — 2026-12-03

### Novità

- `--check-update`: controlla su GitHub se esiste una release più recente
  (solo su richiesta, nessuna chiamata automatica all'avvio).
- `--remove-shortcut`: rimuove il collegamento creato nel menu.

### Correzioni

- Registrazione: ffmpeg viene fermato inviando `q` sullo stdin, così su
  Windows chiude correttamente il file (prima veniva terminato a forza dopo
  2 secondi); attesa massima di 5 secondi.
- Registrazione: per sorgenti http(s) ffmpeg può usare solo protocolli di rete
  (`-protocol_whitelist`), quindi una playlist HLS ostile non può far leggere
  file locali; log di ffmpeg ridotti agli errori.

### Qualità

- Codice formattato con `gofmt`; la CI ora controlla la formattazione ed esegue
  `govulncheck` sulle dipendenze.

## 4.0.4 — 2026-12-03

Revisione di sicurezza e robustezza.

### Sicurezza

- Terminale: titoli ICY, nomi di stazioni, gruppi e dati di RadioBrowser vengono
  ripuliti da caratteri di controllo (ESC, OSC, C1) e da override bidi prima
  di essere mostrati: uno stream o una playlist ostile non può più inviare
  sequenze al terminale (cambio titolo, spostamenti del cursore, ecc.).
- mpv: l'URL viene passato dopo `--`, così un URL che inizia con `-` non può
  diventare un'opzione di mpv (per esempio `--script=...`).
- Socket IPC di mpv su Unix: directory privata con nome casuale (in
  `$XDG_RUNTIME_DIR` se disponibile) invece di un percorso prevedibile in
  `/tmp` che un altro utente locale poteva creare in anticipo.
- Notifiche: macOS esegue l'escape del backslash (iniezione AppleScript dai
  titoli dei brani); `notify-send` riceve `--` prima del testo.
- Salvataggio M3U: CR/LF rimossi dagli URL, niente iniezione di voci nella
  playlist.

### Robustezza

- ICY: `icy-metaint` limitato a 1 MiB (un server ostile poteva far allocare
  gigabyte di memoria).
- ICY: attesa di 5 s prima di riconnettersi se lo stream si chiude subito,
  invece di un ciclo continuo di richieste.
- RadioBrowser: risposte API limitate a 16 MiB.
- Registrazione: i caratteri di spaziatura speciali nei nomi file vengono
  sostituiti con uno spazio.

## 4.0.3 — 2026-12-03

Prima release della versione Go. Riassume anche le modifiche delle versioni
intermedie 4.0.0–4.0.2, che non sono state pubblicate.

### Migrazione a Go

- Il progetto è stato riscritto in Go (singolo binario statico, TUI Bubble Tea).
  L'ultima versione Python (3.1.0) resta consultabile sul branch
  `archive/python` e sul tag `v3.1.0-python`.
- README riscritto per Go e screenshot sostituiti con catture reali della TUI;
  tabelle dei comandi allineate alla schermata di aiuto.

### Build e release

- La versione mostrata da `--version` e nella UI deriva dal tag git (iniettata
  con `-ldflags`); senza tag vale `dev`. `make version` la stampa.
- Hook `.githooks/post-commit` (attivato con `make hooks`): ogni commit riceve
  un tag annotato `vX.Y.Z` (patch +1).
- Workflow `Release`: a ogni push di un tag `vX.Y.Z` esegue i test, compila
  tutte le piattaforme e pubblica la release con i binari e `SHA256SUMS`.

### Windows

- Lo zip di release `radioplayer-windows-amd64.zip` include `mpv.exe`
  (`make package-windows`; build pinnata di mpv con verifica SHA-256 e note di
  licenza in `THIRD-PARTY-WINDOWS.txt`).
- Ricerca di mpv: `RADIOPLAYER_MPV`, cartella dell'eseguibile (anche `mpv/`),
  cartella `mpv` della configurazione, `PATH`.
- Se mpv non viene trovato, all'avvio il programma propone di scaricarlo
  (~34 MB, verifica SHA-256, installazione in `%APPDATA%\radioplayer\mpv`).

### Collegamento nel menu

- All'avvio, se non esiste già, il programma offre di creare il collegamento
  nel menu Start (Windows) o delle applicazioni (Linux/FreeBSD, file
  `.desktop` con icona). Se rifiuti, ti chiede se vuoi essere interpellato di
  nuovo al prossimo avvio; se rispondi no, non lo chiede più.
- Nuova opzione `--install-shortcut` per creare il collegamento in qualsiasi
  momento.

### Privacy

- RadioBrowser: lo User-Agent non contiene più l'indirizzo email dell'autore.

## Versione Python (non rilasciato prima della migrazione)

Le voci seguenti e quelle precedenti si riferiscono alla versione Python.

### Correzioni

- UI: `pending_updates` ora è protetto da un lock e azzerato con snapshot
  atomico prima del rendering: i flag impostati dai thread di input, metadata
  e tray durante un refresh non vengono più persi.
- Compatibilità Python 3.8–3.11: rimossa una sequenza di escape dentro un'espressione
  f-string che impediva l'avvio del modulo `ui.py` su versioni < 3.12.
- MPV: il socket IPC include il PID, quindi due istanze dello stesso utente
  non si sovrascrivono più il socket; `start()` verifica che l'IPC risponda
  prima di dichiarare successo.
- MPV: `RadioPlayer.__init__` solleva `MPVNotFoundError` invece di chiamare
  `sys.exit()`, così la libreria resta utilizzabile e la CLI gestisce l'errore.
- Configurazione: percorsi nativi per piattaforma (`XDG_CONFIG_HOME`,
  Application Support su macOS, `APPDATA` su Windows) e validazione dei valori
  letti da disco.
- Metadata ICY: il parsing di `StreamTitle` gestisce gli apostrofi nei titoli.
- M3U: accettati percorsi locali e relativi oltre agli URL assoluti.

### Nuove funzionalità

- Riconnessione automatica allo stream con backoff esponenziale (max 5
  tentativi, azzerati dopo 30 s di riproduzione stabile), configurabile con
  `auto_reconnect`.
- Salto per iniziale universale con `j` + lettera: funziona anche per le
  lettere assegnate ai comandi (`p`, `n`, `x`, ...).
- `--strict-tls`: vieta il fallback TLS non verificato di RadioBrowser e
  segnala l'errore in modo esplicito.
- RadioBrowser: failover tra cinque endpoint pubblici e cache thread-safe.

### Progetto

- Aggiunti `LICENSE` (GPL-3.0) e workflow CI (pytest + ruff + pyright su
  Python 3.9–3.13); ruff e pyright ora passano senza errori.
- Test passati da 78 a 91.

- System tray: se `pystray` o il backend grafico mancano, all'avvio viene
  mostrato un avviso esplicito (con il comando di installazione) invece di
  disabilitare l'icona in silenzio.
- System tray: avvio più robusto, con log del backend usato e protezione degli
  aggiornamenti grafici da errori che non devono fermare il player.
- RadioBrowser: se la verifica del certificato TLS fallisce (CA locale mancante
  o certificato non valido) la ricerca riprova automaticamente senza verifica,
  invece di restare bloccata da un errore di rete.

### UX

- Menu del tray: stazione e titolo della traccia audio su righe separate.
- Menu del tray: volume con preset (0/25/50/75/100%), incrementi ±5% e muto
  con spunta; volume visibile anche nel tooltip.
- `python-xlib` aggiunto alle dipendenze Linux per il backend Xorg di pystray.

### Prestazioni

- UI Rich: refresh di orologio, uptime ed equalizer ogni 5 secondi (invece di
  ogni secondo); i messaggi temporanei non forzano più ridisegni a 10 fps.
  Consumo CPU ulteriormente ridotto.

## 3.1.0

### Correzioni

- Compatibilità Windows: import condizionati di `termios`/`tty`, input tramite `msvcrt`.
- Pausa reale tramite MPV (`pause`), non più solo mute.
- Navigazione, ricerca locale, paginazione e selezione ora rispettano i filtri attivi.
- I messaggi temporanei non restano più a schermo dopo la scadenza.
- Rimosso il markup Rich letterale dalla barra del volume.
- Salvataggio M3U con round-trip completo degli attributi (`tvg-id`, `tvg-logo`, `group-title`, durata, ecc.).
- Parsing M3U robusto con virgole in attributi e titoli.
- Eliminazione con doppia conferma e possibilità di annullare (`u`).
- Scrittura atomica della configurazione e debounce sul volume.
- Exit code corretti e messaggi di errore visibili anche dopo la chiusura della UI.
- `notify-send` non blocca più il thread dei metadata.
- `preexec_fn` sostituito da `start_new_session`.

### Prestazioni

- IPC MPV persistente su Unix.
- Metadata letti da MPV; monitor ICY solo come fallback.
- Rendering event-driven (~2,5 fps per l'equalizer) invece di 8 fps fissi.
- Cache della lista filtrata e mappa indice globale/posizione visibile.
- Thread dedicati per i loop, con generation-id.
- Tray aggiornato al massimo ogni 200 ms.
- RadioBrowser: HTTPS, timeout ridotto, cache delle query.

### UX

- Layout adattivo (full/compact/mini) in base al terminale.
- Selettore gruppi (`g`), vista solo preferiti (`f`).
- Tasti `x` stop, `n`/`N` stazione precedente/successiva, PageUp/PageDown, Home/End.
- Picker gruppi, ricerca RadioBrowser con “altri 20” (`Tab`), stato di errore di rete.
- Ripresa dell'ultima stazione selezionata; con `--last` anche dell'ultima playlist.
- Cronologia persistente.
- `--help`, `--version`, `--list`, `--choose`, `--no-tray`, `--no-color`, `--volume`, `--ao`, `--debug`.
- README aggiornato.

### Registrazione

- ffmpeg resta il metodo principale.
- Se ffmpeg manca o fallisce subito, fallback automatico a `stream-record` di MPV.

## 3.0.0

- Versione iniziale documentata.
