package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

// `hivemill tsr create|set` (HM-151): the boss plans before it builds. create makes a Taskosaur story or task under
// the configured epic (fork_tsr_epic) and links it to its goal with its estimate; set changes a key's size and
// complexity and refreshes the link. The owner and the boss only; the boss only for goals the boss or the planner made.

const (
	tsrCreate         = "create"
	tsrSet            = "set"
	tsrFlagType       = "type"
	tsrFlagParent     = "parent"
	tsrFlagTitle      = "title"
	tsrFlagSize       = "size"
	tsrFlagComplexity = "complexity"
	tsrFlagFile       = "file"
	tsrFlagAgentMin   = "agent-minutes"
	tsrFlagHumanMin   = "human-minutes"
	tsrFlagLabels     = "labels"
	tsrComplexityMax  = 5
)

func tsrPlanCmd(env hm.Env, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tsr", flag.ContinueOnError)
	fs.SetOutput(stderr)
	typ := fs.String(tsrFlagType, "", "STORY or TASK")
	parent := fs.String(tsrFlagParent, "", "parent key: the epic or a story under it")
	title := fs.String(tsrFlagTitle, "", "title")
	size := fs.String(tsrFlagSize, "", "XS, S, M, L or XL")
	complexity := fs.Int(tsrFlagComplexity, 0, "1 to 5")
	file := fs.String(tsrFlagFile, "", "description file")
	goal := fs.String(tsrFlagGoal, "", "goal the key is for")
	agentMin := fs.Int(tsrFlagAgentMin, 0, "the AI agent's working-time estimate, minutes")
	humanMin := fs.Int(tsrFlagHumanMin, 0, "how long a person would need, minutes")
	labels := fs.String(tsrFlagLabels, "", "comma-separated label names of the project")
	rest, key := args[1:], ""
	if args[0] == tsrSet {
		if len(rest) == 0 || strings.HasPrefix(rest[0], "-") {
			fmt.Fprintln(stderr, tsrUsage)
			return 2
		}
		key, rest = rest[0], rest[1:]
	}
	if err := fs.Parse(rest); err != nil || fs.NArg() > 0 || !slices.Contains(hm.TsrSizes, *size) || *complexity < 1 || *complexity > tsrComplexityMax {
		fmt.Fprintln(stderr, tsrUsage)
		return 2
	}
	create := args[0] == tsrCreate
	// a created task carries both estimates and a label (HM-151), so it is never born refusable
	if create && (*title == "" || *parent == "" || *goal == "" || *agentMin < 1 || *humanMin < 1 || strings.TrimSpace(*labels) == "" ||
		(*typ != tsr.TypeStory && *typ != tsr.TypeTask)) {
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
	var links []hm.TsrLink
	if !create {
		all, err := s.ForkTsrLinks()
		if err != nil {
			return fail(stderr, err)
		}
		for _, l := range all {
			if l.Key == key {
				links = append(links, l)
			}
		}
	}
	if env.Actor == hm.BossName { // only for goals the boss or the planner made
		goals := []string{*goal}
		if !create {
			goals = nil
			for _, l := range links {
				goals = append(goals, l.Goal)
			}
		}
		if len(goals) == 0 {
			fmt.Fprintf(stderr, "hivemill: the boss sets only keys linked to goals the boss or the planner made; %s is not one\n", key)
			return 3
		}
		for _, g := range goals {
			if by, err := s.ForkGoalCreatedBy(g); g == "" || err != nil || (by != hm.BossName && by != hm.PlannerName) {
				fmt.Fprintf(stderr, "hivemill: the boss plans only for goals the boss or the planner made; %s is not one\n", or(g, "a task's"))
				return 3
			}
		}
	}
	c, err := tsr.Load(hm.TsrConfigDir(env))
	if err != nil {
		return fail(stderr, err)
	}
	est := &hm.TsrEstimate{Size: *size, Complexity: *complexity}
	if !create {
		t, err := c.TaskByKey(key)
		if err == nil {
			err = c.SetEstimate(t.ID, *size, *complexity, *agentMin, *humanMin)
		}
		if err == nil && *labels != "" {
			err = tsrAssignLabels(c, t, *labels)
		}
		for _, l := range links {
			if err == nil {
				err = s.ForkTsrLinkEstimated(l.Key, l.Goal, l.Task, l.Kind, est)
			}
		}
		if err != nil {
			return fail(stderr, err)
		}
		fmt.Fprintf(stdout, "%s: size %s, complexity %d\n", key, *size, *complexity)
		return 0
	}
	project, err := r.ForkTsrCreateScope(c, *parent)
	if err != nil {
		return fail(stderr, err)
	}
	desc := ""
	if *file != "" {
		b, err := os.ReadFile(*file)
		if err != nil {
			return fail(stderr, err)
		}
		desc = string(b)
	}
	sts, err := c.Statuses(project)
	if err != nil {
		return fail(stderr, err)
	}
	i := slices.IndexFunc(sts, func(st tsr.Status) bool { return st.Category == tsr.CategoryTodo })
	if i < 0 {
		return fail(stderr, fmt.Errorf("project %s has no %s status", project, tsr.CategoryTodo))
	}
	pt, err := c.TaskByKey(*parent)
	if err != nil {
		return fail(stderr, err)
	}
	ids, err := tsrLabelIDs(c, project, *labels) // resolved first: an unknown label creates nothing
	if err != nil {
		return fail(stderr, err)
	}
	t, err := c.CreateTask(tsr.NewTask{Title: *title, Description: desc, Type: *typ, ParentTaskID: pt.ID, Size: *size,
		Complexity: *complexity, AgentMinutes: *agentMin, HumanMinutes: *humanMin, ProjectID: project, StatusID: sts[i].ID})
	if err == nil {
		err = c.AssignLabels(t.ID, ids)
	}
	if err != nil {
		return fail(stderr, err)
	}
	kind := hm.TsrKindChild
	if *typ == tsr.TypeStory {
		kind = hm.TsrKindStory
	}
	if err := s.ForkTsrLinkEstimated(t.Key, *goal, "", kind, est); err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "%s created under %s, linked to %s\n", t.Key, *parent, *goal)
	return 0
}

// tsrLabelIDs maps comma-separated label names to the project's label ids; an unknown name is an error.
func tsrLabelIDs(c *tsr.Client, projectID, names string) ([]string, error) {
	ls, err := c.Labels(projectID)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, n := range strings.Split(names, ",") {
		n = strings.TrimSpace(n)
		i := slices.IndexFunc(ls, func(l tsr.Label) bool { return strings.EqualFold(l.Name, n) })
		if i < 0 {
			return nil, fmt.Errorf("no label %q in the project", n)
		}
		ids = append(ids, ls[i].ID)
	}
	return ids, nil
}

func tsrAssignLabels(c *tsr.Client, t tsr.Task, names string) error {
	ids, err := tsrLabelIDs(c, t.ProjectID, names)
	if err != nil {
		return err
	}
	return c.AssignLabels(t.ID, ids)
}
