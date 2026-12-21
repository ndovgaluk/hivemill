package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/go/internal/citools/freshexport"
)

const liveDir = "factory"

func TestForkDevHomeRefusesLiveAcceptsTrial(t *testing.T) {
	base := t.TempDir()
	freshexport.HomeOverride = base
	t.Cleanup(func() { freshexport.HomeOverride = "" })
	live := filepath.Join(base, liveDir)
	trial := filepath.Join(base, "trial")
	for _, d := range []string{live, trial} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(base, "link-to-live")
	if err := os.Symlink(live, link); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{live, link} { // reject: the live home, also through a link
		var out, errb bytes.Buffer
		if code := run([]string{p}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "live factory home") || out.Len() != 0 {
			t.Errorf("%s: code %d, stderr %q", p, code, errb.String())
		}
	}
	var out, errb bytes.Buffer // accept: a trial home, printed resolved
	if code := run([]string{trial}, &out, &errb); code != 0 || strings.TrimSpace(out.String()) == "" {
		t.Errorf("trial: code %d, out %q, stderr %q", code, out.String(), errb.String())
	}
	if code := run(nil, &out, &errb); code != 2 {
		t.Errorf("no argument: code %d", code)
	}
}
