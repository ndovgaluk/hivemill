package hm

import (
	"html/template"
	"net/http"
	"os"
	"slices"
	"strings"
)

// The React console's shell (docs/fork-ui.md, "App shell and routing"): a browser navigation to a console page gets
// assets/obs/fork/shell.html, which loads only the fork's bundle; the app then reads the page's JSON twin. Everything
// else (tests, curl, any request that does not ask for HTML) gets upstream's page as before. HM-168: there is no switch
// back to the classic pages for a browser.
const (
	forkShellName  = "shell.html"
	forkShellTitle = "hivemill obs"
	forkHTMLType   = "text/html"
	// ForkDevEnv switches the shell to Vite's dev server (docs/fork-dev-mode.md): set to forkDevOn, the shell loads the
	// app's sources through Vite (same origin, proxied by Vite) instead of the built bundle. Off by default.
	ForkDevEnv = "HIVEMILL_FORK_DEV"
	forkDevOn  = "1"
)

// forkPages are the fork's own console pages: the shell serves the React app on them; without the shell (no browser
// navigation, classic) they answer 404 as before.
var forkPages = []string{ForkFlowPage, forkLoginPath}

// ForkFlowPage is the flow diagram's page.
const ForkFlowPage = "/fork/flow"

// forkShellData is what shell.html is executed with.
type forkShellData struct {
	Title string
	Dev   bool
}

var forkShellTmpl = template.Must(template.ParseFS(obsFS, forkAssetDir+forkShellName))

// forkShell writes the shell document and returns true when the request is a browser navigation to a console page
// (HM-168: always, on every console page).
func forkShell(w http.ResponseWriter, req *http.Request) bool {
	if req.Method != http.MethodGet || !strings.Contains(req.Header.Get("Accept"), forkHTMLType) || req.Context().Value(forkPageKey{}) != nil || !(forkIsPage(req.URL.Path) || slices.Contains(forkPages, req.URL.Path)) {
		return false
	}
	w.Header().Set("Content-Type", forkHTMLType+"; charset=utf-8")
	_ = forkShellTmpl.Execute(w, forkShellData{Title: forkShellTitle, Dev: os.Getenv(ForkDevEnv) == forkDevOn})
	return true
}
