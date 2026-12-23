package workflow

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// A child's commits are recorded when the builder says the child is In Review (`hivemill-workflow tsr status CHILD
// in_review` in its clone), not when the tick notices it: by then the builder may have pushed the next child (HM-35
// finding 1).

// errNotReady is a refusal of the builder's in_review: nothing was stored or moved.
type errNotReady struct{ msg string }

func (e errNotReady) Error() string { return e.msg }

// storedCommit is one row of child_commits.
type storedCommit struct {
	sha, subject string
	round        int
}

type commit struct{ sha, subject string }

// gitFieldSep separates hash and subject in the log lines recordInReview reads.
const gitFieldSep = "\x1f"

// recordInReview checks the builder's clone and stores the child's new commits for its current round. It is safe to
// run again after a failure later on (moving the task): commits already stored for this round count.
func (e *Engine) recordInReview(r Run, child childRow) error {
	wt, branch, base, err := e.F.Checkout(r.TaskID)
	if err != nil {
		return err
	}
	g := e.F.Git
	if dirty, err := g(wt, "status", "--porcelain", "--untracked-files=no"); err != nil {
		return err
	} else if dirty != "" {
		return errNotReady{"the clone has uncommitted changes: commit and push first"}
	}
	if _, err := g(wt, "fetch", "-q", "origin", "+refs/heads/"+branch+":refs/remotes/origin/"+branch,
		"+refs/heads/"+base+":refs/remotes/origin/"+base); err != nil {
		return err
	}
	head, err := g(wt, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if remote, err := g(wt, "rev-parse", "refs/remotes/origin/"+branch); err != nil || remote != head {
		return errNotReady{fmt.Sprintf("HEAD is not origin/%s: commit and push first", branch)}
	}
	start, err := g(wt, "merge-base", "refs/remotes/origin/"+base, "HEAD")
	if err != nil {
		return err
	}
	out, err := g(wt, "log", "--reverse", "--format=%H%x1f%s", start+"..HEAD")
	if err != nil {
		return err
	}
	round := child.rounds + 1
	known, err := e.commitsOf(r.GoalID, child.key, 0)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, c := range known {
		seen[c.sha] = true
	}
	var fresh []commit
	for _, l := range strings.Split(out, "\n") {
		p := strings.SplitN(l, gitFieldSep, 2)
		if len(p) == 2 && keyIn(p[1], child.key) && !seen[p[0]] {
			fresh = append(fresh, commit{sha: p[0], subject: p[1]})
		}
	}
	thisRound, err := e.commitsOf(r.GoalID, child.key, round)
	if err != nil {
		return err
	}
	if len(fresh) == 0 && len(thisRound) == 0 {
		return errNotReady{fmt.Sprintf("no commit names %s: put the key in each of its commit subjects", child.key)}
	}
	from := child.base // read before the transaction: workflow.db has one connection, which the transaction holds
	if from == "" {
		from = e.previousHead(r.GoalID, child.key, start)
	}
	tx, err := e.State.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var pos int
	tx.QueryRow("SELECT COALESCE(max(position), 0) FROM child_commits WHERE goal_id=?", r.GoalID).Scan(&pos)
	for _, c := range fresh {
		pos++
		if _, err := tx.Exec("INSERT INTO child_commits VALUES(?,?,?,?,?,?)", r.GoalID, child.key, c.sha, c.subject,
			round, pos); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("UPDATE children SET base_sha=?, head_sha=?, updated=? WHERE goal_id=? AND child_key=?",
		from, head, e.Now().Format(tsLayout), r.GoalID, child.key); err != nil {
		return err
	}
	return tx.Commit()
}

// previousHead is the head of the child before this one in run order, or start for the first.
func (e *Engine) previousHead(goal, child, start string) string {
	var head string
	err := e.State.QueryRow(`SELECT COALESCE(head_sha, '') FROM children WHERE goal_id=?1 AND position <
		(SELECT position FROM children WHERE goal_id=?1 AND child_key=?2) ORDER BY position DESC LIMIT 1`, goal, child).Scan(&head)
	if err != nil || head == "" {
		return start
	}
	return head
}

// commitsOf lists a child's stored commits in order; round 0 means all rounds.
func (e *Engine) commitsOf(goal, child string, round int) ([]storedCommit, error) {
	rows, err := e.State.Query(`SELECT sha, subject, round FROM child_commits WHERE goal_id=? AND child_key=?
		AND (?3 = 0 OR round = ?3) ORDER BY position`, goal, child, round)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []storedCommit
	for rows.Next() {
		var c storedCommit
		if err := rows.Scan(&c.sha, &c.subject, &c.round); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// keyIn reports whether a commit subject names key as a whole key (HM-1 is not in HM-12).
func keyIn(subject, key string) bool {
	re := regexp.MustCompile(`(?i)(^|[^A-Za-z0-9-])` + regexp.QuoteMeta(key) + `($|[^0-9])`)
	return re.MatchString(subject)
}

// counter reads and changes a per-run counter (spawn refusals, ...); add 0 reads, reset sets 0.
func (e *Engine) counter(goal, name string, add int, reset bool) (int, error) {
	if reset {
		_, err := e.State.Exec("DELETE FROM counters WHERE goal_id=? AND name=?", goal, name)
		return 0, err
	}
	if add != 0 {
		if _, err := e.State.Exec(`INSERT INTO counters VALUES(?,?,?) ON CONFLICT(goal_id, name) DO UPDATE SET
			value = value + excluded.value`, goal, name, add); err != nil {
			return 0, err
		}
	}
	var v int
	err := e.State.QueryRow("SELECT value FROM counters WHERE goal_id=? AND name=?", goal, name).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return v, err
}
