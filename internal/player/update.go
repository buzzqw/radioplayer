package player

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/buzzqw/radioplayer/internal/logging"
	"github.com/buzzqw/radioplayer/internal/models"
	"github.com/buzzqw/radioplayer/internal/notify"
	"github.com/buzzqw/radioplayer/internal/update"
)

// updateCheckInterval is how often the automatic check may contact GitHub.
const updateCheckInterval = 24 * time.Hour

// updateChoiceCount is the number of rows in the update overlay.
const updateChoiceCount = 4

// Replaced in tests.
var (
	latestReleaseFn = update.Latest
	installUpdateFn = update.Install
	openURLFn       = update.OpenURL
	notifyUpdateFn  = notify.Show
)

// maybeCheckUpdates starts the daily background check (disabled by
// --no-update-check, by config, and for development builds without a tag).
func (p *RadioPlayer) maybeCheckUpdates() {
	if p.Options.NoUpdateCheck {
		return
	}
	p.mu.RLock()
	enabled := p.CheckUpdates
	last := p.LastUpdateCheck
	p.mu.RUnlock()

	if !enabled || !update.Comparable(models.Version) {
		return
	}
	if last > 0 && time.Since(time.Unix(last, 0)) < updateCheckInterval {
		return
	}
	fetch := latestReleaseFn
	go p.checkUpdateWith(fetch)
}

// checkUpdate looks for a newer release and, if found, alerts the user.
func (p *RadioPlayer) checkUpdate() {
	p.checkUpdateWith(latestReleaseFn)
}

func (p *RadioPlayer) checkUpdateWith(fetch func(context.Context, string) (update.Release, error)) {
	notify := notifyUpdateFn
	rel, err := fetch(context.Background(), update.LatestURL)
	if err != nil {
		logging.Default().Info("Controllo aggiornamenti non riuscito: %v", err)
		return
	}

	p.mu.Lock()
	p.LastUpdateCheck = time.Now().Unix()
	cur := models.Version
	skipped := p.SkippedVersion
	p.mu.Unlock()
	p.SaveUserConfig()

	if !update.Newer(rel.Tag, cur) || rel.Tag == skipped {
		logging.Default().Info("Nessun aggiornamento (installata %s, ultima %s)", cur, rel.Tag)
		return
	}

	assetName, _ := update.AssetName(runtime.GOOS, runtime.GOARCH)
	p.mu.Lock()
	p.UpdateAvailable = true
	p.UpdateVersion = rel.Tag
	p.UpdateURL = rel.URL
	p.updateAssetURL = rel.AssetURL(assetName)
	p.updateSumsURL = rel.AssetURL(update.ChecksumsName)
	p.UpdateSelectedIdx = 0
	p.UpdateBusy = false
	p.UpdateProgress = 0
	p.UpdateStatus = ""
	p.UpdateError = ""
	p.UpdateDone = false
	p.showTempMessageLocked("⬆️ Nuova versione " + rel.Tag + " disponibile — premi U per aggiornare")
	p.mu.Unlock()

	logging.Default().Info("Nuova versione disponibile: %s (installata %s)", rel.Tag, cur)
	notify(fmt.Sprintf("Nuova versione %s disponibile — premi U in radioplayer", rel.Tag))
	p.notifyUI()
}

// HasUpdate returns whether an update is available or was just installed.
func (p *RadioPlayer) HasUpdate() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.UpdateAvailable || p.UpdateDone
}

// OpenUpdateOverlay shows the update dialog.
func (p *RadioPlayer) OpenUpdateOverlay() {
	p.mu.Lock()
	if !p.UpdateAvailable && !p.UpdateDone {
		p.showTempMessageLocked("✅ Nessun aggiornamento disponibile")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	p.ShowUpdateOverlay = true
	p.UpdateSelectedIdx = 0
	p.mu.Unlock()
	p.notifyUI()
}

// CloseUpdateOverlay hides the update dialog.
func (p *RadioPlayer) CloseUpdateOverlay() {
	p.mu.Lock()
	p.ShowUpdateOverlay = false
	p.mu.Unlock()
	p.notifyUI()
}

// MoveUpdateSelection moves the update dialog selection.
func (p *RadioPlayer) MoveUpdateSelection(delta int) {
	p.mu.Lock()
	if p.UpdateBusy {
		p.mu.Unlock()
		return
	}
	n := updateChoiceCount
	if p.UpdateDone {
		n = 2
	}
	p.UpdateSelectedIdx = ((p.UpdateSelectedIdx+delta)%n + n) % n
	p.mu.Unlock()
	p.notifyUI()
}

// ConfirmUpdateSelection runs the selected update-dialog action.
func (p *RadioPlayer) ConfirmUpdateSelection() {
	p.mu.RLock()
	busy := p.UpdateBusy
	done := p.UpdateDone
	idx := p.UpdateSelectedIdx
	p.mu.RUnlock()
	if busy {
		return
	}
	if done {
		// Dopo l'installazione: 0 = esci, altrimenti chiudi.
		if idx == 0 {
			p.RequestQuit()
			return
		}
		p.CloseUpdateOverlay()
		return
	}

	switch idx {
	case 0:
		p.startUpdateInstall()
	case 1:
		p.openUpdatePage()
	case 2:
		p.skipUpdateVersion()
	default:
		p.CloseUpdateOverlay()
	}
}

func (p *RadioPlayer) startUpdateInstall() {
	p.mu.Lock()
	if p.UpdateBusy || !p.UpdateAvailable {
		p.mu.Unlock()
		return
	}
	if !update.Comparable(models.Version) {
		p.UpdateError = "le build di sviluppo non possono aggiornarsi da sole"
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	assetName, ok := update.AssetName(runtime.GOOS, runtime.GOARCH)
	if !ok {
		p.UpdateError = fmt.Sprintf("aggiornamento automatico non disponibile per %s/%s", runtime.GOOS, runtime.GOARCH)
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	assetURL, sumsURL, version := p.updateAssetURL, p.updateSumsURL, p.UpdateVersion
	p.UpdateBusy = true
	p.UpdateProgress = 0
	p.UpdateStatus = "Download in corso..."
	p.UpdateError = ""
	p.mu.Unlock()
	p.notifyUI()

	install := installUpdateFn
	notify := notifyUpdateFn

	exe, err := os.Executable()
	if err == nil {
		if resolved, rerr := filepath.EvalSymlinks(exe); rerr == nil {
			exe = resolved
		}
	}
	if err != nil {
		p.finishUpdateError(err)
		return
	}

	go func() {
		lastPct := -1
		err := install(context.Background(), assetURL, sumsURL, assetName, exe, func(doneBytes, total int64) {
			pct := 0
			if total > 0 {
				pct = int(doneBytes * 100 / total)
			}
			if pct == lastPct {
				return
			}
			lastPct = pct
			p.mu.Lock()
			p.UpdateProgress = pct
			p.mu.Unlock()
			p.notifyUI()
		})

		p.mu.Lock()
		p.UpdateBusy = false
		if err != nil {
			p.UpdateError = err.Error()
			p.UpdateStatus = ""
		} else {
			p.UpdateDone = true
			p.UpdateAvailable = false
			p.UpdateProgress = 100
			p.UpdateStatus = version + " installata: chiudi e riavvia radioplayer"
		}
		p.mu.Unlock()

		if err != nil {
			logging.Default().Error("Aggiornamento non riuscito: %v", err)
		} else {
			logging.Default().Info("Aggiornamento installato: %s", version)
			notify("Radio Player aggiornato a " + version + " — riavvia per usarlo")
		}
		p.notifyUI()
	}()
}

func (p *RadioPlayer) finishUpdateError(err error) {
	p.mu.Lock()
	p.UpdateBusy = false
	p.UpdateStatus = ""
	p.UpdateError = err.Error()
	p.mu.Unlock()
	logging.Default().Error("Aggiornamento non riuscito: %v", err)
	p.notifyUI()
}

func (p *RadioPlayer) openUpdatePage() {
	p.mu.RLock()
	url := p.UpdateURL
	p.mu.RUnlock()
	if url == "" {
		p.mu.Lock()
		p.UpdateError = "pagina della release non disponibile"
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	p.mu.Lock()
	if err := openURLFn(url); err != nil {
		p.UpdateError = "impossibile aprire il browser: " + err.Error()
	} else {
		p.UpdateStatus = "Pagina della release aperta nel browser"
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) skipUpdateVersion() {
	p.mu.Lock()
	p.SkippedVersion = p.UpdateVersion
	p.UpdateAvailable = false
	p.ShowUpdateOverlay = false
	p.showTempMessageLocked("🔕 Aggiornamento " + p.UpdateVersion + " ignorato")
	p.mu.Unlock()
	p.SaveUserConfig()
	p.notifyUI()
}
