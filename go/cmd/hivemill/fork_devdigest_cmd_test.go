package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"factory/go/internal/hm"
)

// `hivemill devdigest-gate` through Main (HM-186): it reads the Files tab's address, makes no call without a pull
// request, and passes through the gate's answer.
func TestForkDevDigestGateCommand(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"id":"g1","state":"pass","reason":"no open blockers","blockers":[],"url":"http://dd.example.com/p/7"}`))
	}))
	defer srv.Close()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := hm.TsrConfigDir(hm.Env{UserHome: home})
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "devdigest-url"), []byte(srv.URL+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv(hm.ReviewEnvPRURL, "")
	t.Setenv(hm.ReviewEnvHead, "abc")
	var out, errs bytes.Buffer
	if code := Main([]string{hm.DevDigestGateWord}, strings.NewReader(""), &out, &errs); code != hm.DevDigestExitError || calls.Load() != 0 {
		t.Fatalf("no pull request: exit %d calls %d out %q", code, calls.Load(), out.String())
	}

	t.Setenv(hm.ReviewEnvPRURL, "https://github.com/zz-test/www/pull/7")
	out.Reset()
	if code := Main([]string{hm.DevDigestGateWord}, strings.NewReader(""), &out, &errs); code != hm.DevDigestExitPass || calls.Load() != 1 ||
		!strings.Contains(out.String(), "no open blockers") {
		t.Fatalf("pass: exit %d calls %d out %q err %q", code, calls.Load(), out.String(), errs.String())
	}
}
