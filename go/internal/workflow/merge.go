package workflow

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

// The pull request the builder opens, and the finish in CI mode github: upstream's own gate, CI, judge and merge
// (TaskReview) take the PR head; after the merge the engine links, reports, closes and announces.
const (
	builderOpenPRTemplate = assetPromptsDir + "/builder-open-pr.md"
	phTitle               = "title"
	phBody                = "body"
	phBase                = "base"
	phChildCount          = "child_count"
	phStoryCount          = "story_count"
	phReviewNote          = "review_note"

	// The PR body rules of upstream's `hivemill pr create`: the five headings, the acceptance walk inside <details>,
	// at most prWordsMax words outside <details>.
	prAcceptanceWalk = "## Acceptance walk"
	prWordsMax       = 300

	taskEntity  = "task"
	eventMerged = "merged"
	// eventHandedOff is the engine's event when TaskReview took the PR head.
	eventHandedOff = "handed-off"
	// counterHandedOff is 1 while upstream owns the run's current handoff; resume clears it, so the next tick hands
	// the PR off again.
	counterHandedOff = "handed-off"
)

// storyInfo is a story of the run with its Taskosaur record.
type storyInfo struct {
	task tsr.Task
	kids []childRow
}

func (e *Engine) stories(r Run, kids []childRow) ([]storyInfo, error) {
	tr, err := e.tracker()
	if err != nil {
		return nil, err
	}
	keys, err := e.storyKeys(r.GoalID)
	if err != nil {
		return nil, err
	}
	var out []storyInfo
	for _, k := range keys {
		t, err := tr.TaskByKey(k)
		if err != nil {
			return nil, err
		}
		s := storyInfo{task: t}
		for _, c := range kids {
			if c.story == k {
				s.kids = append(s.kids, c)
			}
		}
		out = append(out, s)
	}
	return out, nil
}

// openPR queues, once, the instruction to open the one pull request when the builder said built and every child is
// reviewed. The run is merging.
func (e *Engine) openPR(r Run) error {
	var state string
	if err := e.State.QueryRow("SELECT state FROM runs WHERE goal_id=?", r.GoalID).Scan(&state); err != nil || state != string(RunBuilt) {
		return err // the building step above may have stopped the run
	}
	kids, err := e.children(r.GoalID)
	if err != nil {
		return err
	}
	for _, c := range kids {
		if c.state != string(ChildReviewed) {
			return nil
		}
	}
	ss, err := e.stories(r, kids)
	if err != nil {
		return err
	}
	tr, err := e.tracker()
	if err != nil {
		return err
	}
	titles := map[string]string{}
	for _, c := range kids {
		t, err := tr.TaskByKey(c.key)
		if err != nil {
			return err
		}
		titles[c.key] = t.Title
	}
	_, _, base, err := e.F.Checkout(r.TaskID)
	if err != nil {
		return err
	}
	tmpl, err := template(builderOpenPRTemplate)
	if err != nil {
		return err
	}
	text, err := fill(builderOpenPRTemplate, tmpl, map[string]string{phTitle: prTitle(r.TaskID, ss),
		phBody: prBody(r, ss, titles), phTask: r.TaskID, phBase: base, phChildCount: strconv.Itoa(len(kids)),
		phStoryCount: strconv.Itoa(len(ss)), phReviewNote: strings.TrimSpace(e.F.ReviewNote())}, phReviewNote)
	if err != nil {
		return err
	}
	if err := e.addPending(r.GoalID, "", pendingPrompt, pendingPayload{To: r.Builder, Text: text}); err != nil {
		return err
	}
	if alive, _ := e.F.Alive(r.Builder); alive { // it got the instruction while running: a later end is an early end
		if _, err := e.counter(r.GoalID, counterOpenPRLive, 1, false); err != nil {
			return err
		}
	}
	return e.setRunState(r.GoalID, RunMerging)
}

func keysOf(ss []storyInfo) []string {
	var k []string
	for _, s := range ss {
		k = append(k, s.task.Key)
	}
	return k
}

// prTitle carries the task id first, as every factory PR title does; quotes are dropped because the prompt puts it
// inside a shell argument.
func prTitle(task string, ss []storyInfo) string {
	keys := keysOf(ss)
	t := fmt.Sprintf("%s: batch %s..%s (%d stories)", task, keys[0], keys[len(keys)-1], len(keys))
	if len(ss) == 1 {
		t = fmt.Sprintf("%s: %s (%s)", task, ss[0].task.Title, ss[0].task.Key)
	}
	return strings.NewReplacer(`"`, "", "`", "", "$", "", "'", "").Replace(t)
}

// prBody is a complete pull request body in the repository's template; titles are dropped from the Changes list when
// they would push the text outside <details> over the word limit.
func prBody(r Run, ss []storyInfo, titles map[string]string) string {
	b := buildPRBody(r, ss, titles, true)
	if prWordsOutside(b) > prWordsMax {
		b = buildPRBody(r, ss, titles, false)
	}
	return b
}

func buildPRBody(r Run, ss []storyInfo, titles map[string]string, withTitles bool) string {
	keys := strings.Join(keysOf(ss), ", ")
	n := 0
	for _, s := range ss {
		n += len(s.kids)
	}
	noun := "story"
	if len(ss) > 1 {
		noun = "stories"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## Summary\nStory run of %s: %d children built one after another on this branch, each reviewed by "+
		"agent before this pull request.\n\n", keys, n)
	fmt.Fprintf(&b, "## Why\n%s: builds the task-manager %s %s as one story run (%s, goal %s).\n\n", r.TaskID, noun, keys, Bin, r.GoalID)
	b.WriteString("## Changes\n")
	for _, s := range ss {
		if withTitles {
			fmt.Fprintf(&b, "- %s: %s (%d children)\n", s.task.Key, s.task.Title, len(s.kids))
		} else {
			fmt.Fprintf(&b, "- %s (%d children)\n", s.task.Key, len(s.kids))
		}
	}
	first, last := "", ""
	if len(ss) > 0 && len(ss[0].kids) > 0 {
		lk := ss[len(ss)-1].kids
		first, last = ss[0].kids[0].base, lk[len(lk)-1].head
	}
	fmt.Fprintf(&b, "\n## Test evidence\n`git log --oneline %s..%s` -> the commits of %d children, each reviewed by agent. Each "+
		"child ran its own and the affected tests, by the builder and again by its reviewer; the commands and results are "+
		"in the comments on each child. CI runs once, on this pull request.\n\n", short(first), short(last), n)
	b.WriteString("## Risk / rollback\nThe risks are those of each story's children (see the stories). Rollback = revert " +
		"this PR.\n\n")
	b.WriteString("<details><summary>Stories and children</summary>\n\n")
	for _, s := range ss {
		fmt.Fprintf(&b, "- %s: %s\n", s.task.Key, s.task.Title)
		for _, c := range s.kids {
			fmt.Fprintf(&b, "  - %s: %s (commits %s..%s, fix rounds %d)\n", c.key, titles[c.key], short(c.base), short(c.head), c.rounds)
		}
	}
	b.WriteString("</details>\n\n<details><summary>Acceptance walk</summary>\n\n" + prAcceptanceWalk + "\n")
	for i, s := range ss {
		fmt.Fprintf(&b, "%d. %s: all %d children reviewed by agent - %s %s %s => exit 0\n", i+1, s.task.Key, len(s.kids),
			Bin, cmdProof, s.task.Key)
	}
	b.WriteString("</details>\n")
	return b.String()
}

var detailsRE = regexp.MustCompile(`(?is)<details\b.*?</details>`)

func prWordsOutside(body string) int {
	return len(strings.Fields(detailsRE.ReplaceAllString(body, "")))
}

// advanceMerging hands the open pull request to upstream (TaskReview) and then waits for it: the task done with a
// merged event starts the finish steps; an upstream run that ended without a merge blocks the run until resume. A
// refused handoff is retried; the MaxHandoffRefusals-th since the last resume blocks the run. Before the PR exists an
// ended builder is resumed.
func (e *Engine) advanceMerging(r Run) error {
	done, err := e.F.Done(r.TaskID)
	if err != nil {
		return err
	}
	pr := e.F.TaskPR(r.TaskID)
	if done {
		if e.F.LastAction(taskEntity, r.TaskID, eventMerged) != "" {
			if err := e.setRunState(r.GoalID, RunLinking); err != nil {
				return err
			}
			r.State = RunLinking
			return e.finish(r)
		}
		// done without a merged event: closed by hand; said once, and the run waits
		if n, err := e.countSince(r.GoalID, "", CauseClosedWithoutMerge); err != nil || n > 0 {
			return err
		}
		return e.stopRun(r, Incident{Kind: KindEscalation, Cause: CauseClosedWithoutMerge, Actor: ActorEngine,
			Summary: fmt.Sprintf("task %s done without a merged event", r.TaskID), Detail: map[string]any{"pr": pr}},
			fmt.Sprintf("Story run %s: task %s is done but the runner recorded no merge (pull request: %s). Nothing in "+
				"the task manager was moved to Done. Decide what happened to the work; the run waits.", r.GoalID, r.TaskID, orDash(pr)))
	}
	handed, err := e.counter(r.GoalID, counterHandedOff, 0, false)
	if err != nil {
		return err
	}
	if handed > 0 {
		st, err := e.F.RunState(r.TaskID)
		if err != nil || hm.Active(st) || st == hm.Held || st == hm.Merged {
			return err // upstream has it (held: the owner decides there; merged: the task is done next tick)
		}
		return e.stopRun(r, Incident{Kind: KindEscalation, Cause: CauseHandoffEnded, Actor: ActorEngine,
			Summary: fmt.Sprintf("the runner's run of %s ended %s without a merge", r.TaskID, orDash(st)),
			Detail:  map[string]any{"upstream_state": st, "pr": pr}},
			fmt.Sprintf("Story run %s: the runner's run of %s (pull request %s) ended %s without a merge. The run is "+
				"stopped. Look at the run, then %s %s --goal %s: the next tick hands the pull request off again.",
				r.GoalID, r.TaskID, orDash(pr), orDash(st), Bin, cmdResume, r.GoalID))
	}
	url, head, err := e.F.OpenPR(r.TaskID)
	if err != nil {
		return err
	}
	if url == "" {
		kids, err := e.children(r.GoalID)
		if err != nil {
			return err
		}
		return e.checkBuilder(r, kids, 0)
	}
	out, herr := e.F.Handoff(r.TaskID, head)
	if herr != nil {
		n, err := e.countSince(r.GoalID, "", CauseHandoffRefused)
		if err != nil {
			return err
		}
		inc := Incident{GoalID: r.GoalID, Kind: KindWarning, Cause: CauseHandoffRefused, Actor: ActorEngine, HeadSHA: head,
			Summary: fmt.Sprintf("handoff of %s refused (%d of %d): %s", url, n+1, e.lim(hm.BIWorkflowHandoffMax), firstLine(herr.Error())),
			Detail:  map[string]any{"pr": url, "head": head, "error": herr.Error()}}
		if n+1 >= e.lim(hm.BIWorkflowHandoffMax) {
			inc.Kind = KindEscalation
			return e.stopRun(r, inc, fmt.Sprintf("Story run %s: the runner refused the handoff of %s %d times; the last "+
				"answer: %s. The run is stopped. Fix the cause, then %s %s --goal %s.", r.GoalID, url, n+1, herr.Error(), Bin,
				cmdResume, r.GoalID))
		}
		_, err = e.Record(inc)
		return err
	}
	if _, err := e.counter(r.GoalID, counterHandedOff, 1, false); err != nil {
		return err
	}
	return e.F.Event(ActorEngine, EventEntity, r.GoalID, eventHandedOff, firstLine(out))
}

// finish runs the steps after the merge, each once: link commits, comment on the stories, children and stories to
// Done, one alert to the owner. A failed step stays the run's state and is tried again next tick.
func (e *Engine) finish(r Run) error {
	for r.State != RunDone {
		next, err := e.finishStep(r)
		if err != nil {
			return e.finishFailed(r, err)
		}
		if err := e.setRunState(r.GoalID, next); err != nil {
			return err
		}
		r.State = next
	}
	return nil
}

func (e *Engine) finishStep(r Run) (RunState, error) {
	kids, err := e.children(r.GoalID)
	if err != nil {
		return "", err
	}
	ss, err := e.stories(r, kids)
	if err != nil {
		return "", err
	}
	tr, err := e.tracker()
	if err != nil {
		return "", err
	}
	pr := e.F.TaskPR(r.TaskID)
	merge := e.F.MergeSHA(r.TaskID)
	switch r.State {
	case RunLinking:
		if merge == "" {
			return "", fmt.Errorf("the runner's run of %s records no merge commit", r.TaskID)
		}
		for _, s := range ss {
			for _, c := range s.kids {
				t, err := tr.TaskByKey(c.key)
				if err != nil {
					return "", err
				}
				cs, err := e.commitsOf(r.GoalID, c.key, 0) // stored when the builder set it In Review: no git needed
				if err != nil {
					return "", err
				}
				for _, cm := range cs {
					if err := tr.LinkCommit([]string{t.ID}, cm.sha, cm.subject); err != nil {
						return "", err
					}
				}
			}
			label := "merge of " + pr
			if pr == "" {
				label = fmt.Sprintf("merge of story run %s (CI mode %s, no pull request)", r.GoalID, r.CI)
			}
			if err := tr.LinkCommit([]string{s.task.ID}, merge, label); err != nil {
				return "", err
			}
		}
		return RunReporting, nil
	case RunReporting:
		for _, s := range ss {
			if len(s.kids) > 0 && s.kids[0].state == string(ChildReported) {
				continue // commented before a later story failed
			}
			if err := tr.Comment(s.task.ID, e.report(r, s, pr, merge)); err != nil {
				return "", err
			}
			for _, c := range s.kids {
				c.state = string(ChildReported)
				if err := e.setChild(r.GoalID, c); err != nil {
					return "", err
				}
			}
		}
		return RunClosing, nil
	case RunClosing:
		for _, s := range ss {
			sts, err := tr.Statuses(s.task.ProjectID)
			if err != nil {
				return "", err
			}
			done := firstDone(sts)
			if done == "" {
				return "", fmt.Errorf("the project of %s has no Done status", s.task.Key)
			}
			for _, c := range s.kids {
				t, err := tr.TaskByKey(c.key)
				if err != nil {
					return "", err
				}
				if err := tr.SetStatus(t.ID, done); err != nil {
					return "", err
				}
				c.state = string(ChildDone)
				if err := e.setChild(r.GoalID, c); err != nil {
					return "", err
				}
			}
			if err := tr.SetStatus(s.task.ID, done); err != nil {
				return "", err
			}
		}
		return RunAnnouncing, nil
	case RunAnnouncing:
		keys := strings.Join(keysOf(ss), ", ")
		how := "through " + pr
		if pr == "" {
			how = fmt.Sprintf("as %s without a pull request (CI mode %s)", short(merge), r.CI)
		}
		if err := e.F.Alert(fmt.Sprintf("%s merged and Done", keys),
			fmt.Sprintf("%s merged %s and Done in the task manager, with every child (run %s).", keys, how, r.GoalID)); err != nil {
			return "", err
		}
		e.F.Close(r.Builder)
		for _, c := range kids {
			if name, _ := e.reviewerOf(r.GoalID, c.key); name != "" {
				e.F.Close(name)
			}
		}
		e.F.PriceWriteBack(r.TaskID) // HM-150: the story's real price to its Taskosaur key; an error is an event, never a stop
		return RunDone, nil
	}
	return "", fmt.Errorf("run %s: no finish step for state %s", r.GoalID, r.State)
}

// finishFailed records the first failure of a step as a warning (once per step) and leaves the step for next tick.
func (e *Engine) finishFailed(r Run, err error) error {
	summary := fmt.Sprintf("finish step %s failed; retried next tick", r.State)
	var n int
	e.State.QueryRow("SELECT count(*) FROM incidents WHERE goal_id=? AND cause=? AND summary=?", r.GoalID,
		string(CauseTaskosaurError), summary).Scan(&n)
	if n > 0 {
		return nil
	}
	_, rerr := e.Record(Incident{GoalID: r.GoalID, Kind: KindWarning, Cause: CauseTaskosaurError, Actor: ActorEngine,
		Summary: summary, Detail: map[string]any{"step": string(r.State), "error": err.Error()}})
	return rerr
}

func firstDone(sts []tsr.Status) string {
	best, pos := "", 0
	for _, s := range sts {
		if s.Category == tsr.CategoryDone && (best == "" || s.Position < pos) {
			best, pos = s.ID, s.Position
		}
	}
	return best
}

// report is the closing comment on a story.
func (e *Engine) report(r Run, s storyInfo, pr, merge string) string {
	var created string
	e.State.QueryRow("SELECT created FROM runs WHERE goal_id=?", r.GoalID).Scan(&created)
	elapsed := "unknown"
	if t, err := time.Parse(tsLayout, created); err == nil {
		elapsed = e.Now().Sub(t).Round(time.Minute).String()
	}
	var b strings.Builder
	switch r.CI {
	case CILocal:
		fmt.Fprintf(&b, "Story run %s merged without a pull request (CI mode local: the local tests passed on this "+
			"machine): merge commit %s. Elapsed since the run started: %s.\n\n", r.GoalID, merge, elapsed)
	case CINone:
		fmt.Fprintf(&b, "Story run %s merged without a pull request and without tests (CI mode none): merge commit %s. "+
			"Nothing was tested before the merge. Elapsed since the run started: %s.\n\n", r.GoalID, merge, elapsed)
	default:
		fmt.Fprintf(&b, "Story run %s merged: pull request %s, merge commit %s. Elapsed since the run started: %s.\n\n", r.GoalID, pr, merge, elapsed)
	}
	b.WriteString("Fix rounds per child:\n")
	for _, c := range s.kids {
		fmt.Fprintf(&b, "- %s: %d\n", c.key, c.rounds)
	}
	return b.String()
}
