package hm

// HM-178: the console's users (story HM-177). They live in users.json next to the sign-in sessions under ConsoleDir,
// never in factory.db (ADR 0010: backups, standby copies and the agents' DB access would reach them). Only a slow
// one-way hash of a password is kept.

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	ForkUsersFile = "users.json"
	ForkRoleAdmin = "admin"
	ForkRoleSuper = "super_admin"

	ForkPassMin       = 10
	ForkPassMax       = 128
	ForkHashScheme    = "pbkdf2-sha256"
	ForkHashIter      = 600000
	forkHashSaltBytes = 16
	forkHashKeyBytes  = 32
	forkHashSep       = "$"
	forkHashParts     = 4
)

var forkUserName = regexp.MustCompile(`^[a-z0-9._@-]{3,64}$`)

var (
	ErrForkUserName  = errors.New("name: 3 to 64 of a-z 0-9 . _ @ -")
	ErrForkUserRole  = errors.New("role: " + ForkRoleAdmin + " or " + ForkRoleSuper)
	ErrForkUserPass  = errors.New("password: " + strconv.Itoa(ForkPassMin) + " to " + strconv.Itoa(ForkPassMax) + " characters")
	ErrForkUserTaken = errors.New("name: already taken")
	ErrForkUserNone  = errors.New("no such user")
)

type forkUser struct {
	Name        string    `json:"name"`
	Role        string    `json:"role"`
	Pass        string    `json:"pass"`
	Disabled    bool      `json:"disabled"`
	Created     time.Time `json:"created"`
	Fails       int       `json:"fails"`
	LockedUntil time.Time `json:"locked_until"`
}

// forkUserInfo is a user as the CLI and the pages show it: never the hash.
type forkUserInfo struct {
	Name     string    `json:"name"`
	Role     string    `json:"role"`
	Disabled bool      `json:"disabled"`
	Created  time.Time `json:"created"`
	Locked   bool      `json:"locked"`
}

// forkUsersUpdate runs fn on users.json under an exclusive lock (the same handling as consoleUpdate's sessions.json)
// and writes the list back when fn says so. A damaged file reads as no users: it lets nobody in.
func forkUsersUpdate(dir string, fn func(users *[]forkUser) bool) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	_ = os.Chmod(dir, 0o700)
	f, err := os.OpenFile(filepath.Join(dir, ForkUsersFile), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_ = f.Chmod(0o600)
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	var users []forkUser
	if len(strings.TrimSpace(string(b))) > 0 {
		if err := json.Unmarshal(b, &users); err != nil {
			users = nil
		}
	}
	if !fn(&users) {
		return nil
	}
	out, err := json.Marshal(users)
	if err != nil {
		return err
	}
	if err := f.Truncate(0); err != nil {
		return err
	}
	_, err = f.WriteAt(out, 0)
	return err
}

// forkHashPassword is pbkdf2-sha256$ITER$SALT$KEY (base64 without padding).
func forkHashPassword(pw string) (string, error) {
	salt := make([]byte, forkHashSaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, pw, salt, ForkHashIter, forkHashKeyBytes)
	if err != nil {
		return "", err
	}
	enc := base64.RawStdEncoding
	return strings.Join([]string{ForkHashScheme, strconv.Itoa(ForkHashIter), enc.EncodeToString(salt), enc.EncodeToString(key)}, forkHashSep), nil
}

// forkCheckPassword compares pw with a stored hash in constant time; any malformed value is a refusal.
func forkCheckPassword(stored, pw string) bool {
	p := strings.Split(stored, forkHashSep)
	if len(p) != forkHashParts || p[0] != ForkHashScheme {
		return false
	}
	iter, err := strconv.Atoi(p[1])
	if err != nil || iter < 1 || iter > ForkHashIter*10 {
		return false
	}
	enc := base64.RawStdEncoding
	salt, err1 := enc.DecodeString(p[2])
	want, err2 := enc.DecodeString(p[3])
	if err1 != nil || err2 != nil || len(salt) == 0 || len(want) == 0 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, pw, salt, iter, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

func forkNormName(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func forkPassOK(pw string) bool {
	n := len([]rune(pw))
	return n >= ForkPassMin && n <= ForkPassMax
}

func forkRoleOK(role string) bool { return role == ForkRoleAdmin || role == ForkRoleSuper }

func forkFindUser(users []forkUser, name string) int {
	for i, u := range users {
		if u.Name == name {
			return i
		}
	}
	return -1
}

// ForkUserAdd adds a user with a hashed password; nothing is written on a refusal.
func ForkUserAdd(e Env, name, role, pw string, now time.Time) error {
	name = forkNormName(name)
	switch {
	case !forkUserName.MatchString(name):
		return ErrForkUserName
	case !forkRoleOK(role):
		return ErrForkUserRole
	case !forkPassOK(pw):
		return ErrForkUserPass
	}
	hash, err := forkHashPassword(pw)
	if err != nil {
		return err
	}
	var refused error
	err = forkUsersUpdate(ConsoleDir(e), func(users *[]forkUser) bool {
		if forkFindUser(*users, name) >= 0 {
			refused = ErrForkUserTaken
			return false
		}
		*users = append(*users, forkUser{Name: name, Role: role, Pass: hash, Created: now.UTC()})
		return true
	})
	if err != nil {
		return err
	}
	return refused
}

// ForkUserSetPassword sets a new password and clears the wrong-password count and the lock.
func ForkUserSetPassword(e Env, name, pw string) error {
	name = forkNormName(name)
	if !forkPassOK(pw) {
		return ErrForkUserPass
	}
	hash, err := forkHashPassword(pw)
	if err != nil {
		return err
	}
	var refused error
	err = forkUsersUpdate(ConsoleDir(e), func(users *[]forkUser) bool {
		i := forkFindUser(*users, name)
		if i < 0 {
			refused = ErrForkUserNone
			return false
		}
		u := &(*users)[i]
		u.Pass, u.Fails, u.LockedUntil = hash, 0, time.Time{}
		return true
	})
	if err != nil {
		return err
	}
	return refused
}

// ForkUserList lists the users by name, without their hashes.
func ForkUserList(e Env, now time.Time) ([]forkUserInfo, error) {
	var out []forkUserInfo
	err := forkUsersUpdate(ConsoleDir(e), func(users *[]forkUser) bool {
		for _, u := range *users {
			out = append(out, forkUserInfo{Name: u.Name, Role: u.Role, Disabled: u.Disabled, Created: u.Created, Locked: now.Before(u.LockedUntil)})
		}
		return false
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, err
}

// forkHasSuper says whether an enabled super admin exists (sign-in may only be switched on then).
func forkHasSuper(dir string) bool {
	found := false
	_ = forkUsersUpdate(dir, func(users *[]forkUser) bool {
		for _, u := range *users {
			found = found || (u.Role == ForkRoleSuper && !u.Disabled)
		}
		return false
	})
	return found
}
