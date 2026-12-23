package main

// HM-178: `hivemill console user add|passwd|list`, the owner's commands for the console's users (story HM-177).

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"factory/go/internal/hm"
)

const (
	forkConsoleUserWord = "user"
	forkUserAdd         = "add"
	forkUserPasswd      = "passwd"
	forkUserList        = "list"
	forkRoleFlag        = "--role"
	forkUserUsage       = "usage: hivemill console user add NAME [--role " + hm.ForkRoleAdmin + "|" + hm.ForkRoleSuper + "] | console user passwd NAME | console user list"
	forkPassPrompt      = "Password: "
	forkPassAgain       = "Again: "
	forkConsoleOwner    = "owner"
)

var errForkPassMismatch = errors.New("the two passwords differ")

// forkConsoleUser is `hivemill console user ...`; the password comes from stdin (no echo on a terminal).
func forkConsoleUser(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	env := hm.LoadEnv()
	if env.Actor != "" && env.Actor != forkConsoleOwner {
		fmt.Fprintf(stderr, "hivemill: console is for the owner, not %s\n", env.Actor)
		return 3
	}
	usage := func() int { fmt.Fprintln(stderr, forkUserUsage); return 2 }
	fail := func(err error) int { fmt.Fprintln(stderr, "hivemill: console user:", err); return 1 }
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case forkUserList:
		if len(args) != 1 {
			return usage()
		}
		users, err := hm.ForkUserList(env, time.Now())
		if err != nil {
			return fail(err)
		}
		for _, u := range users {
			line := []string{u.Name, u.Role}
			if u.Disabled {
				line = append(line, "disabled")
			}
			if u.Locked {
				line = append(line, "locked")
			}
			fmt.Fprintln(stdout, strings.Join(line, " "))
		}
		return 0
	case forkUserAdd:
		role := hm.ForkRoleAdmin
		switch {
		case len(args) == 2:
		case len(args) == 4 && args[2] == forkRoleFlag:
			role = args[3]
		default:
			return usage()
		}
		pw, err := forkReadPassword(stdin, stderr)
		if err != nil {
			return fail(err)
		}
		if err := hm.ForkUserAdd(env, args[1], role, pw, time.Now()); err != nil {
			return fail(err)
		}
		fmt.Fprintf(stdout, "added %s (%s)\n", strings.ToLower(strings.TrimSpace(args[1])), role)
		return 0
	case forkUserPasswd:
		if len(args) != 2 {
			return usage()
		}
		pw, err := forkReadPassword(stdin, stderr)
		if err != nil {
			return fail(err)
		}
		if err := hm.ForkUserSetPassword(env, args[1], pw); err != nil {
			return fail(err)
		}
		fmt.Fprintf(stdout, "password set for %s\n", strings.ToLower(strings.TrimSpace(args[1])))
		return 0
	}
	return usage()
}

// forkReadPassword reads the password: on a terminal twice without echo, else the first line of stdin.
func forkReadPassword(stdin io.Reader, stderr io.Writer) (string, error) {
	if f, ok := stdin.(*os.File); ok {
		if old, err := unix.IoctlGetTermios(int(f.Fd()), unix.TCGETS); err == nil {
			quiet := *old
			quiet.Lflag &^= unix.ECHO
			if err := unix.IoctlSetTermios(int(f.Fd()), unix.TCSETS, &quiet); err != nil {
				return "", err
			}
			defer unix.IoctlSetTermios(int(f.Fd()), unix.TCSETS, old)
			r := bufio.NewReader(f)
			fmt.Fprint(stderr, forkPassPrompt)
			a, _ := r.ReadString('\n')
			fmt.Fprint(stderr, "\n"+forkPassAgain)
			b, _ := r.ReadString('\n')
			fmt.Fprintln(stderr)
			if strings.TrimRight(a, "\r\n") != strings.TrimRight(b, "\r\n") {
				return "", errForkPassMismatch
			}
			return strings.TrimRight(a, "\r\n"), nil
		}
	}
	line, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}
