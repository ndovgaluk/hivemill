package hm

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	forkShellRoot     = `<div id="fork-app"></div>`
	forkBrowserAccept = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"
	obsStylePath      = "/assets/obs/app.css"
	obsTableMarkup    = "<table"
)

func forkBrowse(t *testing.T, h http.Handler, target, accept string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.Host = forkTestHost
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestForkShellServed(t *testing.T) {
	h := obsFixtureHandler(t)
	for _, p := range []string{"/", "/tasks", "/settings/limits", "/goal?g=G-002", "/nope-is-not-a-page"} {
		w := forkBrowse(t, h, p, forkBrowserAccept)
		body := w.Body.String()
		shell := strings.Contains(body, forkShellRoot)
		if want := p != "/nope-is-not-a-page"; shell != want {
			t.Errorf("%s: shell %v, want %v (%d)", p, shell, want, w.Code)
		}
		if shell && (w.Code != http.StatusOK || strings.Contains(body, obsTableMarkup)) {
			t.Errorf("%s: %d, upstream markup in the shell", p, w.Code)
		}
	}
}

func TestForkShellNotForTests(t *testing.T) {
	h, r := obsFixture(t)
	for name, w := range map[string]*httptest.ResponseRecorder{
		"no Accept":   forkBrowse(t, h, "/tasks", ""),
		"Accept json": forkBrowse(t, h, "/tasks", forkJSONType),
		"classic=1":   forkBrowse(t, h, "/tasks?"+forkClassicQuery+"="+forkClassicOn, forkBrowserAccept),
		"twin":        forkBrowse(t, h, forkTwin("/tasks"), forkBrowserAccept),
		"asset":       forkBrowse(t, h, obsStylePath, forkBrowserAccept),
	} {
		if strings.Contains(w.Body.String(), forkShellRoot) {
			t.Errorf("%s: got the shell", name)
		}
	}
	if err := r.Store.SetCfg(forkConsoleKey, forkConsoleClassic); err != nil {
		t.Fatal(err)
	}
	if w := forkBrowse(t, h, "/tasks", forkBrowserAccept); strings.Contains(w.Body.String(), forkShellRoot) ||
		!strings.Contains(w.Body.String(), obsTableMarkup) {
		t.Errorf("fork_console=classic: not upstream's page (%d)", w.Code)
	}
}

func TestForkShellLoginUntouched(t *testing.T) {
	c := newConsoleRig(t)
	w := c.do(http.MethodGet, "/settings/login?t=wrong", nil, "", map[string]string{"Accept": forkBrowserAccept})
	if w.Code != http.StatusForbidden || strings.Contains(w.Body.String(), forkShellRoot) {
		t.Errorf("login: %d, shell %v", w.Code, strings.Contains(w.Body.String(), forkShellRoot))
	}
}

// TestForkShellPolicy: the shell loads the fork's bundle once, no other script and no upstream stylesheet.
func TestForkShellPolicy(t *testing.T) {
	h := obsFixtureHandler(t)
	body := forkBrowse(t, h, "/", forkBrowserAccept).Body.String()
	if strings.Count(body, forkScriptTag) != 1 || strings.Count(body, forkStyleLink) != 1 || !forkScriptsOK(body) {
		t.Errorf("shell scripts or stylesheet wrong: %s", body)
	}
	if strings.Contains(body, obsStylePath) {
		t.Error("the shell loads upstream's stylesheet")
	}
	if got := forkBrowse(t, h, "/", forkBrowserAccept).Header().Get(cspHeader); got != forkCSP {
		t.Errorf("CSP %q", got)
	}
}

// forkShellBuilt is the shell as served without the dev switch, byte for byte (HM-96).
const forkShellBuilt = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + forkShellTitle + `</title>
` + forkStyleLink + `
</head>
<body>
` + forkShellRoot + `
` + forkScriptTag + `
</body>
</html>
`

// forkDevScripts are the module scripts of the dev shell, in their order: React refresh preamble, Vite's client, the app.
var forkDevScripts = []string{forkAssetPrefix + "dev/refresh-preamble.js", forkAssetPrefix + "@vite/client", forkAssetPrefix + "src/main.tsx"}

// TestForkShellDevSwitch: off (unset or any other value), the shell and the policy are exactly the built ones; on, the
// shell loads the dev scripts from the same origin and nothing else changes: same policy, no stylesheet link (Vite
// injects the styles), no inline script.
func TestForkShellDevSwitch(t *testing.T) {
	h := obsFixtureHandler(t)
	for _, v := range []string{"", "0", "yes"} {
		t.Setenv(ForkDevEnv, v)
		w := forkBrowse(t, h, "/tasks", forkBrowserAccept)
		if w.Body.String() != forkShellBuilt || w.Header().Get(cspHeader) != forkCSP {
			t.Errorf("%s=%q: shell or policy differs:\n%s", ForkDevEnv, v, w.Body.String())
		}
	}
	t.Setenv(ForkDevEnv, forkDevOn)
	w := forkBrowse(t, h, "/tasks", forkBrowserAccept)
	body := w.Body.String()
	want := forkShellBuilt
	want = strings.Replace(want, forkStyleLink+"\n", "", 1)
	var tags []string
	for _, src := range forkDevScripts {
		tags = append(tags, `<script type="module" src="`+src+`"></script>`)
	}
	want = strings.Replace(want, forkScriptTag, strings.Join(tags, "\n"), 1)
	if body != want {
		t.Errorf("dev shell:\n%s\nwant:\n%s", body, want)
	}
	if w.Header().Get(cspHeader) != forkCSP {
		t.Errorf("dev policy %q", w.Header().Get(cspHeader))
	}
	if strings.Count(strings.ToLower(body), scriptOpenTag) != len(forkDevScripts) {
		t.Error("the dev shell has a script other than the three module scripts")
	}
	// the switch changes only the shell: a classic page and a twin are the same as without it
	if w := forkBrowse(t, h, "/tasks?"+forkClassicQuery+"="+forkClassicOn, forkBrowserAccept); strings.Contains(w.Body.String(), forkAssetPrefix) {
		t.Error("dev switch reached a classic page")
	}
}
