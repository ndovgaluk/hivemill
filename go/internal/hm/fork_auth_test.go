package hm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// HM-179: the sign-in gate and /login through the real handler (sign-in on: testRunner; users on: a user exists).

const (
	forkAuthName  = "ann"
	forkAuthPass  = "correct horse 1"
	forkAuthWrong = "wrong horse 22"
	forkAuthAsset = "/assets/obs/app.css"
	forkAuthTasks = "/tasks"
	forkAuthHTML  = "text/html,application/xhtml+xml"
)

func forkAuthRig(t *testing.T) *consoleRig {
	t.Helper()
	c := newConsoleRig(t)
	if err := ForkUserAdd(c.r.Env, forkAuthName, ForkRoleSuper, forkAuthPass, time.Now()); err != nil {
		t.Fatal(err)
	}
	return c
}

func forkAuthLogin(c *consoleRig, user, pass, remember string) *httptest.ResponseRecorder {
	c.t.Helper()
	f := url.Values{forkFieldUser: {user}, forkFieldPass: {pass}, forkLoginNext: {forkAuthTasks}}
	if remember != "" {
		f.Set(forkFieldRemember, remember)
	}
	return c.post(forkLoginPath, f, "")
}

func forkAuthCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, ck := range w.Result().Cookies() {
		if ck.Name == consoleCookie {
			return ck
		}
	}
	t.Fatalf("no session cookie: %d %s", w.Code, w.Body.String())
	return nil
}

func TestForkAuthGateRefuses(t *testing.T) {
	c := forkAuthRig(t)
	w := c.do(http.MethodGet, forkAuthTasks, nil, "", map[string]string{"Accept": forkAuthHTML})
	if w.Code != http.StatusFound || w.Header().Get("Location") != forkLoginPath+"?"+forkLoginNext+"=%2Ftasks" {
		t.Fatalf("html: %d %q", w.Code, w.Header().Get("Location"))
	}
	w = c.do(http.MethodGet, forkTwin(forkAuthTasks), nil, "", nil)
	if w.Code != http.StatusUnauthorized || strings.TrimSpace(w.Body.String()) != forkSignInBody {
		t.Fatalf("json: %d %s", w.Code, w.Body.String())
	}
}

func TestForkAuthGateLetsThrough(t *testing.T) {
	c := forkAuthRig(t)
	for _, p := range []string{forkAuthAsset, forkLoginPath} {
		if w := c.do(http.MethodGet, p, nil, "", map[string]string{"Accept": forkAuthHTML}); w.Code != http.StatusOK {
			t.Fatalf("%s: %d", p, w.Code)
		}
	}
	sess := forkAuthCookie(t, forkAuthLogin(c, forkAuthName, forkAuthPass, "")).Value
	if w := c.do(http.MethodGet, forkTwin(forkAuthTasks), nil, sess, nil); w.Code != http.StatusOK {
		t.Fatalf("signed-in page: %d", w.Code)
	}
}

func TestForkAuthLogin(t *testing.T) {
	c := forkAuthRig(t)
	w := forkAuthLogin(c, strings.ToUpper(forkAuthName), forkAuthPass, "")
	ck := forkAuthCookie(t, w)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != forkAuthTasks || ck.Path != forkRootPath || !ck.HttpOnly ||
		ck.SameSite != http.SameSiteStrictMode || ck.MaxAge != int(consoleSessionTTL/time.Second) {
		t.Fatalf("sign-in: %d %q %+v", w.Code, w.Header().Get("Location"), ck)
	}
	_ = forkUsersUpdate(ConsoleDir(c.r.Env), func(u *[]forkUser) bool {
		*u = append(*u, forkUser{Name: "bob", Role: ForkRoleAdmin, Pass: (*u)[0].Pass, Disabled: true})
		return true
	})
	for _, try := range [][2]string{{forkAuthName, forkAuthWrong}, {"nobody", forkAuthPass}, {"bob", forkAuthPass}} {
		w := forkAuthLogin(c, try[0], try[1], "")
		if w.Code != http.StatusUnauthorized || strings.TrimSpace(w.Body.String()) != forkWrongLogin || len(w.Result().Cookies()) != 0 {
			t.Fatalf("%v: %d %q", try, w.Code, w.Body.String())
		}
	}
}

func TestForkAuthRemember(t *testing.T) {
	c := forkAuthRig(t)
	ck := forkAuthCookie(t, forkAuthLogin(c, forkAuthName, forkAuthPass, forkRememberOn))
	if ck.MaxAge != int(forkRememberTTL/time.Second) {
		t.Fatalf("Max-Age %d, want %d", ck.MaxAge, int(forkRememberTTL/time.Second))
	}
	if u, ok := forkSessionUser(ConsoleDir(c.r.Env), ck.Value, time.Now()); !ok || !u.Remembered {
		t.Fatalf("stored session: ok %v %+v", ok, u)
	}
}

func TestForkAuthEnvelopeAndAudit(t *testing.T) {
	c := forkAuthRig(t)
	sess := forkAuthCookie(t, forkAuthLogin(c, forkAuthName, forkAuthPass, "")).Value
	var env struct{ User *forkEnvUser }
	if err := json.Unmarshal(c.do(http.MethodGet, forkTwin(forkAuthTasks), nil, sess, nil).Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.User == nil || env.User.Name != forkAuthName || env.User.Role != ForkRoleSuper || env.User.Remembered {
		t.Fatalf("envelope user %+v", env.User)
	}
	if w := c.post(forkSettingsPath, forkSetForm(sess, TsrWebURLKey, "https://tsr.example.com"), sess); w.Code != http.StatusSeeOther {
		t.Fatalf("change: %d %s", w.Code, w.Body.String())
	}
	if ch := c.changes(); len(ch) != 1 || ch[0][forkEvBy] != forkAuthName {
		t.Fatalf("console.change %v", ch)
	}
}

func TestForkAuthDisabledUserSignedOut(t *testing.T) {
	c := forkAuthRig(t)
	sess := forkAuthCookie(t, forkAuthLogin(c, forkAuthName, forkAuthPass, "")).Value
	_ = forkUsersUpdate(ConsoleDir(c.r.Env), func(u *[]forkUser) bool { (*u)[0].Disabled = true; return true })
	if w := c.do(http.MethodGet, forkTwin(forkAuthTasks), nil, sess, nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("a disabled user's session: %d", w.Code)
	}
}

func TestForkAuthSignInNeedsSuper(t *testing.T) {
	e := Env{Home: t.TempDir()}
	if err := ForkSignInAllowed(e, forkSignInKey, forkOn); err == nil || err.Error() != forkNoSuper {
		t.Fatalf("no super admin: %v", err)
	}
	if err := ForkUserAdd(e, forkAuthName, ForkRoleSuper, forkAuthPass, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := ForkSignInAllowed(e, forkSignInKey, forkOn); err != nil {
		t.Fatalf("with a super admin: %v", err)
	}
}
