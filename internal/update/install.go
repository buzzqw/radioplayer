package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ChecksumsName is the release asset that lists the SHA-256 of every binary.
const ChecksumsName = "SHA256SUMS"

// maxAssetBytes bounds the size of a downloaded update binary.
const maxAssetBytes = 100 << 20

var (
	downloadHTTPClient = &http.Client{Timeout: 5 * time.Minute}
	checksumHTTPClient = &http.Client{Timeout: 15 * time.Second}
)

// ProgressFunc reports the downloaded bytes and the expected total (-1 when
// the server does not send a Content-Length).
type ProgressFunc func(done, total int64)

// AssetName returns the release asset for a platform (as published by the
// Makefile: radioplayer-<os>-<arch>[.exe]) and whether it exists.
func AssetName(goos, goarch string) (string, bool) {
	switch goos {
	case "windows":
		if goarch == "amd64" {
			return "radioplayer-windows-amd64.exe", true
		}
	case "linux":
		return "radioplayer-linux-" + goarch, goarch == "amd64" || goarch == "arm64"
	case "freebsd":
		return "radioplayer-freebsd-" + goarch, goarch == "amd64" || goarch == "arm64"
	}
	return "", false
}

// Install downloads assetName from assetURL, verifies it against the release
// SHA256SUMS (sumsURL) and atomically replaces target with it.
func Install(ctx context.Context, assetURL, sumsURL, assetName, target string, progress ProgressFunc) error {
	if assetURL == "" {
		return fmt.Errorf("asset %q non presente nella release", assetName)
	}
	if sumsURL == "" {
		return fmt.Errorf("file %s non presente nella release", ChecksumsName)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".radioplayer-update-*")
	if err != nil {
		return fmt.Errorf("impossibile scrivere in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	done := false
	defer func() {
		if !done {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	sum, err := download(ctx, assetURL, tmp, progress)
	if err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	want, err := fetchChecksum(ctx, sumsURL, assetName)
	if err != nil {
		return err
	}
	if !strings.EqualFold(sum, want) {
		return fmt.Errorf("checksum non valido per %s (atteso %s, ottenuto %s)", assetName, want, sum)
	}

	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return err
	}
	if err := replaceExecutable(tmpPath, target); err != nil {
		return fmt.Errorf("sostituzione del binario non riuscita: %w", err)
	}
	done = true
	return nil
}

// download copies url into dst and returns the hex SHA-256 of the content.
func download(ctx context.Context, url string, dst io.Writer, progress ProgressFunc) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "RadioPlayerM3U")
	resp, err := downloadHTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > maxAssetBytes {
		return "", fmt.Errorf("asset troppo grande (%d byte, massimo %d)", resp.ContentLength, maxAssetBytes)
	}

	h := sha256.New()
	buf := make([]byte, 64*1024)
	var written int64
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if written+int64(n) > maxAssetBytes {
				return "", fmt.Errorf("download supera il limite di %d byte", maxAssetBytes)
			}
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return "", werr
			}
			_, _ = h.Write(buf[:n])
			written += int64(n)
			if progress != nil {
				progress(written, resp.ContentLength)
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

// fetchChecksum returns the SHA-256 listed for name in a SHA256SUMS file.
func fetchChecksum(ctx context.Context, url, name string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "RadioPlayerM3U")
	resp, err := checksumHTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: HTTP %d", ChecksumsName, resp.StatusCode)
	}
	sc := bufio.NewScanner(io.LimitReader(resp.Body, 1<<20))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(fields[0])
		if len(sum) != sha256.Size*2 {
			continue
		}
		file := strings.TrimPrefix(fields[len(fields)-1], "*")
		if file == name || filepath.Base(file) == name {
			return sum, nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("%s non contiene %s", ChecksumsName, name)
}

// replaceExecutable moves tmp over target. On Windows a running executable
// cannot be overwritten, but it can be renamed: target becomes target+".old"
// (removed at the next start) and tmp takes its place.
func replaceExecutable(tmp, target string) error {
	if runtime.GOOS == "windows" {
		old := target + ".old"
		_ = os.Remove(old)
		if err := os.Rename(target, old); err != nil {
			return err
		}
		if err := os.Rename(tmp, target); err != nil {
			_ = os.Rename(old, target)
			return err
		}
		_ = os.Remove(old)
		return nil
	}
	return os.Rename(tmp, target)
}

// CleanupOldBinary removes the backup left by a Windows self-update.
func CleanupOldBinary(exe string) {
	if exe == "" || runtime.GOOS != "windows" {
		return
	}
	_ = os.Remove(exe + ".old")
}
