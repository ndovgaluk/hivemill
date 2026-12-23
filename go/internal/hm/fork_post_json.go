package hm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// JSON answers for the console's posts (docs/fork-console-api.md "Writes", docs/adr/fork-0001-console-json-answers.md).
// A POST to /settings/... or /act/... that sends Accept: application/json gets the same checks, the same writes and
// the same audit as the form post; only the answer is JSON: a 303 becomes {ok, location, flash}, a confirm step
// {ok:false, confirm}, a re-rendered page with 422 or 409 {ok:false, status, error, page}, a plain-text refusal
// {ok:false, status, error}. One seam reaches it: forkPostRequest at the top of console()'s POST branch.
const (
	forkPostOK       = "ok"
	forkPostLocation = "location"
	forkPostFlash    = "flash"
	forkPostFlashBad = "flash_bad"
	forkPostStatus   = "status"
	forkPostError    = "error"
	forkPostPage     = "page"
	forkPostConfirm  = "confirm"
	forkFieldConfirm = "confirm" // upstream's hidden field of a confirm form
	forkFieldYes     = "yes"
	forkFieldCSRF    = "csrf"
	forkFieldBack    = "back"
	forkSavedQuery   = "saved"
	forkFieldID      = "id"
	forkFieldAnswer  = "answer"
	forkFieldTask    = "task"
	forkFieldHoldAsk = "hold_ask"
	forkFieldHead    = "head"
	forkFieldRound   = "round"
	forkPostInvalid  = "Nothing was saved: fix the values the page marks."
)

// forkMoreFlashPages are the pages whose flash codes takeMoreFlash reads; the others use setFlashText.
var forkMoreFlashPages = map[string]bool{"/settings/guardrails": true, "/settings/keys": true, "/settings/notifications": true}

// forkPostConfirmView is a confirm step: what the page would show, and the fields to post again (csrf left out: the
// app adds its own token).
type forkPostConfirmView struct {
	Title   string            `json:"title"`
	Text    string            `json:"text"`
	Fields  map[string]string `json:"fields"`
	Danger  bool              `json:"danger"`
	Action  string            `json:"action"`
	Changes []setChange       `json:"changes,omitempty"`
	Release string            `json:"release,omitempty"` // the build: the owner types "release build N" in field words
	Words   string            `json:"words,omitempty"`
	Stale   bool              `json:"stale,omitempty"` // nothing to confirm any more: only a way back
	Err     string            `json:"error,omitempty"`
}

// forkPostWants: a POST that asks for a JSON answer.
func forkPostWants(req *http.Request) bool {
	return req.Method == http.MethodPost && strings.Contains(req.Header.Get("Accept"), forkJSONType)
}

// forkPostRequest wraps a console POST that asks for JSON; any other request is returned as it is. The auth is only
// what the envelope of a re-rendered page reports: console() still checks the session and the token itself.
func forkPostRequest(w http.ResponseWriter, req *http.Request, dir string, now time.Time, nav func(*obsPage) forkPageExtras) (http.ResponseWriter, *http.Request) {
	if !forkPostWants(req) {
		return w, req
	}
	auth := forkPageAuth{nav: nav, post: true}
	if sess := forkSession(dir, req, now); sess != "" {
		auth.signed, auth.csrf = true, csrfToken(sess)
	}
	return &forkPostWriter{ResponseWriter: w, req: req}, req.Clone(context.WithValue(req.Context(), forkPageKey{}, auth))
}

// forkPostWriter turns the handler's own answers (a 303, a plain-text error) into JSON. A rendered page never reaches
// it as HTML: renderObs answers through forkPageJSON, which writes JSON itself.
type forkPostWriter struct {
	http.ResponseWriter
	req     *http.Request
	code    int
	convert bool
}

func (f *forkPostWriter) WriteHeader(code int) {
	h := f.Header()
	if h.Get("Content-Type") == forkJSONType || code < 300 {
		f.ResponseWriter.WriteHeader(code)
		return
	}
	f.convert, f.code = true, code
	h.Set("Content-Type", forkJSONType)
	h.Del("Content-Length")
	if code >= 400 {
		f.ResponseWriter.WriteHeader(code)
		return
	}
	loc := h.Get("Location")
	h.Del("Location") // the answer is 200: the app reads the target from the body and does not follow it
	text, bad := forkPostFlashOf(h, loc)
	forkCtlFlashDrop(h)
	f.ResponseWriter.WriteHeader(http.StatusOK)
	b, _ := json.Marshal(map[string]any{forkPostOK: true, forkPostLocation: loc, forkPostFlash: text, forkPostFlashBad: bad})
	_, _ = f.ResponseWriter.Write(append(b, '\n'))
}

func (f *forkPostWriter) Write(b []byte) (int, error) {
	if !f.convert {
		return f.ResponseWriter.Write(b)
	}
	if f.code < 400 {
		return len(b), nil // the redirect's answer is written
	}
	out, _ := json.Marshal(map[string]any{forkPostOK: false, forkPostStatus: f.code, forkPostError: strings.TrimSpace(string(b))})
	if _, err := f.ResponseWriter.Write(append(out, '\n')); err != nil {
		return 0, err
	}
	return len(b), nil
}

// forkPostFlashOf is the sentence the next page would show: from the flash cookie the handler set (upstream's own
// functions compose the words) or from the target's ?saved=N.
func forkPostFlashOf(h http.Header, loc string) (string, bool) {
	if t := h.Get(forkFlashHeader); t != "" { // HM-181: the users and account posts name their sentence
		h.Del(forkFlashHeader)
		return t, false
	}
	cookies := (&http.Response{Header: http.Header{"Set-Cookie": h.Values("Set-Cookie")}}).Cookies()
	u, _ := url.Parse(loc)
	path := ""
	if u != nil {
		path = u.Path
	}
	for _, c := range cookies {
		if c.Value == "" || c.MaxAge < 0 {
			continue
		}
		switch c.Name {
		case forkCtlFlashName:
			return forkCtlFlashOf(c.Value)
		case homeFlashCookie:
			return flashText(c.Value)
		case setFlashCookie:
			if forkMoreFlashPages[path] {
				r := &http.Request{Header: http.Header{}}
				r.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
				return takeMoreFlash(forkDiscardWriter{}, r)
			}
			return setFlashText(c.Value), false
		}
	}
	if u != nil {
		return savedLine(u.Query().Get(forkSavedQuery)), false
	}
	return "", false
}

// forkDiscardWriter takes the clearing cookie takeMoreFlash writes when it reads a flash.
type forkDiscardWriter struct{}

func (forkDiscardWriter) Header() http.Header         { return http.Header{} }
func (forkDiscardWriter) Write(b []byte) (int, error) { return len(b), nil }
func (forkDiscardWriter) WriteHeader(int)             {}

// forkPostPageJSON answers a page a POST rendered: a confirm step, or the page again with 422 or 409.
func forkPostPageJSON(w http.ResponseWriter, req *http.Request, p *obsPage, code int, env forkPageEnvelope) {
	c := forkPostConfirmOf(p)
	if c != nil && code == http.StatusOK {
		forkJSON(w, req, http.StatusOK, map[string]any{forkPostOK: false, forkPostConfirm: c})
		return
	}
	out := map[string]any{forkPostOK: false, forkPostStatus: code, forkPostError: forkPostErrorOf(p, c), forkPostPage: env}
	if c != nil {
		out[forkPostConfirm] = c
	}
	forkJSON(w, req, code, out)
}

// forkPostErrorOf is the message the re-rendered page leads with.
func forkPostErrorOf(p *obsPage, c *forkPostConfirmView) string {
	if c != nil && c.Err != "" {
		return c.Err
	}
	if cv := p.Console; cv != nil {
		switch {
		case cv.Ext != nil && cv.Ext.Err != "":
			return cv.Ext.Err
		case cv.Agents != nil && cv.Agents.Err != "":
			return cv.Agents.Err
		case len(cv.Errs) > 0:
			return forkPostInvalid
		}
	}
	return forkPostInvalid
}

// forkPostConfirmOf reads the confirm step a page carries, as its template draws it; nil: none.
func forkPostConfirmOf(p *obsPage) *forkPostConfirmView {
	fields := func(fs [][2]string) map[string]string {
		m := map[string]string{forkFieldConfirm: forkFieldYes}
		for _, f := range fs {
			m[f[0]] = f[1]
		}
		return m
	}
	if cv := p.Console; cv != nil {
		q := cv.Navigation.Q
		switch {
		case cv.Confirm != nil:
			c := cv.Confirm
			act := q(c.Action)
			if forkCtlConfirm(c.Action) { // the stop controls post outside /settings, which Q would turn into the limits page
				act = c.Action
			}
			return &forkPostConfirmView{Title: c.Verb + "?", Text: c.What, Fields: fields(c.Fields), Action: act, Changes: c.Changes,
				Danger: forkCtlConfirm(c.Action) || c.Action == forkUsersPath}
		case cv.SysConfirm != nil:
			c := cv.SysConfirm
			return &forkPostConfirmView{Title: c.Verb + "?", Text: c.What, Fields: fields(c.Fields), Action: q(c.Action),
				Changes: []setChange{{Key: c.Key, Name: c.Key, Old: c.Old, New: c.New, Effect: c.Effect}}}
		case cv.Ext != nil && cv.Ext.Confirm != nil:
			c := cv.Ext.Confirm
			v := &forkPostConfirmView{Title: c.Verb + "?", Text: c.What, Fields: fields(c.Fields), Danger: c.Danger, Action: q(c.Action)}
			if c.New != "" {
				v.Changes = []setChange{{Old: c.Old, New: c.New}}
			}
			return v
		}
	}
	if p.HomePg == nil || p.HomePg.Confirm == nil {
		return nil
	}
	c := p.HomePg.Confirm
	m := map[string]string{forkFieldConfirm: forkFieldYes, forkFieldBack: p.HomePg.Back}
	// the same hidden fields as home.html's homeconfirm form
	if c.ID != 0 {
		m[forkFieldID], m[forkFieldAnswer] = strconv.FormatInt(c.ID, 10), c.Answer
	}
	if c.Task != "" {
		m[forkFieldTask] = c.Task
	}
	if c.Head != "" {
		m[forkFieldHoldAsk], m[forkFieldHead], m[forkFieldRound] = strconv.FormatInt(c.HoldAsk, 10), c.Head, strconv.Itoa(c.Round)
	}
	return &forkPostConfirmView{Title: c.Verb + "?", Text: c.What, Fields: m, Action: c.Action, Release: c.Release,
		Words: c.Words, Stale: c.Stale, Err: c.Err}
}
