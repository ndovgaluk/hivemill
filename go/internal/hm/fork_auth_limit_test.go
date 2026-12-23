package hm

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// HM-180: lockout, the login rate limit and the machine readers, through the real handler.

const (
	forkLimLoopback = "127.0.0.1:40000"
	forkLimOther    = "192.0.2.99:40000"
	forkLimSummary  = "/api/obs/v1/summary"
	forkLimToken    = "reader-token-123456"
)

func forkLimClock(c *consoleRig) *time.Time {
	at := time.Now()
	c.h.(*obsServer).now = func() time.Time { return at }
	return &at
}

// doFrom is do from another peer address; a POST is same-origin.
func (c *consoleRig) doFrom(addr, method, target string, form url.Values, hdr map[string]string) *httptest.ResponseRecorder {
	c.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req := httptest.NewRequest(method, target, body)
	req.Host, req.RemoteAddr = "127.0.0.1:7461", addr
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", consoleOrigin)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	return w
}

func TestForkAuthLockout(t *testing.T) {
	c := forkAuthRig(t)
	at := forkLimClock(c)
	for i := 1; i <= forkMaxFails; i++ {
		if w := forkAuthLogin(c, forkAuthName, forkAuthWrong, ""); w.Code != http.StatusUnauthorized {
			t.Fatalf("wrong try %d: %d", i, w.Code)
		}
	}
	w := forkAuthLogin(c, forkAuthName, forkAuthPass, "")
	if w.Code != http.StatusTooManyRequests || w.Header().Get(forkHdrRetry) == "" || len(w.Result().Cookies()) != 0 {
		t.Fatalf("locked, right password: %d %q", w.Code, w.Body.String())
	}
	*at = at.Add(forkLockFor)
	if w := forkAuthLogin(c, forkAuthName, forkAuthPass, ""); w.Code != http.StatusSeeOther {
		t.Fatalf("after the lock: %d %s", w.Code, w.Body.String())
	}
	var whys []string
	evs, _ := c.r.Log.Read()
	for _, e := range evs {
		if e.Event == forkEvLoginFailed {
			whys = append(whys, e.Data[forkEvWhy].(string))
			for _, v := range e.Data {
				if s, _ := v.(string); strings.Contains(s, forkAuthWrong) {
					t.Fatalf("password in the event: %v", e.Data)
				}
			}
			if e.Data[forkEvUser] != forkAuthName || e.Data[forkEvIP] == nil {
				t.Fatalf("event %v", e.Data)
			}
		}
	}
	if len(whys) != forkMaxFails+1 || whys[0] != forkWhyPassword || whys[forkMaxFails] != forkWhyLocked {
		t.Fatalf("login_failed whys %v", whys)
	}
}

func TestForkAuthLoginRateLimit(t *testing.T) {
	c := forkAuthRig(t)
	forkLimClock(c)
	for i := 1; i <= forkLoginPerMin; i++ {
		if w := forkAuthLogin(c, "nobody", forkAuthWrong, ""); w.Code != http.StatusUnauthorized {
			t.Fatalf("try %d: %d", i, w.Code)
		}
	}
	w := forkAuthLogin(c, "nobody", forkAuthWrong, "")
	if w.Code != http.StatusTooManyRequests || w.Header().Get(forkHdrRetry) == "" {
		t.Fatalf("over the limit: %d", w.Code)
	}
	w = c.doFrom(forkLimOther, http.MethodPost, forkLoginPath, url.Values{forkFieldUser: {forkAuthName}, forkFieldPass: {forkAuthPass}}, nil)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("another address: %d %s", w.Code, w.Body.String())
	}
}

func TestForkAuthMachineReaders(t *testing.T) {
	c := forkAuthRig(t)
	if err := SetSecret(c.r.Env, forkReaderSecret, forkLimToken, time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, addr, path string
		hdr              map[string]string
		want             int
	}{
		{"loopback", forkLimLoopback, forkLimSummary, nil, http.StatusOK},
		{"loopback forwarded", forkLimLoopback, forkLimSummary, map[string]string{forkHdrXFF: "192.0.2.5"}, http.StatusUnauthorized},
		{"other machine", forkLimOther, forkLimSummary, nil, http.StatusUnauthorized},
		{"token", forkLimOther, forkLimSummary, map[string]string{forkHdrAuth: forkBearer + forkLimToken}, http.StatusOK},
		{"wrong token", forkLimOther, forkLimSummary, map[string]string{forkHdrAuth: forkBearer + "nope"}, http.StatusUnauthorized},
		{"not a reader path", forkLimLoopback, forkTwin(forkAuthTasks), nil, http.StatusUnauthorized},
	} {
		if w := c.doFrom(tc.addr, http.MethodGet, tc.path, nil, tc.hdr); w.Code != tc.want {
			t.Errorf("%s: %d, want %d", tc.name, w.Code, tc.want)
		}
	}
}
