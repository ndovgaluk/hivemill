package hm

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
)

const (
	forkEvConsoleChange = "console.change" // upstream's audit event (consoleAudit)
	forkTestDangerKey   = "zz_fork_danger"
	forkTestIntKey      = "zz_fork_int"
)

// forkTestDanger registers a Danger switch for one test.
func forkTestDanger(t *testing.T) {
	t.Helper()
	Defaults[forkTestDangerKey] = forkSwitchOff
	ForkRegisterSetting(ForkSetting{Key: forkTestDangerKey, Group: forkGroupConsole, Label: "Danger", Kind: ForkSwitch, Danger: true})
	t.Cleanup(func() {
		forkSettingRegistry = slices.DeleteFunc(forkSettingRegistry, func(s ForkSetting) bool { return s.Key == forkTestDangerKey })
		delete(Defaults, forkTestDangerKey)
	})
}

func forkSetForm(sess, key, value string) url.Values {
	return url.Values{forkSetFieldCSRF: {csrfToken(sess)}, forkSetFieldKey: {key}, forkSetFieldValue: {value}}
}

func forkConsoleChanges(t *testing.T, c *consoleRig) []Event {
	t.Helper()
	evs, _ := c.r.Log.Read()
	var out []Event
	for _, e := range evs {
		if e.Event == forkEvConsoleChange {
			out = append(out, e)
		}
	}
	return out
}

func TestForkCheckSetting(t *testing.T) {
	forkTestDanger(t)
	Defaults[forkTestIntKey] = "3"
	ForkRegisterSetting(ForkSetting{Key: forkTestIntKey, Group: forkGroupConsole, Label: "N", Kind: ForkInt, Min: 1, Max: 9})
	t.Cleanup(func() {
		forkSettingRegistry = slices.DeleteFunc(forkSettingRegistry, func(s ForkSetting) bool { return s.Key == forkTestIntKey })
		delete(Defaults, forkTestIntKey)
	})
	for _, c := range []struct {
		key, in, want string
		ok            bool
	}{
		{forkTestDangerKey, forkSwitchOn, forkSwitchOn, true},
		{forkTestDangerKey, "2", "", false},
		{forkTestIntKey, "9", "9", true},
		{forkTestIntKey, "10", "", false},
		{forkTestIntKey, "0", "", false},
		{forkTestIntKey, "-1", "", false},
		{forkTestIntKey, "٣", "", false}, // a non-ASCII digit
		{forkSignInKey, forkOn, forkOn, true},
		{forkSignInKey, "nonsense", "", false},
		{TsrWebURLKey, "https://tsr.example.com:4001/app/", "https://tsr.example.com:4001/app", true},
		{TsrWebURLKey, "", "", true},
		{TsrWebURLKey, "javascript:alert(1)", "", false},
		{TsrWebURLKey, "https://tsr.example.com/" + strings.Repeat("a", 60), "", false},
		{"max_concurrent", "1", "", false}, // not a fork setting
	} {
		got, err := ForkCheckSetting(c.key, c.in)
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("%s=%q: %q, %v; want %q ok=%v", c.key, c.in, got, err, c.want, c.ok)
		}
	}
}

func TestForkSettingsRegistry(t *testing.T) {
	for _, s := range ForkSettings() {
		if _, ok := Defaults[s.Key]; !ok {
			t.Errorf("%s is not in Defaults", s.Key)
		}
		for _, o := range s.Options {
			if o.Value == "" || o.Label == "" {
				t.Errorf("%s: empty option %+v", s.Key, o)
			}
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a duplicate key did not panic")
		}
	}()
	ForkRegisterSetting(ForkSetting{Key: forkSignInKey, Kind: ForkChoice})
}

func TestForkSettingsPostRefused(t *testing.T) {
	c := newConsoleRig(t)
	sess := c.login()
	good := forkSetForm(sess, forkSignInKey, forkOffWord)
	if w := c.post(forkSettingsPath, good, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d, want 401", w.Code)
	}
	bad := forkSetForm(sess, forkSignInKey, forkOffWord)
	bad.Set(forkSetFieldCSRF, "wrong")
	if w := c.post(forkSettingsPath, bad, sess); w.Code != http.StatusForbidden {
		t.Errorf("wrong token: %d, want 403", w.Code)
	}
	if w := c.do(http.MethodPost, forkSettingsPath, good, sess, map[string]string{"Origin": "http://evil.example"}); w.Code != http.StatusForbidden {
		t.Errorf("cross-origin: %d, want 403", w.Code)
	}
	if w := c.post(forkSettingsPath, forkSetForm(sess, "max_concurrent", "1"), sess); w.Code != http.StatusForbidden {
		t.Errorf("unregistered key: %d, want 403", w.Code)
	}
	for key, v := range map[string]string{forkSignInKey: "nonsense", TsrWebURLKey: "javascript:alert(1)"} {
		w := c.post(forkSettingsPath, forkSetForm(sess, key, v), sess)
		if w.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s=%q: %d, want 422", key, v, w.Code)
		}
	}
	if c.r.Store.Cfg(forkSignInKey) != forkOn || c.r.Store.Cfg(TsrWebURLKey) != "" || len(forkConsoleChanges(t, c)) != 0 {
		t.Fatal("a refused post changed the config or was audited")
	}
}

func TestForkSettingsPostIntRefused(t *testing.T) {
	c := newConsoleRig(t)
	sess := c.login()
	Defaults[forkTestIntKey] = "3"
	ForkRegisterSetting(ForkSetting{Key: forkTestIntKey, Group: forkGroupConsole, Label: "N", Kind: ForkInt, Min: 1, Max: 9})
	t.Cleanup(func() {
		forkSettingRegistry = slices.DeleteFunc(forkSettingRegistry, func(s ForkSetting) bool { return s.Key == forkTestIntKey })
		delete(Defaults, forkTestIntKey)
	})
	for _, v := range []string{"x1", "99"} {
		w := c.post(forkSettingsPath, forkSetForm(sess, forkTestIntKey, v), sess)
		if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "1 to 9") {
			t.Errorf("%q: %d %.200s", v, w.Code, w.Body.String())
		}
	}
	if c.r.Store.Cfg(forkTestIntKey) != "3" {
		t.Fatal("a refused int was stored")
	}
}

func TestForkSettingsPostSaves(t *testing.T) {
	c := newConsoleRig(t)
	sess := c.login()
	w := c.post(forkSettingsPath, forkSetForm(sess, forkSignInKey, forkOffWord), sess)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != forkSettingsPath+forkSetSavedOne+forkSetAnchor+forkSignInKey {
		t.Fatalf("save: %d %q", w.Code, w.Header().Get("Location"))
	}
	if c.r.Store.Cfg(forkSignInKey) != forkOffWord {
		t.Fatal("not stored")
	}
	evs := forkConsoleChanges(t, c)
	if len(evs) != 1 || evs[0].Data["what"] != forkSignInKey || evs[0].Data["old"] != forkOn || evs[0].Data["new"] != forkOffWord {
		t.Errorf("audit: %+v", evs)
	}
}

func TestForkSettingsDangerConfirms(t *testing.T) {
	forkTestDanger(t)
	c := newConsoleRig(t)
	sess := c.login()
	form := forkSetForm(sess, forkTestDangerKey, forkSwitchOn)
	w := c.post(forkSettingsPath, form, sess)
	if w.Code != http.StatusOK || c.r.Store.Cfg(forkTestDangerKey) != forkSwitchOff {
		t.Fatalf("without confirm: %d, stored %q", w.Code, c.r.Store.Cfg(forkTestDangerKey))
	}
	// the JSON answer is HM-103's confirm step, carrying the fields to post again
	w = c.do(http.MethodPost, forkSettingsPath, form, sess, map[string]string{"Origin": consoleOrigin, "Accept": forkJSONType})
	var ans map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &ans); err != nil || forkDig(ans, forkPostConfirm, "fields", forkFieldConfirm) != forkFieldYes ||
		forkDig(ans, forkPostConfirm, "fields", forkSetFieldValue) != forkSwitchOn {
		t.Fatalf("JSON confirm: %d %.300s", w.Code, w.Body.String())
	}
	form.Set(forkFieldConfirm, forkSetConfirmYes)
	if w := c.post(forkSettingsPath, form, sess); w.Code != http.StatusSeeOther || c.r.Store.Cfg(forkTestDangerKey) != forkSwitchOn {
		t.Fatalf("with confirm: %d, stored %q", w.Code, c.r.Store.Cfg(forkTestDangerKey))
	}
}

func TestForkSettingsGet(t *testing.T) {
	c := newConsoleRig(t)
	if err := c.r.Store.SetCfg(TsrWebURLKey, forkTestWebURL); err != nil {
		t.Fatal(err)
	}
	w := c.do(http.MethodGet, forkSettingsPath, nil, "", nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), forkTestWebURL) || !strings.Contains(w.Body.String(), forkReplacedRows[0].Now) {
		t.Fatalf("classic page: %d %.300s", w.Code, w.Body.String())
	}
	tw := c.do(http.MethodGet, forkTwin(forkSettingsPath), nil, "", nil)
	var env map[string]any
	if err := json.Unmarshal(tw.Body.Bytes(), &env); err != nil {
		t.Fatalf("twin: %d %.200s", tw.Code, tw.Body.String())
	}
	fork := forkDig(env, "page", "Console", "Fork")
	console := -1 // groups come in name order: find the console group
	for i, g := range forkDig(fork, "groups").([]any) {
		if g.(map[string]any)["name"] == forkGroupConsole {
			console = i
		}
	}
	if forkDig(fork, "groups", console, "rows", 0, "value") != forkTestWebURL || forkDig(fork, "replaced", 6, "key") != forkReplacedRows[6].Key ||
		forkDig(fork, "signed") != false {
		t.Errorf("twin page model: %.400v", fork)
	}
	if tok, _ := forkDig(env, forkSetFieldCSRF).(string); tok != "" || forkDig(fork, forkSetFieldCSRF) != nil || forkDig(fork, "CSRF") != nil {
		t.Errorf("signed out twin carries a token: %v", forkDig(env, forkSetFieldCSRF))
	}
	tabs, _ := forkDig(env, "derived", "settings", "tabs").([]any)
	if !slices.ContainsFunc(tabs, func(x any) bool { return forkDig(x, "id") == forkSettingsTab }) {
		t.Errorf("no fork tab in %v", tabs)
	}
}

// The settings search finds the fork's own settings (seam S85): by label and by key, linked to their row on the Fork tab.
func TestForkSettingsInSearch(t *testing.T) {
	c := newConsoleRig(t)
	for _, q := range []string{"theme", ForkThemeKey} {
		w := c.do(http.MethodGet, "/settings/search?q="+url.QueryEscape(q), nil, "", nil)
		if want := `href="` + forkSettingsPath + forkSetAnchor + ForkThemeKey + `"`; w.Code != http.StatusOK || !strings.Contains(w.Body.String(), want) {
			t.Errorf("search %q: %d, no %s", q, w.Code, want)
		}
	}
	// the live search in the browser gets the same entry, with its page and anchor
	want := forkSetHit{Path: forkSettingsPath, Anchor: strings.TrimPrefix(forkSetAnchor, "#") + ForkThemeKey, Key: ForkThemeKey}
	found := false
	for _, h := range forkSetIndex() {
		found = found || (h.Path == want.Path && h.Anchor == want.Anchor && h.Key == want.Key && strings.Contains(h.Text, "theme"))
	}
	if !found {
		t.Errorf("forkSetIndex: no %+v", want)
	}
}
