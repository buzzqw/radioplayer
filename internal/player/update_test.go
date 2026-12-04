package player

import (
	"context"
	"errors"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/buzzqw/radioplayer/internal/config"
	"github.com/buzzqw/radioplayer/internal/models"
	"github.com/buzzqw/radioplayer/internal/update"
)

func setTestVersion(t *testing.T, v string) {
	t.Helper()
	old := models.Version
	models.Version = v
	t.Cleanup(func() { models.Version = old })
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condizione non verificata entro il timeout")
}

func TestCheckUpdateFindsNewVersion(t *testing.T) {
	p := newTestPlayer(t)
	setTestVersion(t, "4.0.0")

	assetName, ok := update.AssetName(runtime.GOOS, runtime.GOARCH)
	if !ok {
		t.Skip("piattaforma senza asset di release")
	}

	oldLatest, oldNotify := latestReleaseFn, notifyUpdateFn
	t.Cleanup(func() { latestReleaseFn, notifyUpdateFn = oldLatest, oldNotify })

	var notified string
	latestReleaseFn = func(context.Context, string) (update.Release, error) {
		return update.Release{
			Tag: "v9.0.0",
			URL: "https://example/rel",
			Assets: []update.Asset{
				{Name: assetName, URL: "https://example/a"},
				{Name: update.ChecksumsName, URL: "https://example/sums"},
			},
		}, nil
	}
	notifyUpdateFn = func(msg string) { notified = msg }

	p.checkUpdate()

	if !p.UpdateAvailable || p.UpdateVersion != "v9.0.0" {
		t.Fatalf("update non rilevato: %+v", p.UpdateVersion)
	}
	if p.updateAssetURL != "https://example/a" || p.updateSumsURL != "https://example/sums" {
		t.Fatalf("asset url = %q / %q", p.updateAssetURL, p.updateSumsURL)
	}
	if p.UpdateURL != "https://example/rel" {
		t.Fatalf("release url = %q", p.UpdateURL)
	}
	if notified == "" {
		t.Fatal("nessuna notifica desktop")
	}
	if p.TempMessage == "" {
		t.Fatal("nessun messaggio in UI")
	}

	cfg := config.LoadConfigFrom(config.ConfigFilePath())
	if cfg.LastUpdateCheck == 0 {
		t.Fatal("last_update_check non salvato")
	}
}

func TestCheckUpdateSkipsSkippedAndOlderVersions(t *testing.T) {
	p := newTestPlayer(t)
	setTestVersion(t, "4.0.0")
	p.SkippedVersion = "v9.0.0"

	oldLatest := latestReleaseFn
	t.Cleanup(func() { latestReleaseFn = oldLatest })
	latestReleaseFn = func(context.Context, string) (update.Release, error) {
		return update.Release{Tag: "v9.0.0"}, nil
	}
	p.checkUpdate()
	if p.UpdateAvailable {
		t.Fatal("versione ignorata non doveva essere proposta")
	}

	latestReleaseFn = func(context.Context, string) (update.Release, error) {
		return update.Release{Tag: "v4.0.0"}, nil
	}
	p.checkUpdate()
	if p.UpdateAvailable {
		t.Fatal("stessa versione non doveva essere proposta")
	}
}

func TestCheckUpdateIgnoresNetworkErrors(t *testing.T) {
	p := newTestPlayer(t)
	setTestVersion(t, "4.0.0")
	oldLatest := latestReleaseFn
	t.Cleanup(func() { latestReleaseFn = oldLatest })
	latestReleaseFn = func(context.Context, string) (update.Release, error) {
		return update.Release{}, errors.New("rete assente")
	}
	p.checkUpdate()
	if p.UpdateAvailable || p.LastUpdateCheck != 0 {
		t.Fatal("errore di rete non deve segnare il controllo come riuscito")
	}
}

func TestStartUpdateInstallSuccess(t *testing.T) {
	p := newTestPlayer(t)
	setTestVersion(t, "4.0.0")
	p.UpdateAvailable = true
	p.UpdateVersion = "v9.0.0"
	p.updateAssetURL = "https://example/a"
	p.updateSumsURL = "https://example/s"

	oldInstall, oldNotify := installUpdateFn, notifyUpdateFn
	t.Cleanup(func() { installUpdateFn, notifyUpdateFn = oldInstall, oldNotify })
	notifyUpdateFn = func(string) {}

	var gotAsset, gotSums string
	installUpdateFn = func(_ context.Context, assetURL, sumsURL, assetName, target string, progress update.ProgressFunc) error {
		gotAsset, gotSums = assetURL, sumsURL
		if assetName == "" || target == "" {
			t.Errorf("asset=%q target=%q", assetName, target)
		}
		if progress != nil {
			progress(50, 100)
			progress(100, 100)
		}
		return nil
	}

	p.startUpdateInstall()
	waitFor(t, func() bool {
		p.mu.RLock()
		defer p.mu.RUnlock()
		return !p.UpdateBusy && p.UpdateDone
	})
	if gotAsset != "https://example/a" || gotSums != "https://example/s" {
		t.Fatalf("url passati = %q / %q", gotAsset, gotSums)
	}
	if p.UpdateAvailable {
		t.Fatal("update doveva sparire dopo l'installazione")
	}
	if p.UpdateProgress != 100 || p.UpdateStatus == "" {
		t.Fatalf("stato finale = %d%% %q", p.UpdateProgress, p.UpdateStatus)
	}
}

func TestStartUpdateInstallError(t *testing.T) {
	p := newTestPlayer(t)
	setTestVersion(t, "4.0.0")
	p.UpdateAvailable = true
	p.UpdateVersion = "v9.0.0"

	oldInstall := installUpdateFn
	t.Cleanup(func() { installUpdateFn = oldInstall })
	installUpdateFn = func(context.Context, string, string, string, string, update.ProgressFunc) error {
		return errors.New("disco pieno")
	}

	p.startUpdateInstall()
	waitFor(t, func() bool {
		p.mu.RLock()
		defer p.mu.RUnlock()
		return !p.UpdateBusy && p.UpdateError != ""
	})
	if p.UpdateDone || p.UpdateAvailable != true {
		t.Fatal("installazione fallita non deve risultare completata")
	}
}

func TestConfirmUpdateSkip(t *testing.T) {
	p := newTestPlayer(t)
	p.UpdateAvailable = true
	p.UpdateVersion = "v9.0.0"
	p.ShowUpdateOverlay = true
	p.UpdateSelectedIdx = 2

	p.ConfirmUpdateSelection()

	if p.SkippedVersion != "v9.0.0" {
		t.Fatalf("skipped = %q", p.SkippedVersion)
	}
	if p.UpdateAvailable || p.ShowUpdateOverlay {
		t.Fatal("update doveva essere nascosto")
	}
}

func TestMaybeCheckUpdatesRespectsConfig(t *testing.T) {
	p := newTestPlayer(t)
	setTestVersion(t, "4.0.0")

	oldLatest := latestReleaseFn
	t.Cleanup(func() { latestReleaseFn = oldLatest })
	called := make(chan struct{}, 1)
	latestReleaseFn = func(context.Context, string) (update.Release, error) {
		select {
		case called <- struct{}{}:
		default:
		}
		return update.Release{Tag: "4.0.0"}, nil
	}
	wasCalled := func() bool {
		select {
		case <-called:
			return true
		case <-time.After(50 * time.Millisecond):
			return false
		}
	}

	p.CheckUpdates = false
	p.maybeCheckUpdates()
	if wasCalled() {
		t.Fatal("controllo eseguito con check_updates=false")
	}

	p.CheckUpdates = true
	p.LastUpdateCheck = time.Now().Unix()
	p.maybeCheckUpdates()
	if wasCalled() {
		t.Fatal("controllo eseguito prima delle 24 ore")
	}

	p.Options.NoUpdateCheck = true
	p.LastUpdateCheck = 0
	p.maybeCheckUpdates()
	if wasCalled() {
		t.Fatal("controllo eseguito con --no-update-check")
	}

	p.Options.NoUpdateCheck = false
	p.maybeCheckUpdates()
	if !wasCalled() {
		t.Fatal("controllo non eseguito quando dovuto")
	}
	waitFor(t, func() bool {
		_, err := os.Stat(config.ConfigFilePath())
		return err == nil
	})
}
