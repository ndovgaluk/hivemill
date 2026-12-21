package hm

import (
	"html/template"
	"net/http"
	"os"
	"strings"
)

// The React console's shell (docs/fork-ui.md, "App shell and routing"): a browser navigation to a console page gets
// assets/obs/fork/shell.html, which loads only the fork's bundle; the app then reads the page's JSON twin. Everything
// else (tests, curl, classic=1, config fork_console=classic) gets upstream's page as before.
const (
	forkConsoleKey     = "fork_console"
	forkConsoleReact   = "react"
	forkConsoleClassic = "classic"
	forkClassicQuery   = "classic"
	forkClassicOn      = "1"
	forkShellName      = "shell.html"
	forkShellTitle     = "hivemill obs"
	forkHTMLType       = "text/html"
	// ForkDevEnv switches the shell to Vite's dev server (docs/fork-dev-mode.md): set to forkDevOn, the shell loads the
	// app's sources through Vite (same origin, proxied by Vite) instead of the built bundle. Off by default.
	ForkDevEnv = "HIVEMILL_FORK_DEV"
	forkDevOn  = "1"
)

// forkShellData is what shell.html is executed with.
type forkShellData struct {
	Title string
	Dev   bool
}

func init() { Defaults[forkConsoleKey] = forkConsoleReact } // classic: browsers get upstream's pages

var forkShellTmpl = template.Must(template.ParseFS(obsFS, forkAssetDir+forkShellName))

// forkShell writes the shell document and returns true when the request is a browser navigation to a console page
// and the console is not switched to classic. cfg is the value of fork_console ("" on a hub: the default).
func forkShell(w http.ResponseWriter, req *http.Request, cfg string) bool {
	if req.Method != http.MethodGet || !strings.Contains(req.Header.Get("Accept"), forkHTMLType) || cfg == forkConsoleClassic ||
		req.URL.Query().Get(forkClassicQuery) == forkClassicOn || req.Context().Value(forkPageKey{}) != nil || !forkIsPage(req.URL.Path) {
		return false
	}
	w.Header().Set("Content-Type", forkHTMLType+"; charset=utf-8")
	_ = forkShellTmpl.Execute(w, forkShellData{Title: forkShellTitle, Dev: os.Getenv(ForkDevEnv) == forkDevOn})
	return true
}
