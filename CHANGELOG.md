# Changelog

## Non rilasciato

### Migrazione a Go

- Il progetto è stato riscritto in Go (singolo binario statico, TUI Bubble Tea).
  L'ultima versione Python (3.1.0) resta consultabile sul branch
  `archive/python` e sul tag `v3.1.0-python`. Le voci seguenti e quelle
  precedenti si riferiscono alla versione Python.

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
