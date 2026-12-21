// Command fork-dev-home checks the trial home of the console's dev mode (scripts/fork-dev.sh, docs/fork-dev-mode.md):
// it prints the resolved path, or refuses a live factory home with the same rule the state loader uses
// (freshexport.LiveHomes: <passwd home>/factory and the line of ~/.config/factory/live_home).
package main

import (
	"fmt"
	"io"
	"os"

	"factory/go/internal/citools/freshexport"
)

const usage = "usage: fork-dev-home <trial-home>"

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] == "" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	home, err := freshexport.ResolvePath(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "fork-dev-home: %s cannot be resolved: %v\n", args[0], err)
		return 1
	}
	if freshexport.LiveHomes()[home] {
		fmt.Fprintf(stderr, "fork-dev-home: %s is a live factory home: use a trial home\n", home)
		return 1
	}
	fmt.Fprintln(stdout, home)
	return 0
}
