package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"factory/go/internal/hm"
)

const forkDevDigestUsage = "usage: hivemill devdigest-gate [--timeout 20m] (a project's review command: reads HIVEMILL_PR_URL and HIVEMILL_HEAD)"

// forkDevDigestGate is `hivemill devdigest-gate` (HM-186): DevDigest's gate on the review stage's pull request head.
func forkDevDigestGate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(hm.DevDigestGateWord, flag.ContinueOnError)
	fs.SetOutput(stderr)
	timeout := fs.Duration("timeout", hm.DevDigestDefaultTimeout, "give up when the gate is still pending after this")
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		fmt.Fprintln(stderr, forkDevDigestUsage)
		return hm.DevDigestExitError
	}
	g := hm.LoadDevDigestGate(hm.LoadEnv())
	g.Timeout = *timeout
	return g.Run(os.Getenv(hm.ReviewEnvPRURL), os.Getenv(hm.ReviewEnvHead), stdout)
}
