package mpv

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bodgit/sevenzip"

	"github.com/buzzqw/radioplayer/internal/config"
)

// Pinned Windows build of mpv. Keep in sync with MPV_WIN_* in the Makefile
// (TestDownloadConstantsMatchMakefile enforces it).
const (
	WindowsTag    = "2026-12-02-6a98198312"
	WindowsFile   = "mpv-x86_64-20261202-git-6a98198312.7z"
	WindowsSHA256 = "3440bc447676b28a9748728eb9efb19224175f31d0611ec089d09e46779ad0df"
	WindowsURL    = "https://github.com/zhongfly/mpv-winbuild/releases/download/" + WindowsTag + "/" + WindowsFile
	// WindowsSizeMB is the approximate download size shown to the user.
	WindowsSizeMB = 34
)

// ManagedDir is where a downloaded mpv is installed: always writable by the
// current user, unlike the folder of the executable (e.g. Program Files).
func ManagedDir() string {
	return filepath.Join(config.GetConfigDir(), "mpv")
}

// ProgressFunc reports download progress; total is -1 when unknown.
type ProgressFunc func(done, total int64)

// maxArchiveBytes bounds the downloaded mpv archive size.
const maxArchiveBytes = 200 << 20

// Download fetches a .7z archive from url, verifies its SHA-256 and extracts
// mpv.exe into destDir. Nothing is left in destDir if verification fails.
func Download(ctx context.Context, url, wantSHA256, destDir string, progress ProgressFunc) error {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(destDir, "mpv-download-*.7z")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	sum, err := fetch(ctx, url, tmp, progress)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if !strings.EqualFold(sum, wantSHA256) {
		return fmt.Errorf("checksum non valido (atteso %s, ottenuto %s)", wantSHA256, sum)
	}
	if err := extractMPV(tmpName, filepath.Join(destDir, "mpv.exe")); err != nil {
		return fmt.Errorf("estrazione fallita: %w", err)
	}
	ResetBinary()
	return nil
}

func fetch(ctx context.Context, url string, w io.Writer, progress ProgressFunc) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "RadioPlayerM3U")
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download fallito: HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > maxArchiveBytes {
		return "", fmt.Errorf("archivio troppo grande (%d byte, massimo %d)", resp.ContentLength, maxArchiveBytes)
	}

	h := sha256.New()
	var done int64
	buf := make([]byte, 64*1024)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if done+int64(n) > maxArchiveBytes {
				return "", fmt.Errorf("download supera il limite di %d byte", maxArchiveBytes)
			}
			if _, err := w.Write(buf[:n]); err != nil {
				return "", err
			}
			h.Write(buf[:n])
			done += int64(n)
			if progress != nil {
				progress(done, resp.ContentLength)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return "", rerr
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// extractMPV copies mpv.exe out of the 7z archive to dest (atomically).
func extractMPV(archive, dest string) error {
	r, err := sevenzip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		if f.Name != "mpv.exe" {
			continue
		}
		src, err := f.Open()
		if err != nil {
			return err
		}
		defer src.Close()

		out, err := os.CreateTemp(filepath.Dir(dest), ".mpv-*.tmp")
		if err != nil {
			return err
		}
		outName := out.Name()
		if _, err := io.Copy(out, src); err != nil {
			out.Close()
			os.Remove(outName)
			return err
		}
		if err := out.Close(); err != nil {
			os.Remove(outName)
			return err
		}
		if err := os.Chmod(outName, 0o755); err != nil {
			os.Remove(outName)
			return err
		}
		if err := os.Rename(outName, dest); err != nil {
			os.Remove(outName)
			return err
		}
		return nil
	}
	return errors.New("mpv.exe non trovato nell'archivio")
}
