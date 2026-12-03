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
	binaryOnce sync.Once
	binaryPath string
)

// Binary returns the mpv executable to run. Lookup order:
//  1. $RADIOPLAYER_MPV
//  2. next to the radioplayer executable (bundled build, e.g. the Windows zip)
//  3. the PATH
//
// If nothing is found it returns "mpv" so the caller reports a normal
// "not found" error.
func Binary() string {
	binaryOnce.Do(func() {
		exe, _ := os.Executable()
		binaryPath = resolveBinary(os.Getenv(EnvBinary), exe, runtime.GOOS)
	})
	return binaryPath
}

func resolveBinary(override, exePath, goos string) string {
	if override != "" {
		return override
	}
	name := "mpv"
	if goos == "windows" {
		name = "mpv.exe"
	}
	if exePath != "" {
		dir := filepath.Dir(exePath)
		for _, cand := range []string{
			filepath.Join(dir, name),
			filepath.Join(dir, "mpv", name),
		} {
			if st, err := os.Stat(cand); err == nil && !st.IsDir() {
				return cand
			}
		}
	}
	if p, err := exec.LookPath("mpv"); err == nil {
		return p
	}
	return "mpv"
}
