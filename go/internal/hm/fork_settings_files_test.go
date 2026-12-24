package hm

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	filesTestURL    = "https://tsr.example.com/api"
	filesTestSecret = "zz-files-secret-value"
)

func (c *consoleRig) filesRows() map[string]forkFileRow {
	c.t.Helper()
	w := c.do(http.MethodGet, forkTwin(forkFilesPath), nil, "", nil)
	var env struct {
		Page struct {
			Console struct {
				Files forkFilesPage
			}
		} `json:"page"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		c.t.Fatalf("files JSON %d: %v: %.300s", w.Code, err, w.Body.String())
	}
	out := map[string]forkFileRow{}
	for _, r := range env.Page.Console.Files.Rows {
		out[r.Key] = r
	}
	return out
}

func TestForkFilesSetAndReset(t *testing.T) {
	c := openRig(t)
	p := filepath.Join(c.r.Env.UserHome, ".config", "factory", "tsr-url")
	if w := c.post(forkFilesSetPath, openForm(forkSetFieldKey, "tsr-url", forkSetFieldValue, filesTestURL), ""); w.Code != http.StatusSeeOther {
		t.Fatalf("set tsr-url: %d %s", w.Code, w.Body.String())
	}
	if b, _ := os.ReadFile(p); strings.TrimSpace(string(b)) != filesTestURL {
		t.Fatalf("tsr-url holds %q", b)
	}
	if r := c.filesRows()["tsr-url"]; r.Value != filesTestURL || !r.Changed {
		t.Errorf("row after set: %+v", r)
	}
	if w := c.post(forkFilesResetPath, openForm(forkSetFieldKey, "tsr-url"), ""); w.Code != http.StatusSeeOther {
		t.Fatalf("reset: %d %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Errorf("reset kept the file: %v", err)
	}
}

func TestForkFilesSecretWriteOnly(t *testing.T) {
	c := openRig(t)
	w := c.post(forkFilesSetPath, openForm(forkSetFieldKey, "tsr-token", forkSetFieldValue, filesTestSecret), "")
	if w.Code != http.StatusSeeOther || strings.Contains(w.Body.String(), filesTestSecret) {
		t.Fatalf("set token: %d %s", w.Code, w.Body.String())
	}
	st, err := os.Stat(filepath.Join(c.r.Env.UserHome, ".config", "factory", "tsr-token"))
	if err != nil || st.Mode().Perm() != forkModeSecret {
		t.Fatalf("token file: %v %v", st, err)
	}
	r := c.filesRows()["tsr-token"]
	if r.Value != "" || r.Shown != forkFileSet || r.Kind != forkFileSecret {
		t.Errorf("secret row: %+v", r)
	}
	g := c.do(http.MethodGet, forkTwin(forkFilesPath), nil, "", nil)
	if strings.Contains(g.Body.String(), filesTestSecret) {
		t.Error("the page holds the secret")
	}
	for _, ch := range c.changes() {
		b, _ := json.Marshal(ch)
		if strings.Contains(string(b), filesTestSecret) {
			t.Errorf("the audit holds the secret: %s", b)
		}
	}
}

func TestForkFilesRefusals(t *testing.T) {
	c := openRig(t)
	coord := filepath.Join(c.r.Env.UserHome, ".config", "hivemill", "coordinator")
	if err := os.MkdirAll(filepath.Dir(coord), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(coord, []byte("boxa\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dash := filepath.Join(c.r.Env.UserHome, ".config", "hivemill", "dashboard.json")
	if err := os.WriteFile(dash, []byte(`{"refresh": 5}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ key, val, file, want string }{
		{"coordinator", "box a; rm -rf", coord, "boxa\n"},
		{"dashboard.refresh", "{broken", dash, `{"refresh": 5}`},
		{"tsr-url", "not a url", "", ""},
	} {
		if w := c.post(forkFilesSetPath, openForm(forkSetFieldKey, tc.key, forkSetFieldValue, tc.val), ""); w.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s=%q: %d, want 422", tc.key, tc.val, w.Code)
		}
		if tc.file != "" {
			if b, _ := os.ReadFile(tc.file); string(b) != tc.want {
				t.Errorf("%s changed to %q", tc.file, b)
			}
		}
	}
	w := c.do(http.MethodPost, forkFilesSetPath, openForm(forkSetFieldKey, "tsr-url", forkSetFieldValue, filesTestURL), "",
		map[string]string{forkTestOrigin: setTestCrossSite})
	if w.Code != http.StatusForbidden {
		t.Errorf("cross-site set: %d, want 403", w.Code)
	}
	if _, err := os.Stat(filepath.Join(c.r.Env.UserHome, ".config", "factory", "tsr-url")); !os.IsNotExist(err) {
		t.Error("a cross-site post wrote tsr-url")
	}
}

func TestForkOTLPHeadersStoredAndEnvWins(t *testing.T) {
	home := t.TempDir()
	p := forkOtelHeadersFile(home)
	if err := forkWriteFile(p, []byte("authorization=stored\n"), true); err != nil {
		t.Fatal(err)
	}
	if h := ForkOTLPHeaders("", home); h["authorization"] != "stored" {
		t.Errorf("no variable: %v, want the stored value", h)
	}
	if h := ForkOTLPHeaders("authorization=env", home); h["authorization"] != "env" {
		t.Errorf("variable set: %v, want the variable", h)
	}
}

// Every owner setting of the inventory's Table B (HM-173) has a row; a missing one is named.
func TestForkFilesEveryRow(t *testing.T) {
	c := openRig(t)
	rows := c.filesRows()
	want := []string{"tsr-url", "tsr-token", devDigestURLFile, devDigestTokenFile, "ntfy-topic", "gh-worker-ro-token", "gh-worker-rw-token", "live_home", "coordinator",
		"halt_override_pct", "halt_override_until", "digest_time", forkOtelHeaders,
		"OTEL_EXPORTER_OTLP_ENDPOINT", "OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "SCRUB_TERMS_FILE", "console secrets"}
	want = append(want, FactoryKeyNames()...)
	want = append(want, forkSortedKeys(forkFactoryFlagOptions)...)
	var miss []string
	for _, k := range want {
		if _, ok := rows[k]; !ok {
			miss = append(miss, k)
		}
	}
	if len(miss) > 0 {
		t.Errorf("Files tab misses %v", miss)
	}
}

// HM-186: the DevDigest gate's address and token are Files rows; the token is write-only and the gate reads both.
func TestForkFilesDevDigestRows(t *testing.T) {
	c := openRig(t)
	for _, kv := range [][2]string{{devDigestURLFile, filesTestURL}, {devDigestTokenFile, filesTestSecret}} {
		if w := c.post(forkFilesSetPath, openForm(forkSetFieldKey, kv[0], forkSetFieldValue, kv[1]), ""); w.Code != http.StatusSeeOther || strings.Contains(w.Body.String(), filesTestSecret) {
			t.Fatalf("set %s: %d %s", kv[0], w.Code, w.Body.String())
		}
	}
	rows := c.filesRows()
	if r := rows[devDigestURLFile]; r.Value != filesTestURL || r.Kind != forkFileText {
		t.Errorf("address row: %+v", r)
	}
	if r := rows[devDigestTokenFile]; r.Value != "" || r.Shown != forkFileSet || r.Kind != forkFileSecret {
		t.Errorf("token row: %+v", r)
	}
	if g := c.do(http.MethodGet, forkTwin(forkFilesPath), nil, "", nil); strings.Contains(g.Body.String(), filesTestSecret) {
		t.Error("the page holds the DevDigest token")
	}
	if g := LoadDevDigestGate(c.r.Env); g.Base != filesTestURL || g.Token != filesTestSecret {
		t.Errorf("the gate reads %q %q", g.Base, g.Token)
	}
	if w := c.post(forkFilesSetPath, openForm(forkSetFieldKey, devDigestURLFile, forkSetFieldValue, "not an address"), ""); w.Code == http.StatusSeeOther && c.filesRows()[devDigestURLFile].Value != filesTestURL {
		t.Error("a bad address was saved")
	}
}
