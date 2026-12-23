package hm

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// HM-181: the users page and the account posts, through the real handler.

const (
	forkUsersBob     = "bob"
	forkUsersBobPass = "battery staple 9"
	forkUsersNewPass = "another horse 77"
	forkUsersJSON    = "application/json"
)

func forkUsersForm(sess string, kv ...string) url.Values {
	f := url.Values{forkSetFieldCSRF: {csrfToken(sess)}}
	for i := 0; i+1 < len(kv); i += 2 {
		f.Set(kv[i], kv[i+1])
	}
	return f
}

func forkSignIn(t *testing.T, c *consoleRig, name, pass string) string {
	t.Helper()
	return forkAuthCookie(t, forkAuthLogin(c, name, pass, "")).Value
}

// forkUsersList is GET /settings/users as JSON: the status and the rows.
func forkUsersList(t *testing.T, c *consoleRig, sess string) (int, []forkUsersRow, string) {
	t.Helper()
	w := c.do(http.MethodGet, forkUsersPath, nil, sess, map[string]string{"Accept": forkUsersJSON})
	var env struct {
		Page struct {
			Console struct{ Users *forkUsersPage }
		}
	}
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	if env.Page.Console.Users == nil {
		return w.Code, nil, w.Body.String()
	}
	return w.Code, env.Page.Console.Users.Rows, w.Body.String()
}

func forkUsersRowOf(rows []forkUsersRow, name string) *forkUsersRow {
	for i := range rows {
		if rows[i].Name == name {
			return &rows[i]
		}
	}
	return nil
}

func TestForkAuthUsersSuperAdmin(t *testing.T) {
	c := forkAuthRig(t)
	sess := forkSignIn(t, c, forkAuthName, forkAuthPass)
	steps := []struct {
		kv    []string
		check func(r *forkUsersRow) bool
	}{
		{[]string{forkFieldOp, forkOpAdd, forkFieldName, forkUsersBob, forkFieldRole, ForkRoleAdmin, forkFieldPassword, forkUsersBobPass},
			func(r *forkUsersRow) bool { return r != nil && r.Role == ForkRoleAdmin }},
		{[]string{forkFieldOp, forkOpRole, forkFieldName, forkUsersBob, forkFieldRole, ForkRoleSuper}, func(r *forkUsersRow) bool { return r.Role == ForkRoleSuper }},
		{[]string{forkFieldOp, forkOpDisable, forkFieldName, forkUsersBob}, func(r *forkUsersRow) bool { return r.Disabled }},
		{[]string{forkFieldOp, forkOpEnable, forkFieldName, forkUsersBob}, func(r *forkUsersRow) bool { return !r.Disabled }},
		{[]string{forkFieldOp, forkOpPassword, forkFieldName, forkUsersBob, forkFieldPassword, forkUsersNewPass}, func(r *forkUsersRow) bool { return r != nil }},
		{[]string{forkFieldOp, forkOpDelete, forkFieldName, forkUsersBob, forkFieldConfirm, forkFieldYes}, func(r *forkUsersRow) bool { return r == nil }},
	}
	for _, st := range steps {
		if w := c.post(forkUsersPath, forkUsersForm(sess, st.kv...), sess); w.Code != http.StatusSeeOther {
			t.Fatalf("%v: %d %s", st.kv, w.Code, w.Body.String())
		}
		code, rows, body := forkUsersList(t, c, sess)
		if code != http.StatusOK || !st.check(forkUsersRowOf(rows, forkUsersBob)) || strings.Contains(body, ForkHashScheme) {
			t.Fatalf("after %v: %d %+v", st.kv, code, rows)
		}
	}
	ch := c.changes()
	if len(ch) != len(steps) {
		t.Fatalf("console.change rows %d, want %d", len(ch), len(steps))
	}
	for _, d := range ch {
		if d[forkEvBy] != forkAuthName || strings.Contains(fmt.Sprint(d), forkUsersBobPass) || strings.Contains(fmt.Sprint(d), forkUsersNewPass) {
			t.Fatalf("change %v", d)
		}
	}
	// the delete answers a danger confirm step first
	_ = c.post(forkUsersPath, forkUsersForm(sess, forkFieldOp, forkOpAdd, forkFieldName, forkUsersBob, forkFieldRole, ForkRoleAdmin, forkFieldPassword, forkUsersBobPass), sess)
	w := c.do(http.MethodPost, forkUsersPath, forkUsersForm(sess, forkFieldOp, forkOpDelete, forkFieldName, forkUsersBob), sess,
		map[string]string{"Origin": consoleOrigin, "Accept": forkUsersJSON})
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if conf, _ := out[forkPostConfirm].(map[string]any); conf == nil || conf["danger"] != true {
		t.Fatalf("delete confirm: %d %s", w.Code, w.Body.String())
	}
}

func TestForkAuthUsersAdminRefused(t *testing.T) {
	c := forkAuthRig(t)
	if err := ForkUserAdd(c.r.Env, forkUsersBob, ForkRoleAdmin, forkUsersBobPass, time.Now()); err != nil {
		t.Fatal(err)
	}
	sess := forkSignIn(t, c, forkUsersBob, forkUsersBobPass)
	if code, _, _ := forkUsersList(t, c, sess); code != http.StatusForbidden {
		t.Fatalf("admin GET: %d", code)
	}
	if w := c.post(forkUsersPath, forkUsersForm(sess, forkFieldOp, forkOpDisable, forkFieldName, forkAuthName), sess); w.Code != http.StatusForbidden {
		t.Fatalf("admin POST: %d", w.Code)
	}
	var env struct {
		Derived map[string]json.RawMessage
	}
	_ = json.Unmarshal(c.do(http.MethodGet, forkSetPath+forkSetActLimits, nil, sess, map[string]string{"Accept": forkUsersJSON}).Body.Bytes(), &env)
	var v forkSettingsView
	_ = json.Unmarshal(env.Derived[forkDerivedSettings], &v)
	if v.Actions[forkSetActUsers] != "" || v.Actions[forkSetActAccount] == "" || len(v.Tabs) == 0 {
		t.Fatalf("admin actions %v", v.Actions)
	}
	for _, tab := range v.Tabs {
		if tab.ID == forkUsersTab {
			t.Fatal("an admin sees the users tab")
		}
	}
}

func TestForkAuthUsersLastSuper(t *testing.T) {
	c := forkAuthRig(t)
	link := c.login() // the owner's link session: a super admin, not the user ann
	for _, kv := range [][]string{
		{forkFieldOp, forkOpDelete, forkFieldName, forkAuthName, forkFieldConfirm, forkFieldYes},
		{forkFieldOp, forkOpDisable, forkFieldName, forkAuthName},
		{forkFieldOp, forkOpRole, forkFieldName, forkAuthName, forkFieldRole, ForkRoleAdmin},
	} {
		if w := c.post(forkUsersPath, forkUsersForm(link, kv...), link); w.Code != http.StatusUnprocessableEntity || strings.TrimSpace(w.Body.String()) != forkUsersLastSuper {
			t.Fatalf("%v: %d %q", kv, w.Code, w.Body.String())
		}
	}
	sess := forkSignIn(t, c, forkAuthName, forkAuthPass)
	w := c.post(forkUsersPath, forkUsersForm(sess, forkFieldOp, forkOpDelete, forkFieldName, forkAuthName, forkFieldConfirm, forkFieldYes), sess)
	if w.Code != http.StatusUnprocessableEntity || strings.TrimSpace(w.Body.String()) != forkUsersNotSelf {
		t.Fatalf("delete yourself: %d %q", w.Code, w.Body.String())
	}
	if _, rows, _ := forkUsersList(t, c, sess); len(rows) != 1 || !rows[0].LastSuper || !rows[0].Self || rows[0].Disabled {
		t.Fatalf("changed anyway: %+v", rows)
	}
}

func TestForkAuthUsersResetRevokes(t *testing.T) {
	c := forkAuthRig(t)
	if err := ForkUserAdd(c.r.Env, forkUsersBob, ForkRoleAdmin, forkUsersBobPass, time.Now()); err != nil {
		t.Fatal(err)
	}
	bob := forkSignIn(t, c, forkUsersBob, forkUsersBobPass)
	sess := forkSignIn(t, c, forkAuthName, forkAuthPass)
	if w := c.post(forkUsersPath, forkUsersForm(sess, forkFieldOp, forkOpPassword, forkFieldName, forkUsersBob, forkFieldPassword, forkUsersNewPass), sess); w.Code != http.StatusSeeOther {
		t.Fatalf("reset: %d %s", w.Code, w.Body.String())
	}
	if w := c.do(http.MethodGet, forkTwin(forkAuthTasks), nil, bob, nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("bob's old cookie: %d", w.Code)
	}
}

func TestForkAuthAccountPassword(t *testing.T) {
	c := forkAuthRig(t)
	sess := forkSignIn(t, c, forkAuthName, forkAuthPass)
	if w := c.post(forkAccountPath, forkUsersForm(sess, forkFieldOp, forkOpPassword, forkFieldCurrent, forkAuthWrong, forkFieldPassword, forkUsersNewPass), sess); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("wrong current: %d", w.Code)
	}
	w := c.post(forkAccountPath, forkUsersForm(sess, forkFieldOp, forkOpPassword, forkFieldCurrent, forkAuthPass, forkFieldPassword, forkUsersNewPass), sess)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != forkAccountBack {
		t.Fatalf("right current: %d %q", w.Code, w.Header().Get("Location"))
	}
	if w := forkAuthLogin(c, forkAuthName, forkAuthPass, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("old password: %d", w.Code)
	}
	if w := forkAuthLogin(c, forkAuthName, forkUsersNewPass, ""); w.Code != http.StatusSeeOther {
		t.Fatalf("new password: %d", w.Code)
	}
	if w := c.do(http.MethodGet, forkTwin(forkAuthTasks), nil, sess, nil); w.Code != http.StatusOK {
		t.Fatalf("the current session stays: %d", w.Code)
	}
}

func TestForkAuthAccountForget(t *testing.T) {
	c := forkAuthRig(t)
	here := forkAuthCookie(t, forkAuthLogin(c, forkAuthName, forkAuthPass, forkRememberOn)).Value
	other := forkAuthCookie(t, forkAuthLogin(c, forkAuthName, forkAuthPass, forkRememberOn)).Value
	w := c.post(forkAccountPath, forkUsersForm(here, forkFieldOp, forkOpForget), here)
	if w.Code != http.StatusSeeOther || forkAuthCookie(t, w).MaxAge != int(consoleSessionTTL/time.Second) {
		t.Fatalf("forget: %d %v", w.Code, w.Header().Values("Set-Cookie"))
	}
	for sess, want := range map[string]int{here: http.StatusOK, other: http.StatusUnauthorized} {
		if got := c.do(http.MethodGet, forkTwin(forkAuthTasks), nil, sess, nil).Code; got != want {
			t.Errorf("session after forget: %d, want %d", got, want)
		}
	}
	if u, ok := forkSessionUser(ConsoleDir(c.r.Env), here, time.Now()); !ok || u.Remembered {
		t.Fatalf("this browser still remembered: %+v", u)
	}
}
