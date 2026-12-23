package hm

// HM-181: the users page (super admin only) and a user's own account (story HM-177, contract items 4, 11, 14).
// The page answers JSON for the React console; a browser without the shell gets one plain line.

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	forkUsersPath   = "/settings/users"
	forkUsersTab    = "users"
	forkUsersLabel  = "Users"
	forkUsersTitle  = "Settings: users"
	forkAccountPath = "/settings/account"
	forkUsersPlain  = "Users: open this page in a browser.\n"
	forkAccountBack = "/settings/limits"

	forkFieldOp       = "op"
	forkFieldName     = "name"
	forkFieldRole     = "role"
	forkFieldPassword = "password"
	forkFieldCurrent  = "current"

	forkOpAdd      = "add"
	forkOpRole     = "role"
	forkOpDisable  = "disable"
	forkOpEnable   = "enable"
	forkOpPassword = "password"
	forkOpDelete   = "delete"
	forkOpForget   = "forget"

	forkRoleAdminLabel = "Admin"
	forkRoleSuperLabel = "Super admin"

	forkUsersOnlySuper = "only a super admin manages users"
	forkUsersLastSuper = "the last super admin stays"
	forkUsersNotSelf   = "not on yourself"
	forkUsersFirst     = "the first user must be a super admin"
	forkUsersBadOp     = "unknown op"
	forkAccountLink    = "the owner link has no password"
	forkAccountWrong   = "Current password is wrong."
	forkAccountSignIn  = "sign in first"
	forkDeleteVerb     = "Delete user %s"
	forkDeleteWhat     = "%s can no longer sign in, and every session of that user ends. This cannot be undone."
	forkUserWhat       = "user %s %s"

	// forkFlashHeader carries a POST's flash sentence to forkPostFlashOf, which drops it from the JSON answer.
	forkFlashHeader = "X-Hm-Fork-Flash"
)

// forkUsersFlash: the flash sentence of each op, by op.
var forkUsersFlash = map[string]string{
	forkOpAdd: "Added %s.", forkOpRole: "Role of %s changed.", forkOpDisable: "%s disabled.", forkOpEnable: "%s enabled.",
	forkOpPassword: "Password of %s set.", forkOpDelete: "%s deleted.",
}

const (
	forkAccountPassFlash   = "Password changed."
	forkAccountForgetFlash = "This browser no longer stays signed in."
)

type forkUsersRow struct {
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Disabled  bool      `json:"disabled"`
	Locked    bool      `json:"locked"`
	Created   time.Time `json:"created"`
	Self      bool      `json:"self"`
	LastSuper bool      `json:"last_super"`
}

type forkUsersRole struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// forkUsersPage is the model of /settings/users (consoleView.Users).
type forkUsersPage struct {
	Rows  []forkUsersRow  `json:"rows"`
	Roles []forkUsersRole `json:"roles"`
	Rules []string        `json:"rules"`
}

// forkMeOf is the request's signed-in console user for the users and account pages; nil when open or signed out.
// Unlike forkUserOf it also answers while users.json is still empty (the owner's link session adds the first user).
func (s *obsServer) forkMeOf(req *http.Request) *forkEnvUser {
	dir := s.consoleDir()
	if forkOpen(dir) {
		return nil
	}
	u, ok := forkSessionUser(dir, sessionOf(req), s.now())
	if !ok {
		return nil
	}
	return &u
}

func forkIsSuper(me *forkEnvUser) bool { return me != nil && me.Role == ForkRoleSuper }

func forkEnabledSupers(users []forkUser) int {
	n := 0
	for _, u := range users {
		if u.Role == ForkRoleSuper && !u.Disabled {
			n++
		}
	}
	return n
}

func forkIsLastSuper(users []forkUser, i int) bool {
	u := users[i]
	return u.Role == ForkRoleSuper && !u.Disabled && forkEnabledSupers(users) == 1
}

func (s *obsServer) forkUsersPageOf(me *forkEnvUser) *forkUsersPage {
	pg := &forkUsersPage{Rows: []forkUsersRow{}, Roles: []forkUsersRole{{ForkRoleAdmin, forkRoleAdminLabel}, {ForkRoleSuper, forkRoleSuperLabel}},
		Rules: []string{ErrForkUserName.Error(), ErrForkUserPass.Error()}}
	now := s.now()
	_ = forkUsersUpdate(s.consoleDir(), func(users *[]forkUser) bool {
		for i, u := range *users {
			pg.Rows = append(pg.Rows, forkUsersRow{Name: u.Name, Role: u.Role, Disabled: u.Disabled, Locked: now.Before(u.LockedUntil),
				Created: u.Created, Self: !me.Link && u.Name == me.Name, LastSuper: forkIsLastSuper(*users, i)})
		}
		return false
	})
	return pg
}

// forkUsersGet answers GET /settings/users (from forkSettingsGet); false: another path.
func (s *obsServer) forkUsersGet(w http.ResponseWriter, req *http.Request, cv *consoleView) bool {
	if req.URL.Path != forkUsersPath {
		return false
	}
	if forkOpen(s.consoleDir()) {
		http.NotFound(w, req)
		return true
	}
	if !forkIsSuper(cv.Me) {
		http.Error(w, forkUsersOnlySuper, http.StatusForbidden)
		return true
	}
	s.forkUsersRender(w, req, cv)
	return true
}

func (s *obsServer) forkUsersRender(w http.ResponseWriter, req *http.Request, cv *consoleView) {
	cv.Tab, cv.Users = forkUsersTab, s.forkUsersPageOf(cv.Me)
	p := s.consoleShell(w, req, forkUsersTitle, cv)
	if forkPageJSON(w, req, p, http.StatusOK) {
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(forkUsersPlain)))
	_, _ = w.Write([]byte(forkUsersPlain))
}

// forkUsersPost answers POST /settings/users and /settings/account (from forkSettingsPost, after upstream's origin,
// session and form-token checks); false: another path.
func (s *obsServer) forkUsersPost(w http.ResponseWriter, req *http.Request, sess string) bool {
	switch req.URL.Path {
	case forkUsersPath:
		s.forkUsersChange(w, req, sess)
	case forkAccountPath:
		s.forkAccountChange(w, req, sess)
	default:
		return false
	}
	return true
}

func (s *obsServer) forkUsersChange(w http.ResponseWriter, req *http.Request, sess string) {
	dir := s.consoleDir()
	me := s.forkMeOf(req)
	if forkOpen(dir) {
		http.NotFound(w, req)
		return
	}
	if !forkIsSuper(me) {
		http.Error(w, forkUsersOnlySuper, http.StatusForbidden)
		return
	}
	op := req.PostForm.Get(forkFieldOp)
	name := forkNormName(req.PostForm.Get(forkFieldName))
	if _, ok := forkUsersFlash[op]; !ok {
		http.Error(w, forkUsersBadOp, http.StatusBadRequest)
		return
	}
	self := !me.Link && name == me.Name
	if op == forkOpDelete && req.PostForm.Get(forkFieldConfirm) != forkFieldYes && !self {
		cv := &consoleView{Signed: true, CSRF: csrfToken(sess), Me: me, Navigation: settingsNavigationFrom(req.URL.Query()),
			Confirm: &setConfirm{Action: forkUsersPath, Verb: fmt.Sprintf(forkDeleteVerb, name), What: fmt.Sprintf(forkDeleteWhat, name),
				Back: forkUsersPath, Fields: [][2]string{{forkFieldOp, forkOpDelete}, {forkFieldName, name}}}}
		s.forkUsersRender(w, req, cv)
		return
	}
	old, err := s.forkUsersApply(op, name, self, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if op != forkOpAdd && op != forkOpEnable {
		forkEndSessions(dir, name, "")
	}
	what := fmt.Sprintf(forkUserWhat, name, op)
	if op == forkOpRole {
		s.consoleAudit(req, what, old, req.PostForm.Get(forkFieldRole))
	} else {
		s.consoleAudit(req, what, "", "")
	}
	w.Header().Set(forkFlashHeader, fmt.Sprintf(forkUsersFlash[op], name))
	settingsRedirect(w, req, forkUsersPath)
}

// forkUsersApply runs one op on users.json under its lock; old is the role before a role change.
func (s *obsServer) forkUsersApply(op, name string, self bool, req *http.Request) (old string, err error) {
	dir, role, pw := s.consoleDir(), req.PostForm.Get(forkFieldRole), req.PostForm.Get(forkFieldPassword)
	switch op {
	case forkOpAdd:
		first := true
		_ = forkUsersUpdate(dir, func(users *[]forkUser) bool { first = len(*users) == 0; return false })
		if first && role != ForkRoleSuper { // users.json never holds users without a super admin
			return "", fmt.Errorf("%s", forkUsersFirst)
		}
		return "", ForkUserAdd(s.r.Env, name, role, pw, s.now())
	case forkOpPassword:
		if err := forkUserExists(dir, name); err != nil {
			return "", err
		}
		return "", ForkUserSetPassword(s.r.Env, name, pw)
	}
	if (op == forkOpDelete || op == forkOpDisable) && self {
		return "", fmt.Errorf("%s", forkUsersNotSelf)
	}
	if op == forkOpRole && !forkRoleOK(role) {
		return "", ErrForkUserRole
	}
	var refused error
	err = forkUsersUpdate(dir, func(users *[]forkUser) bool {
		i := forkFindUser(*users, name)
		if i < 0 {
			refused = ErrForkUserNone
			return false
		}
		u := &(*users)[i]
		old = u.Role
		last := forkIsLastSuper(*users, i)
		switch {
		case last && (op == forkOpDelete || op == forkOpDisable || (op == forkOpRole && role != ForkRoleSuper)):
			refused = fmt.Errorf("%s", forkUsersLastSuper)
			return false
		case op == forkOpRole:
			u.Role = role
		case op == forkOpDisable:
			u.Disabled = true
		case op == forkOpEnable:
			u.Disabled = false
		case op == forkOpDelete:
			*users = slices.Delete(*users, i, i+1)
		}
		return true
	})
	if err == nil {
		err = refused
	}
	return old, err
}

func forkUserExists(dir, name string) error {
	found := false
	_ = forkUsersUpdate(dir, func(users *[]forkUser) bool { found = forkFindUser(*users, name) >= 0; return false })
	if !found {
		return ErrForkUserNone
	}
	return nil
}

// forkEndSessions removes every session of user except the one whose hash is keep.
func forkEndSessions(dir, user, keep string) {
	_ = consoleUpdate(dir, func(st *consoleState) bool {
		st.Sessions = slices.DeleteFunc(st.Sessions, func(t consoleToken) bool { return t.User == user && t.Hash != keep })
		return true
	})
}

// forkAccountChange answers POST /settings/account: op password (current, password) or forget.
func (s *obsServer) forkAccountChange(w http.ResponseWriter, req *http.Request, sess string) {
	dir, now := s.consoleDir(), s.now()
	tok := forkSessionTok(dir, sess, now)
	switch {
	case forkOpen(dir) || tok == nil:
		http.Error(w, forkAccountSignIn, http.StatusUnauthorized)
		return
	case tok.User == "":
		http.Error(w, forkAccountLink, http.StatusUnprocessableEntity)
		return
	}
	user, cur := tok.User, tokenHash(sess)
	flash := ""
	switch req.PostForm.Get(forkFieldOp) {
	case forkOpPassword:
		stored := ""
		_ = forkUsersUpdate(dir, func(users *[]forkUser) bool {
			if i := forkFindUser(*users, user); i >= 0 {
				stored = (*users)[i].Pass
			}
			return false
		})
		if stored == "" || !forkCheckPassword(stored, req.PostForm.Get(forkFieldCurrent)) {
			http.Error(w, forkAccountWrong, http.StatusUnprocessableEntity)
			return
		}
		if err := ForkUserSetPassword(s.r.Env, user, req.PostForm.Get(forkFieldPassword)); err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		forkEndSessions(dir, user, cur)
		s.consoleAudit(req, fmt.Sprintf(forkUserWhat, user, forkOpPassword), "", "")
		flash = forkAccountPassFlash
	case forkOpForget:
		_ = consoleUpdate(dir, func(st *consoleState) bool {
			st.Sessions = slices.DeleteFunc(st.Sessions, func(t consoleToken) bool { return t.User == user && t.Remember && t.Hash != cur })
			for i := range st.Sessions {
				if st.Sessions[i].Hash == cur {
					st.Sessions[i].Remember, st.Sessions[i].Expires = false, now.Add(consoleSessionTTL)
				}
			}
			return true
		})
		setSessionCookies(w, req, sess, int(consoleSessionTTL/time.Second))
		flash = forkAccountForgetFlash
	default:
		http.Error(w, forkUsersBadOp, http.StatusBadRequest)
		return
	}
	back := forkAccountBack
	if b := strings.TrimSpace(req.PostForm.Get(forkFieldBack)); b != "" {
		back = safeBack(b)
	}
	w.Header().Set(forkFlashHeader, flash)
	http.Redirect(w, req, back, http.StatusSeeOther)
}
