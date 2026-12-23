package hm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	forkTestPass  = "correct horse 1"
	forkTestOther = "wrong horse 22"
	forkTestName  = "Ann@Example.com"
	forkTestNorm  = "ann@example.com"
)

func TestForkAuthStoreHash(t *testing.T) {
	h, err := forkHashPassword(forkTestPass)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, ForkHashScheme+forkHashSep+"600000"+forkHashSep) {
		t.Fatalf("hash %q", h)
	}
	if !forkCheckPassword(h, forkTestPass) {
		t.Fatal("right password refused")
	}
	if forkCheckPassword(h, forkTestOther) {
		t.Fatal("wrong password accepted")
	}
	for _, bad := range []string{"", forkTestPass, "md5$1$a$b", ForkHashScheme + "$x$AAAA$AAAA", ForkHashScheme + "$600000$!!$AAAA", strings.TrimSuffix(h, h[strings.LastIndex(h, forkHashSep):])} {
		if forkCheckPassword(bad, forkTestPass) {
			t.Fatalf("malformed %q accepted", bad)
		}
	}
}

func TestForkAuthStoreUsers(t *testing.T) {
	e := Env{Home: t.TempDir()}
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name, role, pw string
		want           error
	}{
		{"ab", ForkRoleAdmin, forkTestPass, ErrForkUserName},
		{"bad name", ForkRoleAdmin, forkTestPass, ErrForkUserName},
		{forkTestName, "root", forkTestPass, ErrForkUserRole},
		{forkTestName, ForkRoleAdmin, "short", ErrForkUserPass},
	} {
		if err := ForkUserAdd(e, c.name, c.role, c.pw, now); err != c.want {
			t.Fatalf("%+v: %v", c, err)
		}
	}
	if users, _ := ForkUserList(e, now); len(users) != 0 {
		t.Fatalf("a refused add wrote %v", users)
	}
	if err := ForkUserAdd(e, forkTestName, ForkRoleSuper, forkTestPass, now); err != nil {
		t.Fatal(err)
	}
	if err := ForkUserAdd(e, forkTestNorm, ForkRoleAdmin, forkTestPass, now); err != ErrForkUserTaken {
		t.Fatalf("duplicate: %v", err)
	}
	if !forkHasSuper(ConsoleDir(e)) {
		t.Fatal("no super admin found")
	}
	users, err := ForkUserList(e, now)
	if err != nil || len(users) != 1 || users[0].Name != forkTestNorm || users[0].Role != ForkRoleSuper {
		t.Fatalf("list %v %v", users, err)
	}
	if err := ForkUserSetPassword(e, forkTestNorm, forkTestOther); err != nil {
		t.Fatal(err)
	}
	if err := ForkUserSetPassword(e, "nobody", forkTestOther); err != ErrForkUserNone {
		t.Fatalf("unknown user: %v", err)
	}
	p := filepath.Join(ConsoleDir(e), ForkUsersFile)
	st, err := os.Stat(p)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("file mode %v %v", st, err)
	}
	if d, _ := os.Stat(ConsoleDir(e)); d.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode %v", d.Mode())
	}
	b, _ := os.ReadFile(p)
	if strings.Contains(string(b), forkTestPass) || strings.Contains(string(b), forkTestOther) || !strings.Contains(string(b), ForkHashScheme+forkHashSep) {
		t.Fatalf("users.json holds a clear password or no hash: %s", b)
	}
	var stored []forkUser
	_ = forkUsersUpdate(ConsoleDir(e), func(u *[]forkUser) bool { stored = *u; return false })
	if !forkCheckPassword(stored[0].Pass, forkTestOther) {
		t.Fatal("passwd did not set the new password")
	}
}
