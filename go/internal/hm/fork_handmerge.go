package hm

import (
	"fmt"
	"strings"
)

// A pull request merged by hand on GitHub closes its task as upstream does; the fork records that it was a hand merge
// and checks that the merge commit is on the base branch (docs/fork-gates.md, HM-126; owner decision F5). A failed
// check warns the owner; it never refuses and never changes what finish does.

const (
	forkHandMergeEvent   = "fork.hand_merge" // events.jsonl
	forkHandMergeAction  = "hand-merge"      // DB event on the task
	forkHandMergeAlert   = "hand-merge-unverified"
	forkHandMergeMeta    = "fork_hand_merge_alert:" // meta key prefix: task and reason code of an alert already raised
	forkOwnerAlertEvent  = "owner.alert"
	forkHMEntity         = "task" // the DB event's entity
	forkHMKeyPR          = "pr"
	forkHMKeySHA         = "merge_sha"
	forkHMKeyVerified    = "verified"
	forkHMKeyWhy         = "why"
	forkHMKeyAlertErr    = "alert_error"
	forkHMKeyKind        = "kind"
	forkHMKeyText        = "text"
	forkCompareIdentical = "identical" // GitHub compare status: the merge commit is the base's head
	forkCompareBehind    = "behind"    // or an ancestor of it
	// reason codes (the alert's dedupe) and their texts
	forkHMOnBase      = "on-base"
	forkHMNoCommit    = "no-merge-commit"
	forkHMReadFailed  = "read-failed"
	forkHMNotOnBase   = "not-on-base"
	forkHMWhyOnBase   = "the merge commit is on %s"
	forkHMWhyNoCommit = "GitHub names no merge commit for the PR"
	forkHMWhyRead     = "cannot read GitHub's compare of %s and the merge commit: %s"
	forkHMWhyNotOn    = "the merge commit is not on %s (GitHub compare says %s)"
	forkHMAlertText   = "%s: PR merged by hand on GitHub and closed as done, but its merge could not be verified: %s"
)

// forkNoteMerge records a hand merge (seam S73 in finish). byRunner is a merge the runner made: its own, an owner's
// `hivemill merge` or a boss merge (all go through mergeNow with run.Car set); those are not recorded.
func (r *Runner) forkNoteMerge(run *Run, pr *PR, byRunner bool) {
	if byRunner {
		return
	}
	sha, code, why := "", forkHMNoCommit, forkHMWhyNoCommit
	if pr.MergeCommit != nil && pr.MergeCommit.Oid != "" {
		sha = pr.MergeCommit.Oid
		code, why = r.forkMergeOnBase(run, sha)
	}
	verified := code == forkHMOnBase
	data := map[string]any{forkHMKeyPR: run.PRURL, forkHMKeySHA: sha, forkHMKeyVerified: verified, forkHMKeyWhy: why}
	if !verified {
		if err := r.forkHandMergeAlert(run, code, why); err != nil {
			data[forkHMKeyAlertErr] = err.Error() // recorded, never printed: finish's output stays upstream's
		}
	}
	_ = r.Log.Emit(forkHandMergeEvent, run, Event{Data: data})
	_ = r.Store.Event(r.actor(), forkHMEntity, run.Task, forkHandMergeAction, fmt.Sprintf("@%.8s verified=%v: %s", sha, verified, why))
}

// forkMergeOnBase asks GitHub, through the runner's gh tool, whether sha is on the base branch.
func (r *Runner) forkMergeOnBase(run *Run, sha string) (code, why string) {
	rc, out, errs := r.Tools.GH("", "api", "repos/"+strings.ToLower(run.Repo)+"/compare/"+run.Base+"..."+sha, "--jq", ".status")
	if rc != 0 {
		return forkHMReadFailed, fmt.Sprintf(forkHMWhyRead, run.Base, firstLine(or(errs, fmt.Sprintf("exit %d", rc))))
	}
	switch s := strings.TrimSpace(out); s {
	case forkCompareIdentical, forkCompareBehind:
		return forkHMOnBase, fmt.Sprintf(forkHMWhyOnBase, run.Base)
	default:
		return forkHMNotOnBase, fmt.Sprintf(forkHMWhyNotOn, run.Base, s)
	}
}

// forkHandMergeAlert tells the owner once per task and reason. Not ReplaceAlert: that closes the open rows of the kind
// for other tasks, and each task's unverified merge stays open on its own.
func (r *Runner) forkHandMergeAlert(run *Run, code, why string) error {
	key := forkHandMergeMeta + run.Task + ":" + code
	if r.Store.Meta(key) != "" {
		return nil
	}
	text := fmt.Sprintf(forkHMAlertText, run.Task, why)
	if err := r.Store.AlertFeed(forkHandMergeAlert, run.Task, run.PRURL); err != nil {
		return err // not marked: the next finish of this task tries again
	}
	_ = r.Store.SetMeta(key, nowISO())
	_ = r.Log.Emit(forkOwnerAlertEvent, run, Event{Data: map[string]any{forkHMKeyKind: forkHandMergeAlert, forkHMKeyText: truncate(text, 500)}})
	r.ownerAlert(forkHandMergeAlert, text)
	return nil
}
