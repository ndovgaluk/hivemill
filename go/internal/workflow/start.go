package workflow

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

// The "enriched" rule (owner decision of 2026-11-13, refined on HM-24 2026-11-14): a child has a description, an
// "Acceptance criteria" section with at least one list item inside it, and a tests field ("none: <why>" counts).
const (
	acceptanceHeading = "## acceptance criteria"
	missDescription   = "description"
	missAcceptance    = "acceptance criteria"
	missTests         = "tests"
)

var (
	listItemRE    = regexp.MustCompile(`^\s*(-|\d+\.)\s+\S`)
	placeholderRE = regexp.MustCompile(`\{([a-z_]+)\}`)
	// proofUnsafeRE is what a child title may not carry into the task's acceptance: a criterion number, an arrow or a
	// proof keyword would change how upstream's spec gate reads the line.
	proofUnsafeRE = regexp.MustCompile(`(?i)\b(cmd|test|flow|manual):|=>|\n|^\s*\d+\.`)
)

// Template of the builder's kickoff (loaded, never reworded) and the builder's prompt.
const (
	kickoffTemplate = assetPromptsDir + "/builder-kickoff.md"
	promptDir       = "workflow"   // under the state folder: one folder per goal holds its sessions' prompt files
	builderPrompt   = "builder.md" // the rendered builder prompt (the story-builder rules)
)

// Kickoff placeholders.
const (
	phAgent      = "agent"
	phGoal       = "goal"
	phTask       = "task"
	phBranch     = "branch"
	phStories    = "stories"
	phFirstStory = "first_story"
)

// Fixed parts of what start creates.
const (
	taskSpecTemplate = "Story run of %s. The work is defined in the task manager (hivemill-workflow tsr show and " +
		"children) and in the story-run rules of the builder's prompt; build the children in order, one commit per " +
		"child, no pull request until the engine says so."
	goalCriteriaTemplate = "every child of %s is reviewed and merged"
	// proofLine is one criterion of the story task: upstream's spec gate runs the proof at the handoff and later gates.
	proofLine = "%d. %s %s: cmd: " + Bin + " " + cmdProof + " %s => exit 0"
	// noGoal is the goal id of an incident recorded before any goal exists (a refused start).
	noGoal = "-"
)

// Start steps, as an incident names them.
const (
	stepRecordRun  = "record run"
	stepTaskAdd    = "task add"
	stepRecordTask = "record task"
	stepBudget     = "budget"
	stepLinks      = "taskosaur links"
	stepEstimate   = "estimate"
	stepClone      = "clone"
	stepPrompt     = "prompt"
	stepKickoff    = "kickoff"
	stepSpawn      = "spawn"
)

// acceptanceSection returns the text of the description's "## Acceptance criteria" section and whether it holds a
// list item.
func acceptanceSection(desc string) (string, bool) {
	lines := strings.Split(desc, "\n")
	for i, l := range lines {
		if strings.TrimSuffix(strings.ToLower(strings.TrimSpace(l)), ":") != acceptanceHeading {
			continue
		}
		var body []string
		item := false
		for _, m := range lines[i+1:] {
			if strings.HasPrefix(strings.TrimSpace(m), "## ") {
				break
			}
			body = append(body, m)
			item = item || listItemRE.MatchString(m)
		}
		return strings.TrimSpace(strings.Join(body, "\n")), item
	}
	return "", false
}

// missingFields lists what keeps a task from being enriched, in the rule's words.
func missingFields(t tsr.Task) []string {
	var miss []string
	if strings.TrimSpace(t.Description) == "" {
		miss = append(miss, missDescription)
	}
	if _, ok := acceptanceSection(t.Description); !ok {
		miss = append(miss, missAcceptance)
	}
	if e := strings.TrimSpace(t.E2ETests); e == "" {
		miss = append(miss, missTests)
	}
	return miss
}

// fill replaces every {name} of tmpl from values in one pass. An unknown or unfilled placeholder is an error: a
// kickoff with a literal {name} in it must never reach an agent. maybeEmpty names the placeholders that may be "".
func fill(name, tmpl string, values map[string]string, maybeEmpty ...string) (string, error) {
	var bad []string
	out := placeholderRE.ReplaceAllStringFunc(tmpl, func(m string) string {
		k := m[1 : len(m)-1]
		v, ok := values[k]
		if !ok || (v == "" && !contains(maybeEmpty, k)) {
			bad = append(bad, m)
			return m
		}
		return v
	})
	if len(bad) > 0 {
		return "", fmt.Errorf("%s: unknown or unfilled placeholder(s) %s", name, strings.Join(bad, " "))
	}
	return out, nil
}

// startPlan is everything start checked before it makes anything.
type startPlan struct {
	stories  []tsr.Task
	children []planChild
	workflow string
	chosen   bool // from size and complexity, not --workflow
	project  string
	ci       string
	budget   float64 // 0: none
	words    string  // the owner's words for the budget
}

type planChild struct {
	story string
	task  tsr.Task
}

// runCI is the mode stored for the run; a plan made without one is github.
func (p *startPlan) runCI() string {
	if p.ci == "" {
		return defaultCI
	}
	return p.ci
}

// resolveProject is the runner project a run is made in: the one named, or the runner's only one. It must have a
// repository path, because the builder's clone is made from it.
func (e *Engine) resolveProject(project string) (string, error) {
	all, err := e.F.Projects()
	if err != nil {
		return "", err
	}
	if project == "" {
		if len(all) != 1 {
			ids := make([]string, len(all))
			for i, p := range all {
				ids[i] = p.ID
			}
			return "", usageError{fmt.Sprintf("name the project with --project: the runner has %d (%s)", len(all), strings.Join(ids, ", "))}
		}
		project = all[0].ID
	}
	for _, p := range all {
		if p.ID == project {
			if p.RepoPath == "" {
				return "", usageError{fmt.Sprintf("project %s has no repository path; a story run needs one for its clone", project)}
			}
			return project, nil
		}
	}
	return "", usageError{fmt.Sprintf("no project %s", project)}
}

// planStart reads the stories and their children and checks them and the templates. It creates nothing.
func (e *Engine) planStart(keys []string, workflow, project string) (*startPlan, error) {
	seen := map[string]bool{}
	for _, k := range keys {
		if seen[strings.ToUpper(k)] {
			return nil, usageError{fmt.Sprintf("story %s is listed twice", k)}
		}
		seen[strings.ToUpper(k)] = true
		var goal, state string
		err := e.State.QueryRow(`SELECT r.goal_id, r.state FROM run_stories s JOIN runs r ON r.goal_id = s.goal_id
			WHERE s.story_key = ? AND r.state NOT IN (?, ?) ORDER BY r.created DESC LIMIT 1`, k, string(RunDone),
			string(RunCancelled)).Scan(&goal, &state)
		if err == nil { // a failed run counts as unfinished: its goal is still open for the owner
			return nil, usageError{fmt.Sprintf("story %s already has run %s (state %s); see %s status --goal %s and %s "+
				"incidents --goal %s", k, goal, state, Bin, goal, Bin, goal)}
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	tr, err := e.tracker()
	if err != nil {
		return nil, err
	}
	if project, err = e.resolveProject(project); err != nil {
		return nil, err
	}
	p := &startPlan{workflow: workflow, project: project}
	var refused []string
	var rated []planStory
	for _, k := range keys {
		story, err := tr.TaskByKey(k)
		if err != nil {
			return nil, err
		}
		kids, err := tr.Children(story)
		if err != nil {
			return nil, err
		}
		// Taskosaur's list rows carry no description and no tests field: read each child in full
		for i := range kids {
			if kids[i], err = tr.TaskByKey(kids[i].Key); err != nil {
				return nil, err
			}
		}
		if len(p.stories) > 0 && story.ProjectID != p.stories[0].ProjectID {
			return nil, usageError{fmt.Sprintf("story %s is in another Taskosaur project than %s; a batch takes one project",
				k, p.stories[0].Key)}
		}
		rated = append(rated, planStory{key: story.Key, size: story.Size, complexity: story.Complexity, hasChildren: len(kids) > 0})
		if len(kids) == 0 {
			kids = []tsr.Task{story} // a task without children is a story with one child: itself
		} else if len(keys) > 1 { // a batch item must be prepared itself too (owner decision of 2026-11-14, HM-33)
			if miss := missingFields(story); len(miss) > 0 {
				refused = append(refused, fmt.Sprintf("%s: missing %s", story.Key, strings.Join(miss, ", ")))
			}
		}
		p.stories = append(p.stories, story)
		for _, c := range kids {
			p.children = append(p.children, planChild{story: story.Key, task: c})
			if miss := missingFields(c); len(miss) > 0 {
				refused = append(refused, fmt.Sprintf("%s: missing %s", c.Key, strings.Join(miss, ", ")))
			}
		}
	}
	if len(refused) > 0 {
		return nil, usageError{"not prepared for a story run (each child needs a description, a \"## Acceptance " +
			"criteria\" section with list items, and its tests field; a project in Simple tasks mode cannot pass):\n  " +
			strings.Join(refused, "\n  ")}
	}
	if p.workflow == "" {
		if p.workflow, err = chooseFor(rated); err != nil {
			return nil, err
		}
		p.chosen = true
	}
	kick, err := template(kickoffTemplate)
	if err != nil {
		return nil, err
	}
	probe := map[string]string{phAgent: "x", phGoal: "x", phTask: "x", phBranch: "x", phStories: "x", phFirstStory: "x"}
	if _, err := fill(kickoffTemplate, kick, probe); err != nil {
		return nil, err
	}
	return p, nil
}

// storyAcceptance is the story task's acceptance: one criterion per child, proved by `hivemill-workflow proof`.
func storyAcceptance(children []planChild) string {
	lines := make([]string, len(children))
	for i, c := range children {
		lines[i] = fmt.Sprintf(proofLine, i+1, c.task.Key, strings.TrimSpace(proofUnsafeRE.ReplaceAllString(c.task.Title, " ")), c.task.Key)
	}
	return strings.Join(lines, "\n")
}

// start runs the plan. Before the goal exists nothing is made; after it, every failure leaves the run in state
// failed with an incident naming the step, and the goal stays for the owner to close. The task is filed in progress,
// so upstream never dispatches it whatever step failed.
func (e *Engine) start(p *startPlan, w io.Writer) (string, error) {
	first := p.stories[0]
	keys := make([]string, len(p.stories))
	for i, s := range p.stories {
		keys[i] = s.Key
	}
	criteria, _ := acceptanceSection(first.Description)
	if criteria == "" {
		criteria = fmt.Sprintf(goalCriteriaTemplate, strings.Join(keys, ", "))
	}
	goal, err := e.F.NewStory(p.project, fmt.Sprintf("%s (%s)", first.Title, strings.Join(keys, ", ")), first.Description, criteria)
	if err != nil {
		return "", err
	}
	now := e.Now().Format(tsLayout)
	if err := e.insertRun(goal, keys, p, now); err != nil {
		e.Record(Incident{GoalID: goal, Kind: KindFailure, Cause: CauseStartFailed, Actor: ActorEngine,
			Summary: "start stopped at " + stepRecordRun + ": " + firstLine(err.Error()),
			Detail:  map[string]any{"step": stepRecordRun, "error": err.Error(), "stories": keys}})
		return goal, fmt.Errorf("goal %s was created but its run could not be recorded (%v); cancel the goal before "+
			"starting again", goal, err)
	}
	origin := eventWorkflowGiven
	if p.chosen {
		origin = eventWorkflowChosen
	}
	for _, ev := range [][2]string{{origin, p.workflow}, {eventCIMode, p.runCI()}, {eventStoryRunLinks, storyRunLinks(p)}} {
		if err := e.F.Event(ActorEngine, EventEntity, goal, ev[0], ev[1]); err != nil {
			return goal, err
		}
	}
	fail := func(step string, err error) (string, error) {
		return goal, e.failStart(goal, keys, step, CauseStartFailed, err)
	}
	for _, s := range p.stories {
		if err := e.F.TsrLink(s.Key, goal, hm.TsrKindStory, hm.TsrEstimate{Size: s.Size, Complexity: s.Complexity}); err != nil {
			return fail(stepLinks, err)
		}
	}
	for _, c := range p.children {
		if c.task.Key != c.story {
			if err := e.F.TsrLink(c.task.Key, goal, hm.TsrKindChild, hm.TsrEstimate{Size: c.task.Size, Complexity: c.task.Complexity}); err != nil {
				return fail(stepLinks, err)
			}
		}
	}
	if ok, why := e.F.StartAllowed(goal); !ok { // HM-148: the factory's rule, the same as its dispatcher's (exit 2)
		return fail(stepEstimate, usageError{why})
	}
	task, err := e.F.AddStoryTask(goal, fmt.Sprintf("Build %s", strings.Join(keys, ", ")),
		fmt.Sprintf(taskSpecTemplate, strings.Join(keys, ", ")), storyAcceptance(p.children))
	if err != nil {
		return fail(stepTaskAdd, err)
	}
	builder := hm.WorkflowBuilderName(task)
	if _, err := e.State.Exec("UPDATE runs SET task_id=?, builder=?, updated=? WHERE goal_id=?", task, builder, now, goal); err != nil {
		return fail(stepRecordTask, err)
	}
	if p.budget > 0 {
		if err := e.F.SetBudget(task, p.budget, p.words); err != nil {
			return fail(stepBudget, err)
		}
	}
	r := Run{GoalID: goal, StoryKey: keys[0], Workflow: p.workflow, TaskID: task, State: RunStarting, CI: p.runCI(), Builder: builder}
	started, err := e.startBuilder(r)
	if err != nil {
		return goal, err
	}
	if !started {
		fmt.Fprintf(w, "run %s: task %s; no slot for the builder %s yet, the next tick starts it\n", goal, task, builder)
		return goal, nil
	}
	fmt.Fprintf(w, "run %s: task %s, builder %s, %d children of %s\n", goal, task, builder, len(p.children), strings.Join(keys, ", "))
	return goal, nil
}

// failStart marks the run failed with an incident naming the step, and returns the error to report.
func (e *Engine) failStart(goal string, keys []string, step string, cause Cause, err error) error {
	e.setRunState(goal, RunFailed)
	e.Record(Incident{GoalID: goal, Kind: KindFailure, Cause: cause, Actor: ActorEngine,
		Summary: "start stopped at " + step + ": " + firstLine(err.Error()),
		Detail:  map[string]any{"step": step, "error": err.Error(), "stories": keys}})
	return fmt.Errorf("run %s failed at %s: %w", goal, step, err)
}

// startBuilder starts the builder of a run in state starting: false (and no change) while the runner has no slot for
// it, so a later tick tries again. On success the run is building with the session id recorded.
func (e *Engine) startBuilder(r Run) (bool, error) {
	if why := e.F.Slot(r.TaskID); why != "" {
		return false, nil
	}
	keys, err := e.storyKeys(r.GoalID)
	if err != nil {
		return false, err
	}
	fail := func(step string, cause Cause, err error) (bool, error) {
		return false, e.failStart(r.GoalID, keys, step, cause, err)
	}
	clone, branch, err := e.F.Prepare(r.TaskID)
	if err != nil {
		return fail(stepClone, CauseStartFailed, err)
	}
	prompt, err := e.writeBuilderPrompt(r.GoalID)
	if err != nil {
		return fail(stepPrompt, CauseStartFailed, err)
	}
	tmpl, err := template(kickoffTemplate)
	if err != nil {
		return fail(stepKickoff, CauseStartFailed, err)
	}
	kick, err := fill(kickoffTemplate, tmpl, map[string]string{phAgent: r.Builder, phGoal: r.GoalID, phTask: r.TaskID,
		phBranch: branch, phStories: strings.Join(keys, ", "), phFirstStory: keys[0]})
	if err != nil {
		return fail(stepKickoff, CauseStartFailed, err)
	}
	sid, err := e.F.Start(r.TaskID, hm.Launch{Role: hm.WorkflowLaunchBuilder, Name: r.Builder, Cwd: clone, PromptFile: prompt, Kickoff: kick})
	if err != nil {
		return fail(stepSpawn, CauseSpawnRefused, err)
	}
	if _, err := e.State.Exec("UPDATE runs SET builder_sid=?, state=?, updated=? WHERE goal_id=?", sid, string(RunBuilding),
		e.Now().Format(tsLayout), r.GoalID); err != nil {
		return false, err
	}
	return true, nil
}

// writeBuilderPrompt writes the builder's prompt file (the story-builder rules) for the goal and returns its path.
func (e *Engine) writeBuilderPrompt(goal string) (string, error) {
	text, err := template(assetStoryBuilder)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(e.Env.StateDir(), promptDir, goal)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, builderPrompt)
	return path, os.WriteFile(path, []byte(text), 0o600)
}

// storyKeys are the run's stories in order.
func (e *Engine) storyKeys(goal string) ([]string, error) {
	rows, err := e.State.Query("SELECT story_key FROM run_stories WHERE goal_id=? ORDER BY position", goal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("run %s has no stories", goal)
	}
	return keys, nil
}

func (e *Engine) insertRun(goal string, keys []string, p *startPlan, now string) error {
	tx, err := e.State.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO runs(goal_id, story_key, workflow, state, created, updated, ci) VALUES(?,?,?,?,?,?,?)`,
		goal, keys[0], p.workflow, string(RunStarting), now, now, p.runCI()); err != nil {
		return err
	}
	for i, k := range keys {
		if _, err := tx.Exec(`INSERT INTO run_stories VALUES(?,?,?)`, goal, k, i+1); err != nil {
			return err
		}
	}
	for i, c := range p.children {
		if _, err := tx.Exec(`INSERT INTO children(goal_id, story_key, child_key, position, state, updated)
			VALUES(?,?,?,?,?,?)`, goal, c.story, c.task.Key, i+1, string(ChildTodo), now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// eventStoryRunLinks is the runner event (entity workflow, id the goal) that tells the console where each story and
// child of the run lives in Taskosaur (HM-45): a JSON list of {key, workspace, project}. Written once, at start.
const eventStoryRunLinks = "story-run-links"

type storyRunLink struct {
	Key       string `json:"key"`
	Workspace string `json:"workspace"`
	Project   string `json:"project"`
}

// storyRunLinks is the detail of the story-run-links event: the run's stories, then its children, in plan order.
func storyRunLinks(p *startPlan) string {
	links := make([]storyRunLink, 0, len(p.stories)+len(p.children))
	add := func(t tsr.Task) {
		links = append(links, storyRunLink{Key: t.Key, Workspace: t.Project.Workspace.Slug, Project: t.Project.Slug})
	}
	for _, s := range p.stories {
		add(s)
	}
	for _, c := range p.children {
		add(c.task)
	}
	b, _ := json.Marshal(links)
	return string(b)
}
