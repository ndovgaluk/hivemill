package main

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"factory/go/internal/hm"
)

// `hivemill goal pause|resume|stop|restart G [--reason TEXT]` (docs/fork-stop-and-pause.md "Goals", HM-112): the owner or the
// director; the boss only with the owner's words; never the planner.

const (
	forkGoalPause  = "pause"
	forkGoalResume = "resume"
	forkGoalStop   = "stop"
	forkGoalReset  = "restart"
	forkGoalCmd0   = "goal"
	forkGoalUsage  = " | goal pause|resume|stop|restart G-001 [--reason TEXT] (the owner's stop controls)"
)

var forkGoalActions = []string{forkGoalPause, forkGoalResume, forkGoalStop, forkGoalReset}

// forkGoalControl: args is one of the fork's goal controls.
func forkGoalControl(args []string) bool {
	return len(args) > 1 && args[0] == forkGoalCmd0 && slices.Contains(forkGoalActions, args[1])
}

// forkBossOwnerOnly names a goal control the boss runs (seam in bossOwnerOnly): it needs the owner's words.
func forkBossOwnerOnly(args []string) string {
	if !forkGoalControl(args) {
		return ""
	}
	g := ""
	if len(args) > 2 {
		g = " " + strings.ToUpper(args[2])
	}
	return "goal " + args[1] + g
}

// forkGoalWordsFit: the owner's words name the goal and ask for this control (seam in ownerWordsFit).
func forkGoalWordsFit(args []string, words string) bool {
	if !forkGoalControl(args) || len(args) < 3 {
		return false
	}
	verb := regexp.MustCompile(`(?i)\b` + args[1] + `\b`)
	return strings.Contains(strings.ToUpper(words), strings.ToUpper(args[2])) && verb.MatchString(words) && !negationRe.MatchString(words)
}

func forkGoalCmd(r *hm.Runner, args []string, stdout, stderr io.Writer) int {
	usage := "usage: hivemill goal " + strings.Join(forkGoalActions, "|") + " G-001 [--reason TEXT]"
	fs := newFlags("goal "+args[0], stderr)
	reason := fs.String("reason", "", "why; goes into the hold and the event")
	if len(args) < 2 || !goalRe.MatchString(args[1]) || fs.Parse(args[2:]) != nil || fs.NArg() > 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	id := strings.ToUpper(args[1])
	var err error
	switch args[0] {
	case forkGoalPause:
		err = r.ForkGoalPause(id, *reason, r.Env.Actor)
	case forkGoalResume:
		err = r.ForkGoalResume(id, *reason, r.Env.Actor)
	case forkGoalReset:
		_, err = r.ForkGoalRestart(id, *reason, r.Env.Actor)
	default:
		err = r.ForkGoalStop(id, *reason, r.Env.Actor)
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
