package hm

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"
)

// The page JSON twin (docs/fork-console-api.md): /api/fork/v1/page + a page's path and query answers the page model
// the template would be executed with, in an envelope. Two seams reach it: forkPageRequest at the top of the
// handlers (after obsGuard, so a non-GET is refused there), and forkPageJSON at the top of renderObs.
const (
	ForkPageAPI      = 1
	forkPagePrefix   = "/api/fork/v1/page"
	forkNotAPage     = "not a page"
	forkJSONType     = "application/json"
	forkErrorKey     = "error"
	forkRedirectKey  = "redirect"
	forkDerivedShell = "shell"
	obsKindNow       = "now" // upstream's kind of the home page (page.html: eq .Kind "now")
	forkPathRoot     = "/"
	forkPathAPI      = "/api/"
	forkPathAssets   = "/assets/"
	forkPathAct      = "/act/"
	forkSettings     = "/settings"
	forkSettingsDir  = "/settings/"
)

// forkPageSkip are routes of obsRoutes that are no page to read: POST-only answers, the redirects of /settings, and
// the sign-in link, which a fetch must not use up.
var forkPageSkip = map[string]bool{
	forkSettings: true, forkSettingsDir: true, forkSettings + "/login": true, forkSettings + "/theme": true,
	forkSettings + "/logout": true, forkSettings + "/agents/session": true,
}

// forkPageRoutes are the routes that have a twin: obsRoutes without JSON, assets, /act and forkPageSkip.
func forkPageRoutes() []string {
	var out []string
	for _, r := range obsRoutes() {
		if forkIsPage(r) {
			out = append(out, r)
		}
	}
	return out
}

func forkIsPage(path string) bool {
	if forkPageSkip[path] {
		return false
	}
	for _, p := range []string{forkPathAPI, forkPathAssets, forkPathAct} {
		if strings.HasPrefix(path, p) {
			return false
		}
	}
	return slices.Contains(obsRoutes(), path) || path == forkSettingsPath || path == forkFilesPath || path == forkBuiltinPath || path == forkUsersPath
}

type forkPageKey struct{}

// forkPageAuth is what the envelope says about the reader, worked out where the console's directory is known.
type forkPageAuth struct {
	signed bool
	open   bool // HM-168: console_sign_in off, nothing to sign in to
	csrf   string
	nav    func(*obsPage) forkPageExtras // the sidebar lists and Taskosaur links (fork_nav.go); nil on the hub
	post   bool                          // a console POST that asked for JSON (fork_post_json.go)
	user   *forkEnvUser                  // HM-179: the signed-in user (sign-in on)
}

// forkPageRequest turns a twin request into the page request it mirrors, marked for forkPageJSON. Any other request
// is returned as it is. nil: the answer is written (not a page). dir is the console's directory, "" for a hub (no
// console: never signed). nav builds the sidebar lists (nil: none).
func forkPageRequest(w http.ResponseWriter, req *http.Request, dir string, now time.Time, nav func(*obsPage) forkPageExtras) (http.ResponseWriter, *http.Request) {
	rest, twin := strings.CutPrefix(req.URL.Path, forkPagePrefix)
	if !twin || (rest != "" && !strings.HasPrefix(rest, forkPathRoot)) {
		// A settings page read at its own address with Accept: application/json answers the same envelope: the
		// browser sends the session cookie (path /settings) only there.
		if !forkSettingsJSON(req) {
			return w, req // another route, or a path that only starts with the same letters
		}
		rest, twin = req.URL.Path, false
	}
	if !forkIsPage(rest) {
		forkJSON(w, req, http.StatusNotFound, map[string]string{forkErrorKey: forkNotAPage})
		return w, nil
	}
	var auth forkPageAuth
	if dir != "" {
		// The session cookie is sent to /settings and /act only, so a fetch of a twin usually carries just the form
		// cookie; both prove an open session, and the form token is the csrf a page's forms carry either way.
		if sess := forkSession(dir, req, now); sess != "" {
			auth = forkPageAuth{signed: true, csrf: csrfToken(sess)}
		} else if tok := forkFormToken(dir, req, now); tok != "" {
			auth = forkPageAuth{signed: true, csrf: tok}
		}
	}
	auth.open = dir != "" && forkOpen(dir)
	auth.user = forkUserOf(dir, req, now)
	auth.nav = nav
	out := req.Clone(context.WithValue(req.Context(), forkPageKey{}, auth))
	out.URL.Path, out.URL.RawPath = rest, ""
	return &forkPageWriter{ResponseWriter: w, head: req.Method == http.MethodHead, twin: twin}, out
}

// forkSettingsJSON: a GET or HEAD of a /settings/ page that asks for JSON. A POST is the console's own (HM-103).
func forkSettingsJSON(req *http.Request) bool {
	return (req.Method == http.MethodGet || req.Method == http.MethodHead) && strings.HasPrefix(req.URL.Path, forkSettingsDir) &&
		forkIsPage(req.URL.Path) && strings.Contains(req.Header.Get("Accept"), forkJSONType)
}

// forkPageWriter keeps a twin answer JSON when a page handler writes its own answer instead of rendering (goalPage
// redirects, http.Error refusals): a redirect to a local page points at that page's twin, so fetch follows it to
// JSON, and a plain-text refusal becomes {"error": text} with its status.
type forkPageWriter struct {
	http.ResponseWriter
	head    bool
	twin    bool // the request came under forkPagePrefix: a local redirect goes to the target's twin
	convert bool // the status was written by a handler, not by forkJSON
}

func (f *forkPageWriter) WriteHeader(code int) {
	h := f.Header()
	if h.Get("Content-Type") == forkJSONType || code < 300 {
		f.ResponseWriter.WriteHeader(code)
		return
	}
	f.convert = true
	h.Set("Content-Type", forkJSONType)
	h.Del("Content-Length")
	if code >= 400 {
		f.ResponseWriter.WriteHeader(code)
		return
	}
	loc := h.Get("Location")
	if f.twin && strings.HasPrefix(loc, forkPathRoot) && !strings.HasPrefix(loc, "//") {
		loc = forkPagePrefix + loc
		h.Set("Location", loc)
	}
	f.ResponseWriter.WriteHeader(code)
	if !f.head {
		b, _ := json.Marshal(map[string]string{forkRedirectKey: loc})
		_, _ = f.ResponseWriter.Write(append(b, '\n'))
	}
}

func (f *forkPageWriter) Write(b []byte) (int, error) {
	if !f.convert {
		return f.ResponseWriter.Write(b)
	}
	if f.head || f.Header().Get("Location") != "" {
		return len(b), nil // the redirect's body is written; http.Redirect's HTML link is dropped
	}
	out, _ := json.Marshal(map[string]string{forkErrorKey: strings.TrimSpace(string(b))})
	if _, err := f.ResponseWriter.Write(append(out, '\n')); err != nil {
		return 0, err
	}
	return len(b), nil
}

type forkPageNav struct {
	Primary []obsNavItem   `json:"primary"`
	Section []obsNavItem   `json:"section"`
	Rail    *obsRail       `json:"rail"`
	Lists   *forkNavLists  `json:"lists,omitempty"`  // the fork's sidebar lists (fork_nav.go)
	Alerts  *forkNavAlerts `json:"alerts,omitempty"` // open owner alerts (fork_alerts_view.go)
	// the sidebar's groups, width and theme (fork_nav_groups.go, fork_settings_console.go)
	Groups []forkNavSection `json:"groups,omitempty"`
	Width  int              `json:"width,omitempty"`
	Theme  string           `json:"theme,omitempty"`
}

type forkPageEnvelope struct {
	API         int            `json:"api"`
	Kind        string         `json:"kind"`
	Path        string         `json:"path"`
	Title       string         `json:"title"`
	Crumbs      []crumb        `json:"crumbs"`
	Now         string         `json:"now"`
	TZOffsetMin int            `json:"tz_offset_min"`
	Signed      bool           `json:"signed"`
	Open        bool           `json:"open"`
	CSRF        string         `json:"csrf,omitempty"`
	User        *forkEnvUser   `json:"user,omitempty"` // HM-179
	Page        *obsPage       `json:"page"`
	Derived     map[string]any `json:"derived"`
	Nav         forkPageNav    `json:"nav"`
}

// forkPageJSON answers the envelope instead of the page when the request came through forkPageRequest. false: not
// a twin request, render the page.
func forkPageJSON(w http.ResponseWriter, req *http.Request, p *obsPage, code int) bool {
	auth, ok := req.Context().Value(forkPageKey{}).(forkPageAuth)
	if !ok {
		return false
	}
	p.includeRead(parseTS(p.UsageRead.At)) // as renderObs does before executing the template
	if p.AsOf.IsZero() {
		p.AsOf = time.Now()
	}
	_, off := p.AsOf.Local().Zone()
	env := forkPageEnvelope{API: ForkPageAPI, Kind: p.Kind, Path: req.URL.Path, Title: p.Title, Crumbs: p.Crumbs,
		Now: p.AsOf.Format(time.RFC3339), TZOffsetMin: off / 60, Signed: auth.signed, Open: auth.open, CSRF: auth.csrf, User: auth.user, Page: p,
		Derived: forkDerived(p), Nav: forkPageNav{Primary: p.PrimaryNav(), Section: p.SectionNav(), Rail: p.Rail, Groups: forkNavGroups(p)}}
	env.Derived[forkDerivedTsr], env.Derived[forkDerivedControl] = forkTsrView{}, forkControlView{Holds: map[string]forkHoldView{}}
	if auth.nav != nil {
		x := auth.nav(p)
		env.Nav.Lists, env.Derived[forkDerivedTsr], env.Derived[forkDerivedControl] = x.Lists, x.Tsr, x.Control
		if x.Gate != nil {
			env.Derived[forkDerivedGate] = x.Gate
		}
		if x.Pool != nil {
			env.Derived[forkDerivedPool] = x.Pool
		}
		if x.Story != nil {
			env.Derived[forkDerivedStoryRun] = x.Story
		}
		if x.Price != nil {
			env.Derived[forkDerivedPrice] = x.Price
		}
		env.Nav.Alerts, env.Nav.Width, env.Nav.Theme = x.Alerts, x.Width, x.Theme
		if x.Home != nil {
			env.Derived[forkDerivedAlerts], env.Derived[forkDerivedBoss] = x.Home.Alerts, x.Home.Boss
		}
	}
	if auth.post {
		forkPostPageJSON(w, req, p, code, env)
		return true
	}
	forkJSON(w, req, code, env)
	return true
}

// forkJSON writes v with status code; a value that cannot be encoded is a 500 with the reason, never half a body.
func forkJSON(w http.ResponseWriter, req *http.Request, code int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		code, b = http.StatusInternalServerError, []byte(`{"`+forkErrorKey+`":"encode"}`)
	}
	w.Header().Set("Content-Type", forkJSONType)
	w.WriteHeader(code)
	if req.Method != http.MethodHead {
		_, _ = w.Write(append(b, '\n'))
	}
}

// forkShellView is what the app shell reads from template methods of the page (derived.shell).
type forkShellView struct {
	ScopeLabel string `json:"scope_label"`
	Home       string `json:"home"`
	Reload     string `json:"reload"`
	Waits      string `json:"waits"`      // "N things wait for you"; "" when nothing waits, on the home page and in fleet scope
	UsageNote  string `json:"usage_note"` // the usage read's banner ("" when the read is fresh)
}

func forkShellDerived(p *obsPage) forkShellView {
	v := forkShellView{ScopeLabel: p.ScopeLabel(), Home: p.Home(), Reload: p.ReloadQ(), UsageNote: p.UsageRead.Note()}
	if p.Rail != nil && p.Rail.Needs > 0 && p.Kind != obsKindNow && !p.FleetScope() {
		v.Waits = waitsLine(p.Rail.Needs)
	}
	return v
}
