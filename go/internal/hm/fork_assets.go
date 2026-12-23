package hm

import "net/http"

// Fork UI assets: the built bundle of web/app, embedded with the rest of assets/obs.
const (
	forkAssetPrefix = "/assets/obs/fork/"
	forkAssetDir    = "assets/obs/fork/"
	forkScriptName  = "app.js"
	forkStyleName   = "app.css"
	forkFlowName    = "flow.js" // HM-119: the flow debugger chunk, imported by app.js on the flow page
	forkScriptPath  = forkAssetPrefix + forkScriptName
	forkStylePath   = forkAssetPrefix + forkStyleName
	forkFlowPath    = forkAssetPrefix + forkFlowName
)

// forkCSP is the console's policy in this fork: its own script and fetches from the console's origin, no inline script;
// inline styles allowed because the copied Radix, sonner and chart components insert style elements (open question I1,
// docs/fork-ui.md). One constant, so it can be tightened in one place.
const forkCSP = "default-src 'none'; script-src 'self'; connect-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

// forkAssetTypes maps each served fork asset to its content type; nothing else in the folder is served.
var forkAssetTypes = map[string]string{
	forkScriptPath: "text/javascript; charset=utf-8",
	forkStylePath:  "text/css; charset=utf-8",
	forkFlowPath:   "text/javascript; charset=utf-8",
}

// serveForkAsset answers the fork's script and stylesheet; false: the path is not a fork asset.
func serveForkAsset(w http.ResponseWriter, req *http.Request) bool {
	ctype, ok := forkAssetTypes[req.URL.Path]
	if !ok {
		return false
	}
	b, err := obsFS.ReadFile(forkAssetDir + req.URL.Path[len(forkAssetPrefix):])
	if err != nil {
		http.NotFound(w, req)
		return true
	}
	w.Header().Set("Content-Type", ctype)
	if req.Method == http.MethodGet {
		_, _ = w.Write(b)
	}
	return true
}
