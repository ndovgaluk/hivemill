package hm

// HM-180: lockout per user, rate limits per address and the machine readers of the sign-in gate (story HM-177,
// contract items 7 and 8). All of it runs only behind forkAuthGate, so only when users are on.

import (
	"crypto/subtle"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	forkMaxFails      = 5
	forkLockFor       = 15 * time.Minute
	forkLoginPerMin   = 10
	forkAnonPerMin    = 120
	forkRateWindow    = time.Minute
	forkRateCap       = 10000
	forkReaderSecret  = "obs_reader_token"
	forkReaderUse     = "console sign-in: other machines read the status API with it (Authorization: Bearer), and this console's hub sends it to its peers"
	ForkObsTokenEnv   = "HIVEMILL_OBS_TOKEN" // read by the herdr dashboard (data.js)
	forkObsPrefix     = "/api/obs/"
	forkPortfolioPath = "/api/portfolio"
	forkBearer        = "Bearer "
	forkHdrAuth       = "Authorization"
	forkHdrXFF        = "X-Forwarded-For"
	forkHdrRetry      = "Retry-After"
	forkTooMany       = "Too many requests."
	forkTooManyTries  = "Too many tries. Wait %d minutes."
	forkEvLoginFailed = "console.login_failed"
	forkEvLocked      = "console.locked"
	forkEvUser        = "user"
	forkEvWhy         = "why"
	forkWhyPassword   = "password"
	forkWhyUnknown    = "unknown"
	forkWhyDisabled   = "disabled"
	forkWhyLocked     = "locked"
	forkEvNameMax     = 64
	forkRateLogin     = "login|"
	forkRateAnon      = "anon|"
)

type forkWindow struct {
	start time.Time
	n     int
}

// forkLimiter is a fixed-window counter per key, in memory (lost on restart: out of scope).
type forkLimiter struct {
	mu sync.Mutex
	m  map[string]*forkWindow
}

// forkLimiters holds one limiter per console dir, so two servers (or two tests) never share counts.
var forkLimiters sync.Map

func forkLimiterOf(dir string) *forkLimiter {
	l, _ := forkLimiters.LoadOrStore(dir, &forkLimiter{m: map[string]*forkWindow{}})
	return l.(*forkLimiter)
}

// allow counts one request of key; false with the wait when the window is full or no room is left for a new key.
func (l *forkLimiter) allow(key string, limit int, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	w := l.m[key]
	if w == nil || now.Sub(w.start) >= forkRateWindow {
		if w == nil && len(l.m) >= forkRateCap {
			for k, v := range l.m {
				if now.Sub(v.start) >= forkRateWindow {
					delete(l.m, k)
				}
			}
			if len(l.m) >= forkRateCap {
				return false, forkRateWindow
			}
		}
		w = &forkWindow{start: now}
		l.m[key] = w
	}
	if w.n >= limit {
		return false, forkRateWindow - now.Sub(w.start)
	}
	w.n++
	return true, 0
}

// forkTooManyAnswer is the 429 of the rate limits: text for a browser, JSON otherwise.
func forkTooManyAnswer(w http.ResponseWriter, req *http.Request, wait time.Duration) {
	w.Header().Set(forkHdrRetry, strconv.Itoa(forkRetrySecs(wait)))
	if strings.Contains(req.Header.Get("Accept"), forkAcceptHTML) {
		http.Error(w, forkTooMany, http.StatusTooManyRequests)
		return
	}
	w.Header().Set("Content-Type", forkJSONHeader)
	w.WriteHeader(http.StatusTooManyRequests)
	_, _ = fmt.Fprintf(w, `{"error":%q}`, forkTooMany)
}

func forkRetrySecs(d time.Duration) int { return max(1, int(math.Ceil(d.Seconds()))) }

// forkMachineReader: a GET of the status API from a program on this machine, or with the reader token.
func (s *obsServer) forkMachineReader(req *http.Request) bool {
	p := req.URL.Path
	if (req.Method != http.MethodGet && req.Method != http.MethodHead) || !(strings.HasPrefix(p, forkObsPrefix) || p == forkPortfolioPath) {
		return false
	}
	if loopbackHost(req.RemoteAddr) && req.Header.Get(forkHdrXFF) == "" {
		return true
	}
	tok, _ := s.r.Env.SecretGet(forkReaderSecret)
	got, has := strings.CutPrefix(req.Header.Get(forkHdrAuth), forkBearer)
	return tok != "" && has && subtle.ConstantTimeCompare([]byte(got), []byte(tok)) == 1
}

// forkLoginFailed writes console.login_failed: the name tried (cut), the address, why; never the password.
func (s *obsServer) forkLoginFailed(req *http.Request, name, why string) {
	if r := []rune(name); len(r) > forkEvNameMax {
		name = string(r[:forkEvNameMax])
	}
	_ = s.r.Log.Emit(forkEvLoginFailed, nil, Event{Data: map[string]any{forkEvUser: name, forkEvIP: clientIP(req), forkEvWhy: why}})
}

// forkCountFail records a wrong password of user; true when it locked the user.
func forkCountFail(dir, user string, now time.Time) bool {
	locked := false
	_ = forkUsersUpdate(dir, func(users *[]forkUser) bool {
		i := forkFindUser(*users, user)
		if i < 0 {
			return false
		}
		u := &(*users)[i]
		if u.Fails++; u.Fails >= forkMaxFails {
			u.Fails, u.LockedUntil, locked = 0, now.Add(forkLockFor), true
		}
		return true
	})
	return locked
}

// forkClearFails resets a user's count after a right password.
func forkClearFails(dir, user string) {
	_ = forkUsersUpdate(dir, func(users *[]forkUser) bool {
		i := forkFindUser(*users, user)
		if i < 0 || (*users)[i].Fails == 0 {
			return false
		}
		(*users)[i].Fails = 0
		return true
	})
}

// forkLockedAnswer is the 429 of a locked user.
func forkLockedAnswer(w http.ResponseWriter, left time.Duration) {
	w.Header().Set(forkHdrRetry, strconv.Itoa(forkRetrySecs(left)))
	http.Error(w, fmt.Sprintf(forkTooManyTries, int(math.Ceil(left.Minutes()))), http.StatusTooManyRequests)
}

// forkReaderAuth adds the reader token to a hub fetch when it is set.
// shortcut: only the console's own hub sends it; `hivemill peers` and the hub-only server do not (out of HM-180).
func forkReaderAuth(req *http.Request, token string) {
	if token != "" {
		req.Header.Set(forkHdrAuth, forkBearer+token)
	}
}
