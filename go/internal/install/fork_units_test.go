package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// HM-143: with the fork's units in the clone, the Go installer copies the engine's service and timer and enables only
// the timer (the service is the timer's); upstream's units and order are unchanged (TestInstallSystemdUnits covers a
// clone without them).
func TestForkInstallAddsTheEngineTimer(t *testing.T) {
	f := unitsFake(t)
	for _, u := range forkUnits {
		mustWrite(t, filepath.Join(f.HomeDir, "factory", "systemd", u), repoUnit(t, u))
	}
	var out strings.Builder
	if _, err := stepServices(NewCtx(f, &Args{}, &out, false)); err != nil {
		t.Fatalf("services: %v\n%s", err, out.String())
	}
	dir := filepath.Join(f.HomeDir, ".config", "systemd", "user")
	for _, u := range forkUnits {
		if got, err := os.ReadFile(filepath.Join(dir, u)); err != nil || string(got) != repoUnit(t, u) {
			t.Errorf("%s = %q, %v", u, got, err)
		}
	}
	var enable string
	for _, c := range f.calls {
		if j := strings.Join(c, " "); strings.Contains(j, " enable ") {
			enable = j
		}
	}
	want := "systemctl --user enable --now hivemill.service hivemill-obs.service hivemill-digest.timer hivemill-health.timer " + forkEnabledUnit
	if enable != want {
		t.Fatalf("enable = %q, want %q", enable, want)
	}
}
