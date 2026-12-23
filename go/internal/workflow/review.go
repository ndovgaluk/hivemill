package workflow

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"factory/go/internal/hm"
)

// Templates and placeholders of a child's review.
const (
	childReviewTemplate        = assetPromptsDir + "/child-review.md"
	childReviewResumedTemplate = assetPromptsDir + "/child-review-resumed.md"
	builderFindingsTemplate    = assetPromptsDir + "/builder-findings.md"

	phChild            = "child"
	phStory            = "story"
	phRound            = "round"
	phMaxRounds        = "max_rounds"
	phBaseSHA          = "base_sha"
	phHeadSHA          = "head_sha"
	phPreviousFindings = "previous_findings"
	phCommits          = "commits"

	findingsHeader = "Findings of round %d, to check first:"
	// reviewKickoff is typed into a fresh reviewer: its whole job is in its prompt file.
	reviewKickoff = "Start the review your prompt describes, and end with the verdict block."
	// reviewNudge is typed once into a reviewer that went idle without a verdict.
	reviewNudge = "Your last message has no verdict block. End your reply with exactly one fenced JSON block " +
		"{\"verdict\": \"pass\" or \"changes\", \"notes\": \"...\"} and nothing after it."
	// counterNudged counts the nudges of one reviewer session (by name).
	counterNudged = "nudged:"
	// reviewerPromptName is the rendered child-review prompt of one child and round, in the goal's prompt folder.
	reviewerPromptName = "review-%s-r%d.md"
)

// Verdicts a reviewer may give.
const (
	verdictPass    = "pass"
	verdictChanges = "changes"
)

// verdictFence opens the verdict block; fenceEnd closes any fence.
const (
	verdictFence = "```json"
	fenceEnd     = "```"
)

// verdict is the reviewer's block.
type verdict struct {
	Verdict string `json:"verdict"`
	Notes   string `json:"notes"`
}

// parseVerdict reads the last fenced JSON block of text, which must end the text. Unknown fields, an unknown verdict,
// changes without notes, or no block give no verdict.
func parseVerdict(text string) (verdict, bool) {
	text = strings.TrimSpace(text)
	i := strings.LastIndex(text, verdictFence)
	if i < 0 || !strings.HasSuffix(text, fenceEnd) {
		return verdict{}, false
	}
	body := strings.TrimSuffix(text[i+len(verdictFence):], fenceEnd)
	if strings.Contains(body, fenceEnd) {
		return verdict{}, false
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(body)))
	dec.DisallowUnknownFields()
	var v verdict
	if err := dec.Decode(&v); err != nil || dec.More() {
		return verdict{}, false
	}
	v.Notes = strings.TrimSpace(v.Notes)
	switch {
	case v.Verdict == verdictPass:
	case v.Verdict == verdictChanges && v.Notes != "":
	default:
		return verdict{}, false
	}
	return v, true
}

// keepReviewer reports whether workflow_reviewer is keep, read when a review starts (the owner may switch it mid-run).
func (e *Engine) keepReviewer() bool {
	return e.F.Cfg(hm.WorkflowReviewerKey) == hm.WorkflowReviewerKeep
}

// reviewerOf is the reviewer name and session id recorded for a child.
func (e *Engine) reviewerOf(goal, child string) (name, sid string) {
	e.State.QueryRow("SELECT COALESCE(reviewer, ''), COALESCE(reviewer_sid, '') FROM children WHERE goal_id=? AND child_key=?",
		goal, child).Scan(&name, &sid)
	return
}

// advanceReview keeps one review going per run: it watches the child under review, or starts a reviewer for the first
// child waiting. It reports whether the run was stopped.
func (e *Engine) advanceReview(r Run, kids []childRow) (bool, error) {
	for i := range kids {
		if kids[i].state == string(ChildReviewing) {
			stopped, err := e.checkReviewer(r, &kids[i])
			if err != nil || stopped || kids[i].state == string(ChildReviewing) {
				return stopped, err
			}
			break // its review ended: the next child (or this one again) starts below
		}
	}
	for i := range kids {
		if kids[i].state == string(ChildInReview) {
			return false, e.startReview(r, &kids[i], false)
		}
	}
	return false, nil
}

// previousFindings is "" in round 1, else each earlier round's notes under its header (kept in the review-changes
// incidents), so a fresh reviewer has what a kept one remembers.
func (e *Engine) previousFindings(goal, child string) (string, error) {
	rows, err := e.State.Query(`SELECT COALESCE(round, 0), detail FROM incidents WHERE goal_id=? AND child_key=? AND cause=?
		ORDER BY id`, goal, child, string(CauseReviewChanges))
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var parts []string
	for rows.Next() {
		var round int
		var raw string
		if err := rows.Scan(&round, &raw); err != nil {
			return "", err
		}
		var d struct {
			Notes string `json:"notes"`
		}
		json.Unmarshal([]byte(raw), &d)
		parts = append(parts, fmt.Sprintf(findingsHeader, round)+"\n\n"+strings.TrimSpace(d.Notes))
	}
	return strings.Join(parts, "\n\n"), rows.Err()
}

// lastFindings is the notes of the child's last changes-requested round, "" for none.
func (e *Engine) lastFindings(goal, child string) (string, error) {
	var raw string
	err := e.State.QueryRow(`SELECT detail FROM incidents WHERE goal_id=? AND child_key=? AND cause=? ORDER BY id DESC LIMIT 1`,
		goal, child, string(CauseReviewChanges)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var d struct {
		Notes string `json:"notes"`
	}
	json.Unmarshal([]byte(raw), &d)
	return d.Notes, nil
}

// commitsText is one line per commit, "{full hash} {subject}", oldest first; round 0 shows all of the child's commits.
func (e *Engine) commitsText(goal, child string, round int) (string, error) {
	cs, err := e.commitsOf(goal, child, round)
	if err != nil {
		return "", err
	}
	var lines []string
	for _, c := range cs {
		lines = append(lines, c.sha+" "+c.subject)
	}
	return strings.Join(lines, "\n"), nil
}

// startReview starts the reviewer of a child that is In Review: in keep mode a later round resumes the child's last
// reviewer session, falling back to a fresh one with a warning; otherwise (and always with fresh) a fresh session with
// the rendered prompt.
func (e *Engine) startReview(r Run, c *childRow, fresh bool) error {
	round := c.rounds + 1
	shown := round
	if round == 1 {
		shown = 0 // round 1 shows every commit of the child
	}
	commits, err := e.commitsText(r.GoalID, c.key, shown)
	if err != nil {
		return err
	}
	prev, err := e.previousFindings(r.GoalID, c.key)
	if err != nil {
		return err
	}
	clone, _, _, err := e.F.Checkout(r.TaskID)
	if err != nil {
		return err
	}
	values := map[string]string{phGoal: r.GoalID, phTask: r.TaskID, phChild: c.key, phStory: c.story,
		phRound: strconv.Itoa(round), phMaxRounds: strconv.Itoa(e.lim(hm.BIWorkflowFixRounds)), phBaseSHA: c.base, phHeadSHA: c.head,
		phPreviousFindings: prev, phCommits: commits}
	if oldName, oldSID := e.reviewerOf(r.GoalID, c.key); !fresh && e.keepReviewer() && round > 1 {
		why := "no session id is recorded for it"
		if oldSID != "" {
			tmpl, err := template(childReviewResumedTemplate)
			if err != nil {
				return err
			}
			text, err := fill(childReviewResumedTemplate, tmpl, values, phPreviousFindings)
			if err != nil {
				return err
			}
			sid, serr := e.F.Start(r.TaskID, hm.Launch{Role: hm.WorkflowLaunchReviewer, SessRole: hm.WorkflowSessReview,
				Name: oldName, Cwd: clone, PromptFile: e.reviewerPromptPath(r.GoalID, c.key, round-1), Kickoff: text, Resume: oldSID})
			if serr == nil {
				return e.markReviewing(r, c, oldName, sid)
			}
			why = "the resume was refused: " + serr.Error()
		}
		e.Record(Incident{GoalID: r.GoalID, ChildKey: c.key, Kind: KindWarning, Cause: CauseReviewerResumeFallback,
			Actor: ActorEngine, Round: round, Summary: fmt.Sprintf("kept reviewer %s not resumed (%s); this review runs fresh",
				oldName, firstLine(why)), Detail: map[string]any{"agent": oldName, "why": why}})
	}
	name := hm.WorkflowReviewerName(c.key, round)
	values[phAgent] = name
	tmpl, err := template(childReviewTemplate)
	if err != nil {
		return err
	}
	text, err := fill(childReviewTemplate, tmpl, values, phPreviousFindings)
	if err != nil {
		return err
	}
	prompt := e.reviewerPromptPath(r.GoalID, c.key, round)
	if err := os.MkdirAll(filepath.Dir(prompt), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(prompt, []byte(text), 0o600); err != nil {
		return err
	}
	var sid string
	ok, err := e.spawnRetried(r, name, func() error {
		var serr error
		sid, serr = e.F.Start(r.TaskID, hm.Launch{Role: hm.WorkflowLaunchReviewer, SessRole: hm.WorkflowSessReview, Name: name,
			Cwd: clone, PromptFile: prompt, Kickoff: reviewKickoff})
		return serr
	})
	if err != nil || !ok {
		return err
	}
	return e.markReviewing(r, c, name, sid)
}

func (e *Engine) reviewerPromptPath(goal, child string, round int) string {
	return filepath.Join(e.Env.StateDir(), promptDir, goal, fmt.Sprintf(reviewerPromptName, strings.ToLower(child), round))
}

func (e *Engine) markReviewing(r Run, c *childRow, name, sid string) error {
	c.state = string(ChildReviewing)
	if _, err := e.counter(r.GoalID, counterNudged+name, 0, true); err != nil {
		return err
	}
	_, err := e.State.Exec("UPDATE children SET state=?, reviewer=?, reviewer_sid=?, updated=? WHERE goal_id=? AND child_key=?",
		c.state, name, sid, e.Now().Format(tsLayout), r.GoalID, c.key)
	return err
}

// checkReviewer watches the reviewer of a child under review. While it works nothing happens; when it is idle or has
// ended, the verdict is read from the last assistant text of exactly the recorded session id. Without one: an idle
// reviewer is nudged once; a second silent stop (or an end) closes it and the child waits for a new reviewer; the
// MaxSilentReviewerEnds-th silent reviewer stops the run.
func (e *Engine) checkReviewer(r Run, c *childRow) (bool, error) {
	name, sid := e.reviewerOf(r.GoalID, c.key)
	if name == "" {
		return false, nil
	}
	alive, known := e.F.Alive(name)
	idle, _ := e.F.Idle(name)
	if !known || (alive && !idle) {
		return false, nil // still reviewing, or the terminals cannot be listed
	}
	if v, ok := parseVerdict(e.F.LastText(sid)); ok && sid != "" {
		e.F.Close(name)
		return e.recordVerdict(r, *c, name, v)
	}
	if alive {
		n, err := e.counter(r.GoalID, counterNudged+name, 0, false)
		if err != nil {
			return false, err
		}
		if n == 0 {
			if err := e.F.Prompt(name, reviewNudge); err != nil {
				return false, err
			}
			_, err = e.counter(r.GoalID, counterNudged+name, 1, false)
			return false, err
		}
	}
	e.F.Close(name)
	inc := Incident{GoalID: r.GoalID, ChildKey: c.key, Kind: KindWarning, Cause: CauseReviewerEndedSilently,
		Actor: name, Round: c.rounds + 1, BaseSHA: c.base, HeadSHA: c.head,
		Summary: fmt.Sprintf("reviewer %s stopped without a verdict", name), Detail: map[string]any{"agent": name, "session": sid}}
	n, err := e.countSince(r.GoalID, c.key, CauseReviewerEndedSilently)
	if err != nil {
		return false, err
	}
	c.state = string(ChildInReview) // the next tick starts a new reviewer
	if err := e.setChild(r.GoalID, *c); err != nil {
		return false, err
	}
	if n+1 >= e.lim(hm.BIWorkflowSilentMax) {
		inc.Kind = KindEscalation
		q := fmt.Sprintf("Story run %s: %d reviewers of %s stopped without a verdict (the last: %s). The run is stopped. "+
			"Look at their sessions, then %s %s --goal %s.", r.GoalID, n+1, c.key, name, Bin, cmdResume, r.GoalID)
		return true, e.stopRun(r, inc, q)
	}
	_, err = e.Record(inc)
	return false, err
}

// recordVerdict records one reviewer's verdict: a comment with the notes and the "reviewed by agent" mark in
// Taskosaur, then reviewed, or fixing with the findings typed to the builder, or after MaxFixRounds stuck with the run
// stopped. The engine's own state comes first, then the outside effects through the pending queue, each done once.
func (e *Engine) recordVerdict(r Run, c childRow, reviewer string, v verdict) (bool, error) {
	round := c.rounds + 1
	pass := v.Verdict == verdictPass
	said := "pass"
	if !pass {
		said = "changes requested"
	}
	header := fmt.Sprintf("Review of %s, round %d of %d: %s (reviewer %s, commits %s..%s)", c.key, round, e.lim(hm.BIWorkflowFixRounds),
		said, reviewer, short(c.base), short(c.head))
	queue := func() error {
		if err := e.addPending(r.GoalID, c.key, pendingComment, pendingPayload{Key: c.key, Text: header + "\n\n" + v.Notes}); err != nil {
			return err
		}
		return e.addPending(r.GoalID, c.key, pendingMark, pendingPayload{Key: c.key, Agent: reviewer, Ref: c.head, Passed: pass})
	}
	if pass {
		c.state = string(ChildReviewed)
		if err := e.setChild(r.GoalID, c); err != nil {
			return false, err
		}
		return false, queue()
	}
	builderLive, _ := e.F.Alive(r.Builder)
	before, err := e.lastFindings(r.GoalID, c.key) // read before this round's incident is recorded
	if err != nil {
		return false, err
	}
	c.rounds = round
	c.state = string(ChildFixing)
	if round >= e.lim(hm.BIWorkflowFixRounds) {
		c.state = string(ChildStuck)
	}
	if err := e.setChild(r.GoalID, c); err != nil {
		return false, err
	}
	if _, err := e.Record(Incident{GoalID: r.GoalID, ChildKey: c.key, Kind: KindRejection, Cause: CauseReviewChanges,
		Actor: reviewer, Round: round, BaseSHA: c.base, HeadSHA: c.head, Summary: header,
		Detail: map[string]any{"notes": v.Notes, "reviewer": reviewer, "task_id": r.TaskID, "builder_live": builderLive}}); err != nil {
		return false, err
	}
	if err := queue(); err != nil {
		return false, err
	}
	if round >= e.lim(hm.BIWorkflowFixRounds) {
		if err := e.runPending(r); err != nil { // the comment and the mark go out before the run stops
			return false, err
		}
		all, err := e.previousFindings(r.GoalID, c.key)
		if err != nil {
			return false, err
		}
		q := fmt.Sprintf("Story run %s: child %s got changes requested %d times. The run is stopped; nothing more is built "+
			"or reviewed until %s %s --goal %s (which resets its rounds). The findings of every round (also comments on "+
			"%s):\n\n%s", r.GoalID, c.key, round, Bin, cmdResume, r.GoalID, c.key, all)
		return true, e.stopRun(r, Incident{ChildKey: c.key, Kind: KindEscalation, Cause: CauseRoundLimit, Actor: ActorEngine,
			Round: round, Summary: fmt.Sprintf("%s: %d rounds of changes", c.key, round)}, q)
	}
	if was, now, same := hm.ForkSameReason([]string{before}, []string{v.Notes}); same && before != "" {
		if err := e.runPending(r); err != nil {
			return false, err
		}
		q := fmt.Sprintf("Story run %s: child %s was rejected twice for the same reason (round %d). The run is stopped "+
			"until %s %s --goal %s. Before:\n%s\n\nNow:\n%s", r.GoalID, c.key, round, Bin, cmdResume, r.GoalID, was, now)
		return true, e.stopRun(r, Incident{ChildKey: c.key, Kind: KindEscalation, Cause: CauseSameReason, Actor: ActorEngine,
			Round: round, Summary: fmt.Sprintf("%s: the same reason twice", c.key)}, q)
	}
	tmpl, err := template(builderFindingsTemplate)
	if err != nil {
		return false, err
	}
	text, err := fill(builderFindingsTemplate, tmpl, map[string]string{phChild: c.key, phRound: strconv.Itoa(round),
		phMaxRounds: strconv.Itoa(e.lim(hm.BIWorkflowFixRounds))})
	if err != nil {
		return false, err
	}
	return false, e.addPending(r.GoalID, c.key, pendingPrompt, pendingPayload{To: r.Builder, Text: text})
}
