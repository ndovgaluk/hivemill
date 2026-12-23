package main

import (
	"fmt"
	"io"

	"factory/go/internal/hm"
)

// `hivemill project ci-gate PROJECT pr|none|default` (docs/fork-gates.md, HM-128): the owner's only.

const forkCIGateCmd = "ci-gate"

func forkProjectCIGateCmd(r *hm.Runner, args []string, stdout, stderr io.Writer) int {
	usage := "usage: hivemill project " + forkCIGateCmd + " PROJECT " + hm.ForkCIGatePR + "|" + hm.ForkCIGateLocal + "|" + hm.ForkCIGateWord
	if a := r.Env.Actor; a != "" && a != forkOwnerName {
		fmt.Fprintf(stderr, "hivemill: project %s is the owner's own command, not %s's\n", forkCIGateCmd, a)
		return 3
	}
	if len(args) != 2 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	mode := args[1]
	if mode == hm.ForkCIGateWord {
		mode = hm.ForkCIGateFollow
	}
	old, err := r.ForkSetProjectCIGate(args[0], mode, or(r.Env.Actor, forkOwnerName))
	if err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "%s: merge gate %s -> %s (runs dispatched from now on)\n", args[0], or(old, hm.ForkCIGateWord), args[1])
	return 0
}
