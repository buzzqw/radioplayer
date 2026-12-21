package mpv

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestResolveBinaryOverride(t *testing.T) {
	if got := resolveBinary("/opt/custom/mpv", "/x/radioplayer", "", "linux"); got != "/opt/custom/mpv" {
		t.Fatalf("override ignored: %q", got)
	}
}

func TestResolveBinaryNextToExecutable(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "radioplayer.exe")
	mpv := filepath.Join(dir, "mpv.exe")
	if err := os.WriteFile(mpv, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := resolveBinary("", exe, "", "windows"); got != mpv {
		t.Fatalf("got %q, want %q", got, mpv)
	}
}

func TestResolveBinarySubdir(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "mpv"), 0o755); err != nil {
		t.Fatal(err)
	}
	mpv := filepath.Join(dir, "mpv", "mpv")
	if err := os.WriteFile(mpv, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := resolveBinary("", filepath.Join(dir, "radioplayer"), "", "linux"); got != mpv {
		t.Fatalf("got %q, want %q", got, mpv)
	}
}

func TestResolveBinaryIgnoresDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "mpv"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := resolveBinary("", filepath.Join(dir, "radioplayer"), "", "linux")
	if got == filepath.Join(dir, "mpv") {
		t.Fatalf("directory chosen as binary: %q", got)
	}
}

func TestResolveBinaryManagedDir(t *testing.T) {
	exeDir, managed := t.TempDir(), t.TempDir()
	mpv := filepath.Join(managed, "mpv.exe")
	if err := os.WriteFile(mpv, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := resolveBinary("", filepath.Join(exeDir, "radioplayer.exe"), managed, "windows"); got != mpv {
		t.Fatalf("got %q, want %q", got, mpv)
	}
}

func TestBinaryResetConcurrent(t *testing.T) {
	t.Setenv(EnvBinary, "/bin/true")
	ResetBinary()
	t.Cleanup(ResetBinary)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if got := Binary(); got != "/bin/true" {
					t.Errorf("Binary() = %q", got)
					return
				}
				ResetBinary()
			}
		}()
	}
	wg.Wait()
}
