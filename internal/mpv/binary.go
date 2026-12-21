package mpv

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
)

// EnvBinary is the environment variable that overrides the mpv location.
const EnvBinary = "RADIOPLAYER_MPV"

var (
	binaryMu       sync.RWMutex
	binaryPath     string
	binaryResolved bool
)

// Binary returns the mpv executable to run. Lookup order:
//  1. $RADIOPLAYER_MPV
//  2. next to the radioplayer executable (bundled build, e.g. the Windows zip)
//  3. ManagedDir (mpv downloaded by radioplayer itself)
//  4. the PATH
//
// If nothing is found it returns "mpv" so the caller reports a normal
// "not found" error.
func Binary() string {
	binaryMu.RLock()
	if binaryResolved {
		p := binaryPath
		binaryMu.RUnlock()
		return p
	}
	binaryMu.RUnlock()

	binaryMu.Lock()
	defer binaryMu.Unlock()
	if !binaryResolved {
		exe, _ := os.Executable()
		binaryPath = resolveBinary(os.Getenv(EnvBinary), exe, ManagedDir(), runtime.GOOS)
		binaryResolved = true
	}
	return binaryPath
}

// ResetBinary forgets the cached lookup, e.g. after downloading mpv.
func ResetBinary() {
	binaryMu.Lock()
	binaryPath = ""
	binaryResolved = false
	binaryMu.Unlock()
}

func resolveBinary(override, exePath, managedDir, goos string) string {
	if override != "" {
		return override
	}
	name := "mpv"
	if goos == "windows" {
		name = "mpv.exe"
	}
	var cands []string
	if exePath != "" {
		dir := filepath.Dir(exePath)
		cands = append(cands, filepath.Join(dir, name), filepath.Join(dir, "mpv", name))
	}
	if managedDir != "" {
		cands = append(cands, filepath.Join(managedDir, name))
	}
	for _, cand := range cands {
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand
		}
	}
	if p, err := exec.LookPath("mpv"); err == nil {
		return p
	}
	return "mpv"
}
