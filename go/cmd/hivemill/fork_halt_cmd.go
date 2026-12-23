package main

import (
	"errors"
	"fmt"
	"io"

	"factory/go/internal/hm"
)

// `hivemill halt|start [--reason TEXT]` (docs/fork-stop-and-pause.md "Factory", HM-113): the owner's only.

const (
	forkHaltCmd0  = "halt"
	forkStartCmd0 = "start"
	forkOwnerName = "owner"
)

func forkHaltCmd(r *hm.Runner, args []string, stdout, stderr io.Writer) int {
	usage := "usage: hivemill " + forkHaltCmd0 + "|" + forkStartCmd0 + " [--reason TEXT]"
	if a := r.Env.Actor; a != "" && a != forkOwnerName {
		fmt.Fprintf(stderr, "hivemill: %s is the owner's own command, not %s's\n", args[0], a)
		return 3
	}
	fs := newFlags(args[0], stderr)
	reason := fs.String("reason", "", "why; goes into the halt record and the event")
	if fs.Parse(args[1:]) != nil || fs.NArg() > 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	var err error
	if args[0] == forkHaltCmd0 {
		err = r.ForkHalt(*reason, r.Env.Actor)
	} else {
		err = r.ForkStart(*reason, r.Env.Actor)
	}
	if errors.Is(err, hm.ErrForkStopFailed) {
		fmt.Fprintln(stderr, "hivemill:", err)
		return 1
	}
	if err != nil {
		return fail(stderr, err)
	}
	return 0
}
