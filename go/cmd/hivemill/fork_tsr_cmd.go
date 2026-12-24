package main

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

// `hivemill tsr ...`: the owner's Taskosaur commands (docs/fork-taskosaur.md "Commands", HM-106). link, unlink and
// links work on the factory database; show, children and attachments read Taskosaur through go/internal/tsr.

const (
	tsrLink        = "link"
	tsrUnlink      = "unlink"
	tsrLinks       = "links"
	tsrShow        = "show"
	tsrChildren    = "children"
	tsrAttachments = "attachments"
	tsrOwner       = "owner"
	tsrFlagGoal    = "goal"
	tsrFlagTask    = "task"
	tsrFlagKind    = "kind"
	tsrUsage       = "usage: hivemill tsr link KEY --goal G|--task T [--kind story|child] | tsr unlink KEY --goal G|--task T | tsr links [--goal G] | tsr show|children|attachments KEY | " +
		"tsr create --type STORY|TASK --parent KEY --title TEXT --size S --complexity N --agent-minutes M --human-minutes M --labels L,L --file F --goal G | " +
		"tsr set KEY --size S --complexity N [--agent-minutes M] [--human-minutes M] [--labels L,L]"
)

// forkUsage is appended to upstream's usage text (seam): the fork's commands.
const forkUsage = " | tsr link|unlink|links|show|children|attachments|create|set | halt [--reason TEXT] | start [--reason TEXT] | console user add|passwd|list | flow-waits [--json] FILE|- | devdigest-gate [--timeout 20m]"

func forkTsrMain(args []string, stdout, stderr io.Writer) int {
	env := hm.LoadEnv()
	// HM-148: the boss may also link a goal the boss or the planner made (checked in tsrLinkCmd); the rest is the owner's
	// HM-151: and create stories and tasks for such a goal, and set their estimate (fork_tsr_plan_cmd.go)
	bossLink := env.Actor == hm.BossName && len(args) > 0 && (args[0] == tsrLink || args[0] == tsrCreate || args[0] == tsrSet)
	if env.Actor != "" && env.Actor != tsrOwner && !bossLink {
		fmt.Fprintf(stderr, "hivemill: tsr is for the owner, not %s\n", env.Actor)
		return 3
	}
	if len(args) == 0 {
		fmt.Fprintln(stderr, tsrUsage)
		return 2
	}
	switch args[0] {
	case tsrLink, tsrUnlink, tsrLinks:
		return tsrLinkCmd(env, args, stdout, stderr)
	case tsrCreate, tsrSet:
		return tsrPlanCmd(env, args, stdout, stderr)
	case tsrShow, tsrChildren, tsrAttachments:
		if len(args) != 2 {
			fmt.Fprintln(stderr, tsrUsage)
			return 2
		}
		return tsrReadCmd(env, args[0], args[1], stdout, stderr)
	}
	fmt.Fprintln(stderr, tsrUsage)
	return 2
}

func tsrLinkCmd(env hm.Env, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tsr", flag.ContinueOnError)
	fs.SetOutput(stderr)
	goal := fs.String(tsrFlagGoal, "", "goal id")
	task := fs.String(tsrFlagTask, "", "task id")
	kind := fs.String(tsrFlagKind, "", "story or child")
	var key string
	rest := args[1:]
	if args[0] != tsrLinks {
		if len(rest) == 0 || strings.HasPrefix(rest[0], "-") {
			fmt.Fprintln(stderr, tsrUsage)
			return 2
		}
		key, rest = rest[0], rest[1:]
	}
	if err := fs.Parse(rest); err != nil || fs.NArg() > 0 {
		fmt.Fprintln(stderr, tsrUsage)
		return 2
	}
	r, err := hm.NewRunner(env, stdout)
	if err != nil {
		return fail(stderr, err)
	}
	defer r.Store.Close()
	s := sqliteOf(r, stderr)
	if s == nil {
		return 1
	}
	if args[0] == tsrLink && env.Actor == hm.BossName {
		by, err := s.ForkGoalCreatedBy(*goal)
		if *goal == "" || err != nil || (by != hm.BossName && by != hm.PlannerName) {
			fmt.Fprintf(stderr, "hivemill: the boss links only goals the boss or the planner made; %s is not one\n", or(*goal, "a task"))
			return 3
		}
	}
	switch args[0] {
	case tsrLink:
		// HM-148: the estimate is read now; without Taskosaur the link is refused and nothing changes
		c, err := tsr.Load(hm.TsrConfigDir(env))
		if err != nil {
			return fail(stderr, err)
		}
		t, err := c.TaskByKey(key)
		if err != nil {
			return fail(stderr, err)
		}
		k := *kind
		if k == "" {
			k = hm.TsrKindStory
			if *task != "" {
				k = hm.TsrKindChild
			}
		}
		err = s.ForkTsrLinkEstimated(key, *goal, *task, k, &hm.TsrEstimate{Size: t.Size, Complexity: t.Complexity})
	case tsrUnlink:
		err = s.ForkTsrUnlink(key, *goal, *task)
	case tsrLinks:
		var links []hm.TsrLink
		if *goal != "" {
			links, err = s.ForkTsrLinksOfGoal(*goal)
		} else {
			links, err = s.ForkTsrLinks()
		}
		for _, l := range links {
			fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\t%s\t%d\n", l.Key, or(l.Goal, l.Task), l.Kind, l.Created, tsrOrDash(l.Size), l.Complexity)
		}
	}
	if err != nil {
		return fail(stderr, err)
	}
	return 0
}

func tsrReadCmd(env hm.Env, cmd, key string, stdout, stderr io.Writer) int {
	c, err := tsr.Load(hm.TsrConfigDir(env))
	if err != nil {
		return fail(stderr, err)
	}
	t, err := c.TaskByKey(key)
	if err != nil {
		return fail(stderr, err)
	}
	switch cmd {
	case tsrShow:
		err = tsrPrintTask(c, t, stdout)
	case tsrChildren:
		var kids []tsr.Task
		if kids, err = c.Children(t); err == nil {
			for _, k := range kids {
				fmt.Fprintf(stdout, "%s\t%s\t%s\n", k.Key, k.Status.Name, k.Title)
			}
		}
	case tsrAttachments:
		var atts []tsr.Attachment
		if atts, err = c.Attachments(t.ID); err == nil {
			tsrWriteAttachments(atts, stdout)
		}
	}
	if err != nil {
		return fail(stderr, err)
	}
	return 0
}

// tsrPrintTask is printTask of main's go/internal/workflow/tsrcmd.go.
func tsrPrintTask(c *tsr.Client, t tsr.Task, w io.Writer) error {
	fmt.Fprintf(w, "%s %s\n", t.Key, t.Title)
	fmt.Fprintf(w, "type %s · status %s · size %s · complexity %d\n", t.Type, t.Status.Name, tsrOrDash(t.Size), t.Complexity)
	fmt.Fprintf(w, "\n## Description (with the acceptance criteria)\n\n%s\n", tsrOrDash(t.Description))
	fmt.Fprintf(w, "\n## E2E tests\n\n%s\n", tsrOrDash(t.E2ETests))
	atts, err := c.Attachments(t.ID)
	if err != nil {
		return err
	}
	if len(atts) > 0 {
		fmt.Fprintf(w, "\n## Attachments (hivemill tsr attachments %s)\n\n", t.Key)
		tsrWriteAttachments(atts, w)
	}
	return nil
}

func tsrWriteAttachments(atts []tsr.Attachment, w io.Writer) {
	for _, a := range atts {
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\n", a.ID, a.FileSize, a.MimeType, a.FileName)
	}
}

func tsrOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
