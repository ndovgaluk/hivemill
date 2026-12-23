package hm

// In local CI mode nothing waits for a pending GitHub run on the base branch (docs/fork-gates.md, HM-125; owner
// decision F6): a red run still holds, and so does unknown (a failed GitHub read: fail closed).

// main's push-run states as mainRun returns them (upstream spells them inline)
const (
	forkMainGreen   = "green"
	forkMainRed     = "red"
	forkMainPending = "pending"
	forkMainNone    = "none"
	forkMainUnknown = "unknown"
)

// forkLocalMainRun is the base run's state the merge decision reads (seam S72 in gatherMerge).
func forkLocalMainRun(none bool, mainRun string) string {
	if none && mainRun == forkMainPending {
		return forkMainNone
	}
	return mainRun
}
