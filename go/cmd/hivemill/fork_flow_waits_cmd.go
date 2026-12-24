package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"factory/go/internal/hm"
)

const (
	forkFlowWaitsWord       = "flow-waits"
	forkFlowWaitsStdin      = "-"
	forkFlowWaitsFlagJSON   = "json"
	forkFlowWaitsFlagTop    = "top"
	forkFlowWaitsFlagMinSec = "min-seconds"
	forkFlowWaitsUsage      = "usage: hivemill flow-waits [--json] [--top N] [--min-seconds S] FILE|- (a payload of GET /api/fork/v1/flow/task or /goal)"
)

// forkFlowWaits is `hivemill flow-waits` (HM-46): the waits of one saved flow payload, summed per arrow, longest first.
func forkFlowWaits(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(forkFlowWaitsWord, flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool(forkFlowWaitsFlagJSON, false, "print JSON")
	top := fs.Int(forkFlowWaitsFlagTop, 0, "keep only the N largest waits (0 = all)")
	minS := fs.Int64(forkFlowWaitsFlagMinSec, 0, "leave out waits shorter than S seconds (0 = none)")
	if fs.Parse(args) != nil || fs.NArg() != 1 || *top < 0 || *minS < 0 {
		fmt.Fprintln(stderr, forkFlowWaitsUsage)
		return 2
	}
	in := stdin
	if p := fs.Arg(0); p != forkFlowWaitsStdin {
		f, err := os.Open(p)
		if err != nil {
			fmt.Fprintln(stderr, "hivemill:", err)
			return 1
		}
		defer f.Close()
		in = f
	}
	if err := hm.PrintFlowWaitRank(in, stdout, *asJSON, hm.FlowWaitFilter{Top: *top, MinS: *minS}); err != nil {
		fmt.Fprintln(stderr, "hivemill:", err)
		return 1
	}
	return 0
}
