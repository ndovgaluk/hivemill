package guard

import "testing"

// HM-154: the deny rules for the fork's top-level entries THIRD_PARTY_TASKOSAUR_LICENSE.md and scripts stop at the
// live checkout: the coder still edits the same names inside its own worktree. QA may edit nothing under worktrees/
// (upstream's rule, unchanged). The reject side is TestLiveCheckoutTrackedEntries, which lists every tracked entry.
func TestForkNewEntriesWritableInWorktree(t *testing.T) {
	deny := rolePermissionSettings(t)["coder"].Permissions.Deny
	for _, tool := range liveEditingTools {
		for _, path := range []string{"worktrees/G-1-T-1/THIRD_PARTY_TASKOSAUR_LICENSE.md", "worktrees/G-1-T-1/scripts/fork-dev.sh"} {
			if livePathDenied(deny, tool, contractLiveHome+"/"+path) {
				t.Errorf("coder: %s wrongly denied for %s", tool, path)
			}
		}
	}
}
