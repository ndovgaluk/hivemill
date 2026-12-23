package hm

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// HM-164/HM-165: one way to manage the factory. Every config key is changed from the console, by anyone who reaches
// it, without sign-in and without a confirm step (owner, 2026-12-23: "authentication later", "no obstacles"). The
// same-origin check, the value checks of SetCfg and the console.change audit stay; a secret's value is never echoed.

const (
	forkSignInKey       = "console_sign_in" // off (the default): the console is open; on: upstream's one-time sign-in link
	forkOpenSession     = "hivemill-open-console-session-2026-12-23"
	forkSetAnyPath      = "/settings/set"
	forkResetPath       = "/settings/reset"
	forkSetFieldBack    = "back"
	forkValueMax        = 4000
	forkSetOff          = "off"
	forkSetZero         = "0"
	forkSetUnknown      = "unknown setting %q"
	forkSetSecretRefuse = "%s: the value was refused"
	forkSetOneLine      = "enter one line of at most %d characters"
	forkSetWhole        = "enter a whole number"
	forkSetOnOff        = "enter on or off"
	forkSetBool         = "enter true or false"
	forkOn, forkOffWord = "on", "off"
	forkTrue, forkFalse = "true", "false"
)

// forkKnownKey: a key SetCfg accepts (Defaults, a machine's mode or label, a project's channel).
func forkKnownKey(k string) bool {
	if _, ok := Defaults[k]; ok {
		return true
	}
	_, ch := channelKey(k)
	return ch || modeKey(k) || machineLabelCfg(k)
}

// forkCheckValue validates v the way the console's own forms do, minus their "a guardrail only tightens" rule: the
// owner may move any setting either way. Store.SetCfg checks again (models, budgets, workflows, ...).
func forkCheckValue(k, v string) (string, error) {
	if _, ok := ForkSettingOf(k); ok {
		return ForkCheckSetting(k, v)
	}
	v = strings.TrimSpace(v)
	_, routine := routineRules[k]
	if _, editable := consoleEditable(k); editable || routine { // the console's own forms knew this key's type
		if consoleOffOK[k] && (v == forkSetOff || v == forkSetZero) {
			return v, nil // no limit: allowed from the console now
		}
		return v, consoleCheck(k, v, v) // old = new: never a move, so only the type and range checks apply
	}
	if len(v) > forkValueMax || strings.ContainsAny(v, "\r\n") {
		return "", fmt.Errorf(forkSetOneLine, forkValueMax)
	}
	switch def := Defaults[k]; {
	case def != "" && forkSetDigits.MatchString(def) && !forkSetDigits.MatchString(v):
		return "", fmt.Errorf(forkSetWhole)
	case (def == forkOn || def == forkOffWord) && v != forkOn && v != forkOffWord:
		return "", fmt.Errorf(forkSetOnOff)
	case (def == forkTrue || def == forkFalse) && v != forkTrue && v != forkFalse:
		return "", fmt.Errorf(forkSetBool)
	}
	return v, nil
}

// forkSetPost answers POST /settings/set: key, value and back (where to return). Seam in forkSettingsPost.
func (s *obsServer) forkSetPost(w http.ResponseWriter, req *http.Request) {
	key := strings.TrimSpace(req.PostForm.Get(forkSetFieldKey))
	if !forkKnownKey(key) {
		http.Error(w, fmt.Sprintf(forkSetUnknown, key), http.StatusUnprocessableEntity)
		return
	}
	clean, err := forkCheckValue(key, req.PostForm.Get(forkSetFieldValue))
	if err == nil {
		err = ForkSignInAllowed(s.r.Env, key, clean) // HM-179: no sign-in without a super admin
	}
	if err == nil {
		old := s.r.Store.Cfg(key)
		if clean != old {
			if err = s.r.Store.SetCfg(key, clean); err == nil {
				s.consoleAudit(req, key, old, clean)
			}
		}
	}
	if err != nil {
		msg := key + ": " + err.Error()
		if consoleSecret(key) {
			msg = fmt.Sprintf(forkSetSecretRefuse, key) // an error text may quote the value
		}
		http.Error(w, msg, http.StatusUnprocessableEntity)
		return
	}
	settingsRedirect(w, req, forkBackOr(req, forkSettingsPath)+forkSetSavedOne)
}

// forkBackOr is the local page the form names in back, else def; a query is dropped so the saved marker is clean.
func forkBackOr(req *http.Request, def string) string {
	b := req.PostForm.Get(forkSetFieldBack)
	if b == "" {
		return def
	}
	b = safeBack(b)
	if i := strings.IndexAny(b, "?#"); i >= 0 {
		b = b[:i]
	}
	return b
}

// forkOpenCheck maps a console directory to how its server reads console_sign_in, so the auth helpers, which only
// know the directory, see a change at once.
var forkOpenCheck sync.Map

func forkRegisterOpen(dir string, cfg func(string) string) {
	forkOpenCheck.Store(dir, func() bool { return cfg(forkSignInKey) != forkOn })
}

// forkOpen: the console at dir needs no sign-in.
func forkOpen(dir string) bool {
	f, ok := forkOpenCheck.Load(dir)
	return ok && f.(func() bool)()
}

// forkSession is the request's console session: its own valid one, else the open console's, else "" (signed out).
func forkSession(dir string, req *http.Request, now time.Time) string {
	if s := sessionOf(req); s != "" && validSession(dir, s, now) {
		return s
	}
	if forkOpen(dir) {
		return forkOpenSession
	}
	return ""
}

// forkFormToken is the form token a page outside /settings carries: the browser's own when valid, else the open
// console's, else "".
func forkFormToken(dir string, req *http.Request, now time.Time) string {
	if t := formTokenOf(req); t != "" && validForm(dir, t, now) {
		return t
	}
	if forkOpen(dir) {
		return csrfToken(forkOpenSession)
	}
	return ""
}

func init() {
	Defaults[forkSignInKey] = forkOffWord
	ForkRegisterSetting(ForkSetting{Key: forkSignInKey, Group: forkGroupConsole, Label: "Sign-in",
		Help: "Off (the default): anyone who reaches the console can change everything, with no sign-in. On: the console is read-only until you open a link from `hivemill console login` on the factory's machine.",
		Kind: ForkChoice, Options: []ForkOption{{forkOffWord, "Off: open console"}, {forkOn, "On: one-time sign-in link"}}})
}

// UnsetCfg removes key's stored value, so Cfg falls back to Defaults (a key without a default reads as empty).
func (s *SQLite) UnsetCfg(key string) error {
	if !forkKnownKey(key) {
		return fmt.Errorf(forkSetUnknown, key)
	}
	_, err := s.db.Exec(`DELETE FROM hm_config WHERE key=?`, key)
	return err
}

// forkResetPost answers POST /settings/reset: key and back. The setting goes back to its default at once (HM-166).
func (s *obsServer) forkResetPost(w http.ResponseWriter, req *http.Request) {
	key := strings.TrimSpace(req.PostForm.Get(forkSetFieldKey))
	st, ok := s.r.Store.(interface{ UnsetCfg(string) error })
	if !ok || !forkKnownKey(key) {
		http.Error(w, fmt.Sprintf(forkSetUnknown, key), http.StatusUnprocessableEntity)
		return
	}
	old := s.r.Store.Cfg(key)
	if err := st.UnsetCfg(key); err != nil {
		http.Error(w, key+": "+err.Error(), http.StatusInternalServerError)
		return
	}
	if now := s.r.Store.Cfg(key); now != old {
		s.consoleAudit(req, key, old, now)
	}
	settingsRedirect(w, req, forkBackOr(req, forkSettingsPath)+forkSetSavedOne)
}

// forkShownByPage are default keys a settings page edits through its own controls, not a key row: projects is the
// Projects page's on/off switches.
var forkShownByPage = map[string]string{"projects": "projects"}

const (
	forkOtherGroupID   = "other"
	forkOtherGroupName = "More settings"
	forkOtherHelp      = "A factory setting no other settings page shows."
)

// forkShownElsewhere is every default key some settings page other than Limits gives a row (HM-167). Keep it in step
// with those pages' tables: TestForkEverySettingHasARow fails on a key that has no row anywhere.
func (s *obsServer) forkShownElsewhere() map[string]bool {
	out := map[string]bool{}
	for k := range forkShownByPage {
		out[k] = true
	}
	for k := range agentCfgKeys {
		out[k] = true
	}
	for _, k := range reviewRoundKeys {
		out[k] = true
	}
	for _, k := range reviewTimingKeys {
		out[k.key] = true
	}
	for k := range guardUsageText {
		out[k] = true
	}
	for _, k := range notifyKeys {
		out[k.key] = true
	}
	for _, k := range machineCapKeys(strings.TrimSpace(s.r.Store.Cfg("session_machines")) != "") {
		out[k] = true
	}
	for _, f := range forkSettingRegistry {
		out[f.Key] = true
	}
	for _, b := range builtinRegistry { // the Built-in tab (HM-174)
		out[b.Key] = true
	}
	for _, k := range []string{"t3_auto_merge", "auto_revert"} { // Review bot's merge rows
		out[k] = true
	}
	return out
}

// forkOtherGroup is the Limits group of the default keys no page shows yet; shown holds the keys Limits already has.
func (s *obsServer) forkOtherGroup(shown map[string]bool) (consoleGroup, bool) {
	else_ := s.forkShownElsewhere()
	g := consoleGroup{ID: forkOtherGroupID, Name: forkOtherGroupName, Reserved: true} // classic pages: no group form; React saves each row
	for _, k := range DefaultKeys() {
		if shown[k] || else_[k] {
			continue
		}
		raw, def := strings.TrimSpace(s.r.Store.Cfg(k)), Defaults[k]
		row := consoleRow{Key: k, Name: k, Help: forkOtherHelp, Value: raw, Shown: or(raw, "not set"), Default: def, Secret: consoleSecret(k)}
		if row.Secret {
			row.Value = ""
			row.Shown = map[bool]string{true: "set", false: "not set"}[raw != ""]
		}
		row.Changed = raw != def
		g.Rows = append(g.Rows, row)
	}
	sort.SliceStable(g.Rows, func(i, j int) bool { return g.Rows[i].Key < g.Rows[j].Key })
	return g, len(g.Rows) > 0
}
