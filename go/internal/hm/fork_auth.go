package hm

// HM-179: the console's sign-in with users (story HM-177). With console_sign_in on, the gate after obsGuard lets a
// request through only with a valid session; /login signs a user in with a name and a password. With it off (the
// default), nothing here runs: the open console stays as it was.

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	forkLoginPath     = "/login"
	forkLinkPath      = "/settings/login" // upstream's one-time link: the owner's recovery door
	forkAssetsPrefix  = "/assets/"
	forkRootPath      = "/"
	forkLoginNext     = "next"
	forkFieldUser     = "username"
	forkFieldPass     = "password"
	forkFieldRemember = "remember"
	forkRememberOn    = "on"
	// forkRememberTTL is a "Keep me signed in" session's life (HM-177 item 14): 10 years.
	forkRememberTTL = 10 * 365 * 24 * time.Hour
	forkLinkUser    = "owner" // the name of a session made by the one-time link
	forkWrongLogin  = "Wrong username or password."
	forkSignInBody  = `{"error":"sign in"}`
	forkJSONHeader  = "application/json"
	forkAcceptHTML  = "text/html"
	forkLoginLimit  = 64 << 10
	forkNoSuper     = "create a super admin first: hivemill console user add NAME --role " + ForkRoleSuper
	forkEvLogin     = "console.login"
	forkEvBy        = "by"
	forkEvIP        = "ip"
)

var errForkNoSuper = errors.New(forkNoSuper)

// forkEnvUser is the envelope's signed-in user (contract item 10).
type forkEnvUser struct {
	Name       string `json:"name"`
	Role       string `json:"role"`
	Remembered bool   `json:"remembered"`
	Link       bool   `json:"-"` // a one-time-link session: the owner, no user record
}

// forkDummyHash is checked for an unknown name, so it costs the same as a wrong password.
var forkDummyHash = sync.OnceValue(func() string {
	h, _ := forkHashPassword(forkWrongLogin)
	return h
})

// forkSessionTok is the stored, unexpired session of raw; nil without one or on a read error.
func forkSessionTok(dir, raw string, now time.Time) *consoleToken {
	if raw == "" || raw == forkOpenSession {
		return nil
	}
	h := tokenHash(raw)
	var tok *consoleToken
	if err := consoleUpdate(dir, func(st *consoleState) bool {
		for _, t := range st.Sessions {
			if now.Before(t.Expires) && subtle.ConstantTimeCompare([]byte(t.Hash), []byte(h)) == 1 {
				tok = &t
			}
		}
		return false
	}); err != nil {
		return nil
	}
	return tok
}

// forkSessionUser is who holds the session raw: a user's current role from users.json (not ok when the user is gone
// or disabled), or the owner as super admin for a session the one-time link made (Link). Any read error is signed out.
func forkSessionUser(dir, raw string, now time.Time) (forkEnvUser, bool) {
	tok := forkSessionTok(dir, raw, now)
	if tok == nil {
		return forkEnvUser{}, false
	}
	if tok.User == "" {
		return forkEnvUser{Name: forkLinkUser, Role: ForkRoleSuper, Remembered: tok.Remember, Link: true}, true
	}
	var u *forkUser
	if err := forkUsersUpdate(dir, func(users *[]forkUser) bool {
		if i := forkFindUser(*users, tok.User); i >= 0 {
			v := (*users)[i]
			u = &v
		}
		return false
	}); err != nil || u == nil || u.Disabled {
		return forkEnvUser{}, false
	}
	return forkEnvUser{Name: u.Name, Role: u.Role, Remembered: tok.Remember}, true
}

// forkUserOf is the request's signed-in user for the envelope and the audit: nil unless users are on (forkGateOn) and
// the session is valid.
func forkUserOf(dir string, req *http.Request, now time.Time) *forkEnvUser {
	if dir == "" || !forkGateOn(dir) {
		return nil
	}
	u, ok := forkSessionUser(dir, sessionOf(req), now)
	if !ok {
		return nil
	}
	return &u
}

// forkActor names the writer of a console event: the user, the owner for a link session, consoleBy when open.
func (s *obsServer) forkActor(req *http.Request) string {
	if u := forkUserOf(s.consoleDir(), req, s.now()); u != nil {
		return u.Name
	}
	return consoleBy
}

// forkGateOn: sign-in is on and users.json holds something. Without a users file the console keeps upstream's
// link-only sign-in (pages readable, writes need a session); a damaged but present file still gates (fail closed).
// The owner cannot switch sign-in on without a super admin (ForkSignInAllowed), so a live factory with it on gates.
func forkGateOn(dir string) bool {
	if forkOpen(dir) {
		return false
	}
	st, err := os.Stat(filepath.Join(dir, ForkUsersFile))
	return err == nil && st.Size() > 0
}

// forkAuthGate runs right after obsGuard (seam): true lets the request on.
func (s *obsServer) forkAuthGate(w http.ResponseWriter, req *http.Request) bool {
	dir := s.consoleDir()
	if !forkGateOn(dir) {
		return true
	}
	p, now := req.URL.Path, s.now()
	if p == forkLinkPath || strings.HasPrefix(p, forkAssetsPrefix) || s.forkMachineReader(req) {
		return true
	}
	login := p == forkLoginPath
	_, signed := forkSessionUser(dir, sessionOf(req), now)
	if signed && !login {
		return true
	}
	if signed && req.Method != http.MethodPost {
		http.Redirect(w, req, forkRootPath, http.StatusSeeOther)
		return false
	}
	lim, ip := forkLimiterOf(dir), clientIP(req)
	if !signed {
		if ok, wait := lim.allow(forkRateAnon+ip, forkAnonPerMin, now); !ok {
			forkTooManyAnswer(w, req, wait)
			return false
		}
	}
	if login && req.Method == http.MethodPost {
		if ok, wait := lim.allow(forkRateLogin+ip, forkLoginPerMin, now); !ok {
			forkTooManyAnswer(w, req, wait)
			return false
		}
		s.forkLoginPost(w, req)
		return false
	}
	if login {
		return true
	}
	if (req.Method == http.MethodGet || req.Method == http.MethodHead) && strings.Contains(req.Header.Get("Accept"), forkAcceptHTML) {
		next := url.Values{forkLoginNext: {req.URL.RequestURI()}}
		http.Redirect(w, req, forkLoginPath+"?"+next.Encode(), http.StatusFound)
		return false
	}
	w.Header().Set("Content-Type", forkJSONHeader)
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(forkSignInBody))
	return false
}

// forkLoginPost answers POST /login: name and password, "Keep me signed in", back to next.
func (s *obsServer) forkLoginPost(w http.ResponseWriter, req *http.Request) {
	dir, now := s.consoleDir(), s.now()
	w, req = forkPostRequest(w, req, dir, now, s.forkNav)
	req.Body = http.MaxBytesReader(w, req.Body, forkLoginLimit)
	if !sameOrigin(req) {
		http.Error(w, "cross-origin request refused", http.StatusForbidden)
		return
	}
	if err := req.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	name := forkNormName(req.PostForm.Get(forkFieldUser))
	pw := req.PostForm.Get(forkFieldPass)
	var u *forkUser
	_ = forkUsersUpdate(dir, func(users *[]forkUser) bool {
		if i := forkFindUser(*users, name); i >= 0 {
			v := (*users)[i]
			u = &v
		}
		return false
	})
	if u != nil && now.Before(u.LockedUntil) { // HM-180: locked, the password is not checked
		s.forkLoginFailed(req, name, forkWhyLocked)
		forkLockedAnswer(w, u.LockedUntil.Sub(now))
		return
	}
	stored := forkDummyHash()
	if u != nil {
		stored = u.Pass
	}
	good := forkCheckPassword(stored, pw)
	if why := forkFailWhy(u, good); why != "" {
		s.forkLoginFailed(req, name, why)
		if why == forkWhyPassword && forkCountFail(dir, u.Name, now) {
			_ = s.r.Log.Emit(forkEvLocked, nil, Event{Data: map[string]any{forkEvUser: u.Name, forkEvIP: clientIP(req)}})
		}
		http.Error(w, forkWrongLogin, http.StatusUnauthorized)
		return
	}
	forkClearFails(dir, u.Name)
	remember := req.PostForm.Get(forkFieldRemember) == forkRememberOn
	ttl := consoleSessionTTL
	if remember {
		ttl = forkRememberTTL
	}
	sess, err := forkNewSession(dir, u.Name, remember, now, ttl)
	if err != nil {
		http.Error(w, "sign-in failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	setSessionCookies(w, req, sess, int(ttl/time.Second))
	_ = s.r.Log.Emit(forkEvLogin, nil, Event{Data: map[string]any{forkEvBy: u.Name, forkEvIP: clientIP(req)}})
	http.Redirect(w, req, safeBack(req.PostForm.Get(forkLoginNext)), http.StatusSeeOther)
}

// forkFailWhy names why a sign-in fails ("" when it does not).
func forkFailWhy(u *forkUser, good bool) string {
	switch {
	case u == nil:
		return forkWhyUnknown
	case !good:
		return forkWhyPassword
	case u.Disabled:
		return forkWhyDisabled
	}
	return ""
}

// forkNewSession stores a new session of user (hash only) and returns its raw value.
func forkNewSession(dir, user string, remember bool, now time.Time, ttl time.Duration) (string, error) {
	sess, err := newToken()
	if err != nil {
		return "", err
	}
	err = consoleUpdate(dir, func(st *consoleState) bool {
		st.Sessions = append(pruneTokens(st.Sessions, now), consoleToken{Hash: tokenHash(sess), Expires: now.Add(ttl),
			Form: tokenHash(csrfToken(sess)), User: user, Remember: remember})
		return true
	})
	return sess, err
}

// forkLogoutTo is where Sign out lands: the login page when sign-in is on.
func forkLogoutTo(dir, def string) string {
	if forkOpen(dir) {
		return def
	}
	return forkLoginPath
}

// ForkSignInAllowed refuses console_sign_in on while no enabled super admin exists, so the owner cannot lock
// themselves out (contract item 1). Called where the owner sets a value: `hivemill config` and the Settings form.
func ForkSignInAllowed(e Env, key, value string) error {
	if key == forkSignInKey && strings.TrimSpace(value) == forkOn && !forkHasSuper(ConsoleDir(e)) {
		return errForkNoSuper
	}
	return nil
}
