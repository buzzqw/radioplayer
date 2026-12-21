package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/buzzqw/radioplayer/internal/config"
	"github.com/buzzqw/radioplayer/internal/logging"
	"github.com/buzzqw/radioplayer/internal/m3u"
	"github.com/buzzqw/radioplayer/internal/models"
	"github.com/buzzqw/radioplayer/internal/player"
	"github.com/buzzqw/radioplayer/internal/ui"
	"github.com/buzzqw/radioplayer/internal/update"
	"github.com/mattn/go-isatty"
)

type cliOptions struct {
	fileArg         string
	version         bool
	installShortcut bool
	removeShortcut  bool
	checkUpdate     bool
	noUpdateCheck   bool
	noTray          bool
	noColor         bool
	noEmoji         bool
	noMouse         bool
	noAnimation     bool
	volume          *int
	ao              string
	list            bool
	choose          bool
	last            bool
	debug           bool
	strictTLS       bool
}

var (
	findM3UFilesFn = findM3UFiles
	loadConfigFn   = config.LoadConfig
	isTerminalFn   = func() bool {
		return isatty.IsTerminal(os.Stdin.Fd()) || isatty.IsCygwinTerminal(os.Stdin.Fd())
	}
)

func findM3UFiles() []string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe))
	}
	if cwd, err := os.Getwd(); err == nil {
		dirs = append(dirs, cwd)
	}
	// Playlist created by offerDefaultPlaylist (also found when started from a menu shortcut).
	dirs = append(dirs, config.GetConfigDir())
	return m3u.DiscoverM3UFiles(dirs...)
}

func expandUser(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			if len(p) == 1 {
				return home
			}
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func parseArgs(args []string, out io.Writer) (cliOptions, error) {
	var opts cliOptions
	fs := flag.NewFlagSet("radioplayer", flag.ContinueOnError)
	fs.SetOutput(out)

	var volVal int
	volSet := false

	fs.BoolVar(&opts.version, "version", false, "mostra la versione ed esce")
	fs.BoolVar(&opts.installShortcut, "install-shortcut", false, "crea il collegamento nel menu delle applicazioni ed esce")
	fs.BoolVar(&opts.removeShortcut, "remove-shortcut", false, "rimuove il collegamento dal menu delle applicazioni ed esce")
	fs.BoolVar(&opts.checkUpdate, "check-update", false, "controlla se esiste una versione più recente ed esce")
	fs.BoolVar(&opts.noUpdateCheck, "no-update-check", false, "disabilita il controllo automatico degli aggiornamenti")
	fs.BoolVar(&opts.noTray, "no-tray", false, "disabilita l'icona nel system tray")
	fs.BoolVar(&opts.noColor, "no-color", false, "disabilita i colori (anche NO_COLOR)")
	fs.BoolVar(&opts.noEmoji, "no-emoji", false, "sostituisce le emoji con simboli ASCII")
	fs.BoolVar(&opts.noMouse, "no-mouse", false, "disabilita il supporto mouse")
	fs.BoolVar(&opts.noAnimation, "no-animation", false, "disabilita le animazioni (equalizer, lampeggio)")
	fs.Func("volume", "volume iniziale (0-100)", func(s string) error {
		v, err := strconv.Atoi(s)
		if err != nil {
			return err
		}
		if v < 0 {
			v = 0
		} else if v > 100 {
			v = 100
		}
		volVal = v
		volSet = true
		return nil
	})
	fs.StringVar(&opts.ao, "ao", "", "driver audio mpv (es. null, pulse, pipewire)")
	fs.BoolVar(&opts.list, "list", false, "elenca le stazioni della playlist ed esce")
	fs.BoolVar(&opts.choose, "choose", false, "mostra sempre la scelta della playlist")
	fs.BoolVar(&opts.last, "last", false, "riprendi l'ultima playlist usata")
	fs.BoolVar(&opts.debug, "debug", false, "abilita il log su file")
	fs.BoolVar(&opts.strictTLS, "strict-tls", false, "non consentire il fallback senza verifica del certificato TLS per RadioBrowser")

	fs.Usage = func() {
		_, _ = fmt.Fprintf(out, "Uso: radioplayer [opzioni] [file.m3u]\n\n")
		_, _ = fmt.Fprintf(out, "Radio Player M3U - lettore radio da terminale\n\nOpzioni:\n")
		_, _ = fmt.Fprintf(out, "  --version        mostra la versione ed esce\n")
		_, _ = fmt.Fprintf(out, "  --install-shortcut  crea il collegamento nel menu delle applicazioni ed esce\n")
		_, _ = fmt.Fprintf(out, "  --remove-shortcut   rimuove il collegamento dal menu delle applicazioni ed esce\n")
		_, _ = fmt.Fprintf(out, "  --check-update      controlla se esiste una versione più recente ed esce\n")
		_, _ = fmt.Fprintf(out, "  --no-update-check   disabilita il controllo automatico degli aggiornamenti\n")
		_, _ = fmt.Fprintf(out, "  --no-tray        disabilita l'icona nel system tray\n")
		_, _ = fmt.Fprintf(out, "  --no-color       disabilita i colori (anche NO_COLOR)\n")
		_, _ = fmt.Fprintf(out, "  --no-emoji       sostituisce le emoji con simboli ASCII\n")
		_, _ = fmt.Fprintf(out, "  --no-mouse       disabilita il supporto mouse\n")
		_, _ = fmt.Fprintf(out, "  --no-animation   disabilita le animazioni\n")
		_, _ = fmt.Fprintf(out, "  --volume 0-100   volume iniziale\n")
		_, _ = fmt.Fprintf(out, "  --ao DRIVER      driver audio mpv (es. null, pulse, pipewire)\n")
		_, _ = fmt.Fprintf(out, "  --list           elenca le stazioni della playlist ed esce\n")
		_, _ = fmt.Fprintf(out, "  --choose         mostra sempre la scelta della playlist\n")
		_, _ = fmt.Fprintf(out, "  --last           riprendi l'ultima playlist usata\n")
		_, _ = fmt.Fprintf(out, "  --debug          abilita il log su file\n")
		_, _ = fmt.Fprintf(out, "  --strict-tls     non consentire il fallback senza verifica TLS per RadioBrowser\n")
		_, _ = fmt.Fprintf(out, "  -h, --help       mostra questo aiuto ed esce\n")
	}

	// Reorder args so positional file argument can appear before or after flags (like Python argparse).
	var flagArgs []string
	var posArgs []string
	takesValue := map[string]bool{"--volume": true, "-volume": true, "--ao": true, "-ao": true}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			posArgs = append(posArgs, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flagArgs = append(flagArgs, a)
			if !strings.Contains(a, "=") && takesValue[a] && i+1 < len(args) {
				i++
				flagArgs = append(flagArgs, args[i])
			}
		} else {
			posArgs = append(posArgs, a)
		}
	}

	if err := fs.Parse(flagArgs); err != nil {
		return opts, err
	}
	if volSet {
		opts.volume = &volVal
	}
	if len(posArgs) > 1 {
		return opts, fmt.Errorf("troppi argomenti posizionali: %v", posArgs)
	}
	if len(posArgs) == 1 {
		opts.fileArg = posArgs[0]
	}
	return opts, nil
}

func resolveM3UFile(fileArg string, forceChoose, useLast bool, in io.Reader, out io.Writer) string {
	if fileArg != "" {
		path := expandUser(fileArg)
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			_, _ = fmt.Fprintf(out, "❌ File non trovato: %s\n", path)
			return ""
		}
		return path
	}

	if useLast && !forceChoose {
		if last := loadConfigFn().LastM3U; last != nil && *last != "" {
			path := expandUser(*last)
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				_, _ = fmt.Fprintf(out, "📂 Riprendo l'ultima playlist: %s\n", path)
				return path
			}
		}
	}

	m3uFiles := findM3UFilesFn()
	if len(m3uFiles) == 0 {
		if path := offerDefaultPlaylist(in, out); path != "" {
			return path
		}
		cwd, _ := os.Getwd()
		_, _ = fmt.Fprintln(out, "❌ Nessun file M3U trovato")
		_, _ = fmt.Fprintf(out, "   Directory corrente: %s\n", cwd)
		_, _ = fmt.Fprintln(out, "   Uso: radioplayer [file.m3u]")
		return ""
	}

	if len(m3uFiles) == 1 {
		_, _ = fmt.Fprintf(out, "📂 File M3U trovato: %s\n", m3uFiles[0])
		return m3uFiles[0]
	}

	_, _ = fmt.Fprintln(out, "📂 File M3U disponibili:")
	for i, f := range m3uFiles {
		_, _ = fmt.Fprintf(out, "   %d. %s\n", i+1, f)
	}
	_, _ = fmt.Fprintln(out)

	scanner := bufio.NewScanner(in)
	for {
		_, _ = fmt.Fprintf(out, "Scegli il file da usare (1-%d, q per uscire): ", len(m3uFiles))
		if !scanner.Scan() {
			_, _ = fmt.Fprintln(out, "\n👋 Annullato")
			return ""
		}
		raw := strings.TrimSpace(scanner.Text())
		lc := strings.ToLower(raw)
		if lc == "q" || lc == "quit" || lc == "esc" {
			_, _ = fmt.Fprintln(out, "👋 Annullato")
			return ""
		}
		idx, err := strconv.Atoi(raw)
		if err != nil {
			_, _ = fmt.Fprintln(out, "❌ Inserisci un numero valido")
			continue
		}
		idx--
		if idx >= 0 && idx < len(m3uFiles) {
			return m3uFiles[idx]
		}
		_, _ = fmt.Fprintf(out, "❌ Inserisci un numero tra 1 e %d\n", len(m3uFiles))
	}
}

func listStations(path string, out io.Writer) int {
	stations, err := m3u.ParseFile(path)
	if err != nil {
		_, _ = fmt.Fprintf(out, "❌ Impossibile leggere %s: %v\n", path, err)
		return 1
	}
	if len(stations) == 0 {
		_, _ = fmt.Fprintf(out, "❌ Nessuna stazione trovata in %s\n", path)
		return 1
	}

	_, _ = fmt.Fprintf(out, "%4s  %-16s  %-40s  URL\n", "#", "Gruppo", "Nome")
	for i, st := range stations {
		grp := st.Group()
		if len([]rune(grp)) > 16 {
			grp = string([]rune(grp)[:16])
		}
		name := st.Name
		if len([]rune(name)) > 40 {
			name = string([]rune(name)[:40])
		}
		_, _ = fmt.Fprintf(out, "%4d  %-16s  %-40s  %s\n", i+1, grp, name, st.URL)
	}
	_, _ = fmt.Fprintf(out, "\n%d stazioni\n", len(stations))
	return 0
}

func run(args []string, in io.Reader, out io.Writer) int {
	opts, err := parseArgs(args, out)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		_, _ = fmt.Fprintf(out, "❌ %v\n", err)
		return 2
	}

	if opts.version {
		_, _ = fmt.Fprintf(out, "Radio Player M3U v%s\n", models.Version)
		return 0
	}

	if exe, exeErr := os.Executable(); exeErr == nil {
		update.CleanupOldBinary(exe)
	}

	if opts.checkUpdate {
		return checkUpdate(out)
	}

	if opts.installShortcut {
		if !shortcutSupportedFn() {
			_, _ = fmt.Fprintln(out, "❌ Collegamenti nel menu non supportati su questa piattaforma")
			return 1
		}
		if !createShortcut(out) {
			return 1
		}
		return 0
	}

	if opts.removeShortcut {
		if !shortcutSupportedFn() {
			_, _ = fmt.Fprintln(out, "❌ Collegamenti nel menu non supportati su questa piattaforma")
			return 1
		}
		if err := shortcutRemoveFn(); err != nil {
			_, _ = fmt.Fprintf(out, "❌ Collegamento non rimosso: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintln(out, "✅ Collegamento rimosso")
		return 0
	}

	noColor := opts.noColor || os.Getenv("NO_COLOR") != ""

	_, _ = fmt.Fprintln(out, strings.Repeat("=", 70))
	_, _ = fmt.Fprintf(out, "Radio Player M3U v%s\n", models.Version)
	_, _ = fmt.Fprintln(out, "Copyright (C) 2025 Andres Zanzani <azanzani@gmail.com>")
	_, _ = fmt.Fprintln(out, strings.Repeat("=", 70))
	_, _ = fmt.Fprintln(out)

	m3uFile := resolveM3UFile(opts.fileArg, opts.choose, opts.last, in, out)
	if m3uFile == "" {
		return 1
	}

	if opts.list {
		return listStations(m3uFile, out)
	}

	if !isTerminalFn() {
		_, _ = fmt.Fprintln(out, "❌ Radio Player richiede un terminale interattivo (TTY)")
		return 1
	}

	ensureMPV(runtime.GOOS, true, in, out)
	ensureShortcut(true, in, out)

	rp, err := player.New(player.Options{
		AudioDevice:   opts.ao,
		Color:         !noColor,
		NoEmoji:       opts.noEmoji,
		NoMouse:       opts.noMouse,
		NoAnimation:   opts.noAnimation,
		UseTray:       !opts.noTray,
		StrictTLS:     opts.strictTLS,
		InitialVolume: opts.volume,
		Debug:         opts.debug,
		NoUpdateCheck: opts.noUpdateCheck,
	})
	if err != nil {
		_, _ = fmt.Fprintf(out, "❌ %v\n", err)
		return 1
	}

	if !rp.LoadM3U(m3uFile) {
		_, _ = fmt.Fprintf(out, "❌ Impossibile caricare %s\n", m3uFile)
		return 1
	}

	if opts.UseTrayEnabled() {
		if !rp.Tray.Start() {
			msg := rp.Tray.ErrorMessage()
			if msg != "" {
				_, _ = fmt.Fprintf(out, "⚠️  %s\n\n", msg)
			}
		}
	}

	logging.Default().SetConsoleLogging(false)

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, shutdownSignals()...)
	doneCh := make(chan struct{})
	go func() {
		select {
		case sig := <-sigCh:
			logging.Default().Warn("Ricevuto segnale %v, chiusura in corso...", sig)
			rp.RequestQuit()
		case <-doneCh:
		}
	}()

	runErr := ui.Run(rp, !noColor)
	close(doneCh)
	signal.Stop(sigCh)

	rp.Cleanup()
	logging.Default().SetConsoleLogging(true)
	logging.Default().Close()

	if runErr != nil {
		_, _ = fmt.Fprintf(out, "❌ Errore: %v\n", runErr)
		_, _ = fmt.Fprintln(out, "👋 Arrivederci!")
		return 1
	}

	_, _ = fmt.Fprintln(out, "👋 Arrivederci!")
	logging.Default().Info("Applicazione terminata")
	return 0
}

func (o cliOptions) UseTrayEnabled() bool {
	return !o.noTray
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout))
}

// latestReleaseFn is replaced in tests.
var latestReleaseFn = func() (update.Release, error) {
	return update.Latest(context.Background(), update.LatestURL)
}

func checkUpdate(out io.Writer) int {
	r, err := latestReleaseFn()
	if err != nil {
		_, _ = fmt.Fprintf(out, "❌ Controllo aggiornamenti fallito: %v\n", err)
		return 1
	}
	if update.Newer(r.Tag, models.Version) {
		_, _ = fmt.Fprintf(out, "⬆️  Disponibile la versione %s (installata: %s)\n   %s\n", r.Tag, models.Version, r.URL)
	} else if !update.Comparable(models.Version) {
		_, _ = fmt.Fprintf(out, "ℹ️  Build di sviluppo (%s): l'ultima release è %s\n   %s\n", models.Version, r.Tag, r.URL)
	} else {
		_, _ = fmt.Fprintf(out, "✅ Sei aggiornato (versione %s, ultima release %s)\n", models.Version, r.Tag)
	}
	return 0
}
