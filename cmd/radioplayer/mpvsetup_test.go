package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/buzzqw/radioplayer/internal/mpv"
)

func stubMPV(t *testing.T, available bool, dlErr error) *int {
	t.Helper()
	calls := 0
	oldA, oldD, oldDir := mpvAvailableFn, mpvDownloadFn, mpvInstallDir
	t.Cleanup(func() { mpvAvailableFn, mpvDownloadFn, mpvInstallDir = oldA, oldD, oldDir })
	mpvAvailableFn = func() bool { return available }
	mpvInstallDir = func() string { return `C:\cfg\mpv` }
	mpvDownloadFn = func(_ context.Context, p mpv.ProgressFunc) error {
		calls++
		p(50, 100)
		p(100, 100)
		return dlErr
	}
	return &calls
}

func TestEnsureMPVNoPromptWhenPresent(t *testing.T) {
	calls := stubMPV(t, true, nil)
	var out bytes.Buffer
	ensureMPV("windows", true, strings.NewReader("s\n"), &out)
	if *calls != 0 || out.Len() != 0 {
		t.Fatalf("unexpected activity: calls=%d out=%q", *calls, out.String())
	}
}

func TestEnsureMPVNoPromptOnOtherOS(t *testing.T) {
	calls := stubMPV(t, false, nil)
	var out bytes.Buffer
	ensureMPV("linux", true, strings.NewReader("s\n"), &out)
	if *calls != 0 || out.Len() != 0 {
		t.Fatalf("linux must not prompt: calls=%d out=%q", *calls, out.String())
	}
}

func TestEnsureMPVNoPromptNonInteractive(t *testing.T) {
	calls := stubMPV(t, false, nil)
	var out bytes.Buffer
	ensureMPV("windows", false, strings.NewReader("s\n"), &out)
	if *calls != 0 {
		t.Fatal("must not download without a terminal")
	}
}

func TestEnsureMPVDownloadsOnYes(t *testing.T) {
	for _, ans := range []string{"\n", "s\n", "S\n", "y\n"} {
		calls := stubMPV(t, false, nil)
		var out bytes.Buffer
		ensureMPV("windows", true, strings.NewReader(ans), &out)
		if *calls != 1 || !strings.Contains(out.String(), "mpv installato") {
			t.Fatalf("answer %q: calls=%d out=%q", ans, *calls, out.String())
		}
	}
}

func TestEnsureMPVDeclined(t *testing.T) {
	calls := stubMPV(t, false, nil)
	var out bytes.Buffer
	ensureMPV("windows", true, strings.NewReader("n\n"), &out)
	if *calls != 0 || !strings.Contains(out.String(), "annullato") {
		t.Fatalf("calls=%d out=%q", *calls, out.String())
	}
}

func TestEnsureMPVDownloadError(t *testing.T) {
	stubMPV(t, false, errors.New("rete assente"))
	var out bytes.Buffer
	ensureMPV("windows", true, strings.NewReader("s\n"), &out)
	if !strings.Contains(out.String(), "rete assente") {
		t.Fatalf("error not shown: %q", out.String())
	}
}
