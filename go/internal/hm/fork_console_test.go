package hm

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const (
	forkScriptTag = `<script type="module" src="` + forkScriptPath + `"></script>`
	forkStyleLink = `<link rel="stylesheet" href="` + forkStylePath + `">`
	forkTestHost  = "127.0.0.1:7461"
	scriptOpenTag = "<script"
	forkMissingJS = forkAssetPrefix + "nope.js"
	forkManifest  = forkAssetPrefix + "manifest.json" // in the folder, never served
	cspScriptSelf = "script-src 'self'"
	cspHeader     = "Content-Security-Policy"
)

// forkScriptsOK: every script tag of the page is the fork's own module tag (no inline script, no other source).
func forkScriptsOK(body string) bool {
	return strings.Count(strings.ToLower(body), scriptOpenTag) == strings.Count(body, forkScriptTag)
}

func forkGet(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	req.Host = forkTestHost
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// TestForkScriptPolicy: classic pages are upstream's, with no fork asset; the shell is the one document that loads the
// bundle (TestForkShellPolicy); the check itself refuses any other script.
func TestForkScriptPolicy(t *testing.T) {
	t.Parallel()
	h := obsFixtureHandler(t)
	for _, path := range obsShellPages {
		body := forkGet(t, h, http.MethodGet, path).Body.String()
		if strings.Contains(body, forkAssetPrefix) || strings.Contains(strings.ToLower(body), scriptOpenTag) {
			t.Errorf("%s: a classic page references a fork asset or a script", path)
		}
	}
	for _, bad := range []string{
		forkScriptTag + "<script>alert(1)</script>",
		`<SCRIPT src="https://example.com/x.js"></SCRIPT>`,
		`<script src="` + forkScriptPath + `"></script>`,
	} {
		if forkScriptsOK(bad) {
			t.Errorf("forkScriptsOK accepted %q", bad)
		}
	}
	if !forkScriptsOK(forkScriptTag) || !forkScriptsOK("<p>no script</p>") {
		t.Error("forkScriptsOK refused a clean body")
	}
}

func TestForkAssetsServed(t *testing.T) {
	t.Parallel()
	h := obsFixtureHandler(t)
	for path, ctype := range forkAssetTypes {
		want, err := obsFS.ReadFile(forkAssetDir + strings.TrimPrefix(path, forkAssetPrefix))
		if err != nil {
			t.Fatal(err)
		}
		w := forkGet(t, h, http.MethodGet, path)
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != ctype || w.Body.String() != string(want) {
			t.Errorf("GET %s: %d %q, body %d bytes, want %d", path, w.Code, w.Header().Get("Content-Type"), w.Body.Len(), len(want))
		}
		if w := forkGet(t, h, http.MethodPost, path); w.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s: %d, want 405", path, w.Code)
		}
	}
	for _, path := range []string{forkMissingJS, forkManifest} {
		if w := forkGet(t, h, http.MethodGet, path); w.Code != http.StatusNotFound {
			t.Errorf("GET %s: %d, want 404", path, w.Code)
		}
	}
	// script stays strict: the script directive is exactly 'self' (no 'unsafe-inline', no other source)
	csp := forkGet(t, h, http.MethodGet, "/").Header().Get(cspHeader)
	if !slices.Contains(strings.Split(csp, "; "), cspScriptSelf) {
		t.Errorf("GET /: CSP %q, want the directive %q", csp, cspScriptSelf)
	}
}
