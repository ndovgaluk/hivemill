package hm

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const (
	setTestBudgetKey = "task_budget_usd" // owner-reserved upstream (money)
	setTestModelKey  = "model"           // owner-reserved upstream (every model key)
	setTestRetryKey  = "retry_max"       // a guardrail that only tightens upstream
	setTestSecretKey = "alert_cmd"       // secret-like: a command
	setTestSecretVal = "zz-test-secret-command --token zz-test-token-value"
	setTestCrossSite = "https://evil.example.com"
)

// openRig is a console with sign-in off: the factory's default (HM-164).
func openRig(t *testing.T) *consoleRig {
	t.Helper()
	c := newConsoleRig(t)
	if err := c.sq.SetCfg(forkSignInKey, forkOffWord); err != nil {
		t.Fatal(err)
	}
	return c
}

// openForm is a set form with the token the open console's pages carry.
func openForm(kv ...string) url.Values {
	f := url.Values{forkSetFieldCSRF: {csrfToken(forkOpenSession)}}
	for i := 0; i+1 < len(kv); i += 2 {
		f.Set(kv[i], kv[i+1])
	}
	return f
}

func TestForkSetAnyKeyWithoutSession(t *testing.T) {
	c := openRig(t)
	for _, tc := range []struct{ key, val string }{
		{setTestBudgetKey, "9"},              // money: was owner-reserved
		{setTestModelKey, "claude-opus-5-5"}, // a model: was owner-reserved
		{setTestRetryKey, "7"},               // loosens a guardrail: was refused
	} {
		w := c.post(forkSetAnyPath, openForm(forkSetFieldKey, tc.key, forkSetFieldValue, tc.val), "")
		if w.Code != http.StatusSeeOther {
			t.Fatalf("%s=%s: %d %s", tc.key, tc.val, w.Code, w.Body.String())
		}
		if got := c.sq.Cfg(tc.key); got != tc.val {
			t.Errorf("%s stored %q, want %q", tc.key, got, tc.val)
		}
	}
	if n := len(c.changes()); n != 3 {
		t.Errorf("audit has %d changes, want 3", n)
	}
}

func TestForkSetJSONAnswer(t *testing.T) {
	c := openRig(t)
	w, out := c.postJSON(forkSetAnyPath, openForm(forkSetFieldKey, setTestRetryKey, forkSetFieldValue, "4", forkSetFieldBack, "/settings/limits"), "")
	if w.Code != http.StatusOK || out["ok"] != true || !strings.HasPrefix(out["location"].(string), "/settings/limits") {
		t.Fatalf("json answer %d %v", w.Code, out)
	}
}

func TestForkSetSecretNeverEchoed(t *testing.T) {
	c := openRig(t)
	w := c.post(forkSetAnyPath, openForm(forkSetFieldKey, setTestSecretKey, forkSetFieldValue, setTestSecretVal), "")
	if w.Code != http.StatusSeeOther || c.sq.Cfg(setTestSecretKey) != setTestSecretVal {
		t.Fatalf("secret not saved: %d %q", w.Code, c.sq.Cfg(setTestSecretKey))
	}
	if strings.Contains(w.Body.String(), "zz-test-token-value") {
		t.Error("the answer quotes the secret")
	}
	for _, ch := range c.changes() {
		for _, v := range ch {
			if s, _ := v.(string); strings.Contains(s, "zz-test-token-value") {
				t.Errorf("the audit holds the secret: %v", ch)
			}
		}
	}
	page := c.do(http.MethodGet, "/api/fork/v1/page/settings/limits", nil, "", nil).Body.String()
	if strings.Contains(page, "zz-test-token-value") {
		t.Error("the page JSON shows the secret")
	}
}

func TestForkSetRefusals(t *testing.T) {
	c := openRig(t)
	if w := c.do(http.MethodPost, forkSetAnyPath, openForm(forkSetFieldKey, setTestRetryKey, forkSetFieldValue, "5"), "",
		map[string]string{forkTestOrigin: setTestCrossSite}); w.Code != http.StatusForbidden || c.sq.Cfg(setTestRetryKey) != Defaults[setTestRetryKey] {
		t.Errorf("another site: %d, stored %q", w.Code, c.sq.Cfg(setTestRetryKey))
	}
	if w := c.post(forkSetAnyPath, openForm(forkSetFieldKey, "zz_no_such_key", forkSetFieldValue, "1"), ""); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("unknown key: %d", w.Code)
	}
	if w := c.post(forkSetAnyPath, openForm(forkSetFieldKey, setTestRetryKey, forkSetFieldValue, "many"), ""); w.Code != http.StatusUnprocessableEntity ||
		c.sq.Cfg(setTestRetryKey) != Defaults[setTestRetryKey] {
		t.Errorf("not a number: %d, stored %q", w.Code, c.sq.Cfg(setTestRetryKey))
	}
	if w := c.post(forkSetAnyPath, openForm(forkSetFieldKey, setTestModelKey, forkSetFieldValue, "zz-not-a-model"), ""); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("SetCfg's model check: %d", w.Code)
	}
	if w := c.post(forkSetAnyPath, openForm(forkSetFieldKey, setTestRetryKey, forkSetFieldValue, "3", forkSetFieldCSRF, "zz-wrong"), ""); w.Code != http.StatusForbidden {
		t.Errorf("wrong form token: %d", w.Code)
	}
}

func TestForkSignInOnNeedsSession(t *testing.T) {
	c := newConsoleRig(t) // the test runner keeps sign-in on
	if w := c.post(forkSetAnyPath, openForm(forkSetFieldKey, setTestRetryKey, forkSetFieldValue, "3"), ""); w.Code != http.StatusUnauthorized {
		t.Errorf("sign-in on, no session: %d, want 401", w.Code)
	}
	sess := c.login()
	f := url.Values{forkSetFieldCSRF: {csrfToken(sess)}, forkSetFieldKey: {setTestRetryKey}, forkSetFieldValue: {"3"}}
	if w := c.post(forkSetAnyPath, f, sess); w.Code != http.StatusSeeOther || c.sq.Cfg(setTestRetryKey) != "3" {
		t.Errorf("signed in: %d, stored %q", w.Code, c.sq.Cfg(setTestRetryKey))
	}
}

func TestForkOpenPagesAreSigned(t *testing.T) {
	c := openRig(t)
	body := c.do(http.MethodGet, "/api/fork/v1/page/settings/limits", nil, "", nil).Body.String()
	if !strings.Contains(body, `"signed":true`) || !strings.Contains(body, `"open":true`) || !strings.Contains(body, csrfToken(forkOpenSession)) {
		t.Fatalf("open console twin is not signed: %.300s", body)
	}
}

func TestForkResetToDefault(t *testing.T) {
	c := openRig(t)
	if err := c.sq.SetCfg("max_concurrent", "5"); err != nil {
		t.Fatal(err)
	}
	w := c.post(forkResetPath, openForm(forkSetFieldKey, "max_concurrent", forkSetFieldBack, "/settings/limits"), "")
	if w.Code != http.StatusSeeOther {
		t.Fatalf("reset: %d %s", w.Code, w.Body.String())
	}
	if _, stored := c.sq.CfgStored("max_concurrent"); stored || c.sq.Cfg("max_concurrent") != Defaults["max_concurrent"] {
		t.Errorf("after reset: stored %v, value %q", stored, c.sq.Cfg("max_concurrent"))
	}
	if ch := c.changes(); len(ch) != 1 || ch[0]["old"] != "5" || ch[0]["new"] != Defaults["max_concurrent"] {
		t.Errorf("audit %v", ch)
	}
	// a looser default is not a confirm step: the reset saves at once
	if err := c.sq.SetCfg(setTestRetryKey, "0"); err != nil {
		t.Fatal(err)
	}
	if w := c.post(forkResetPath, openForm(forkSetFieldKey, setTestRetryKey), ""); w.Code != http.StatusSeeOther || c.sq.Cfg(setTestRetryKey) != Defaults[setTestRetryKey] {
		t.Errorf("looser reset: %d, value %q", w.Code, c.sq.Cfg(setTestRetryKey))
	}
}

func TestForkResetRefusals(t *testing.T) {
	c := openRig(t)
	if err := c.sq.SetCfg("max_concurrent", "5"); err != nil {
		t.Fatal(err)
	}
	if w := c.do(http.MethodPost, forkResetPath, openForm(forkSetFieldKey, "max_concurrent"), "", map[string]string{forkTestOrigin: setTestCrossSite}); w.Code != http.StatusForbidden || c.sq.Cfg("max_concurrent") != "5" {
		t.Errorf("another site: %d, value %q", w.Code, c.sq.Cfg("max_concurrent"))
	}
	if w := c.post(forkResetPath, openForm(forkSetFieldKey, "zz_no_such_key"), ""); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("unknown key: %d", w.Code)
	}
}

// forkCollectKeys gathers every "Key"/"key" string under v, leaving out the search index (it names keys, it edits none).
func forkCollectKeys(v any, out map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if k == "index" {
				continue
			}
			if s, ok := e.(string); ok && (k == "Key" || k == "key") {
				out[s] = true
			}
			forkCollectKeys(e, out)
		}
	case []any:
		for _, e := range x {
			forkCollectKeys(e, out)
		}
	}
}

// HM-167: every default key has a row on some settings page of the open console, so nothing is set only from the CLI.
func TestForkEverySettingHasARow(t *testing.T) {
	c := openRig(t)
	seen := map[string]bool{}
	tabs := append((&consoleView{}).Tabs(), [2]string{forkSettingsTab, ""}, [2]string{forkBuiltinTab, ""})
	for _, tab := range tabs {
		w := c.do(http.MethodGet, forkPagePrefix+"/settings/"+tab[0], nil, "", nil)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d", tab[0], w.Code)
		}
		var env map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
			t.Fatalf("%s: %v", tab[0], err)
		}
		forkCollectKeys(env["page"], seen)
	}
	var missing []string
	for _, k := range DefaultKeys() {
		if !seen[k] && forkShownByPage[k] == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		t.Errorf("%d settings have no row on any settings page: %s", len(missing), strings.Join(missing, ", "))
	}
}
