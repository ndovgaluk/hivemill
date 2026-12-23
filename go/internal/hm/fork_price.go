package hm

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// The price of a run (docs/fork-price-limits.md, HM-147): its cost limit is the price of the Taskosaur size it is
// linked to, one setting per size. A story is measured as a whole: the sum over every session of its goal. Reaching it
// holds the run with a question for the owner instead of failing it; the owner's raise (`hivemill task budget`) lets it
// continue on its branch and PR.

const (
	ForkPriceXSKey = "fork_price_xs"
	ForkPriceSKey  = "fork_price_s"
	ForkPriceMKey  = "fork_price_m"
	ForkPriceLKey  = "fork_price_l"
	ForkPriceXLKey = "fork_price_xl"

	// The unit a price is measured on.
	ForkPriceUnitStory = "story"
	ForkPriceUnitTask  = "task"

	forkPriceMin = 1
	forkPriceMax = 100000

	// forkPriceHoldPrefix starts the hold reason, so the raise finds the run it holds.
	forkPriceHoldPrefix = "price of size "
	forkPriceResumeNote = "The run was held at the price of its Taskosaur size; the owner raised the limit. Continue the branch " +
		"and PR, finish only what the criteria still need and push early."
)

// ForkPriceKeys maps each Taskosaur size to its price setting.
var ForkPriceKeys = map[string]string{TsrSizeXS: ForkPriceXSKey, TsrSizeS: ForkPriceSKey, TsrSizeM: ForkPriceMKey,
	TsrSizeL: ForkPriceLKey, TsrSizeXL: ForkPriceXLKey}

var forkPriceDefaults = map[string]int{TsrSizeXS: 40, TsrSizeS: 50, TsrSizeM: 80, TsrSizeL: 120, TsrSizeXL: 200}

// The ceiling takes over from the separate judge budget and the retry headroom rule.
var forkPriceOffKeys = []string{"judge_budget_usd", "retry_min_headroom_pct"}

const forkCfgOff = "off"

// ForkUpstreamDefaults are upstream's values of the defaults the fork changes, for the test binaries of upstream's tests.
var ForkUpstreamDefaults = map[string]string{}

func init() {
	for _, size := range TsrSizes {
		key := ForkPriceKeys[size]
		Defaults[key] = strconv.Itoa(forkPriceDefaults[size])
		ForkRegisterSetting(ForkSetting{Key: key, Group: forkGroupPrice, Label: "Price of size " + size + " (USD)",
			Help: "The cost limit of a run whose Taskosaur story or task has size " + size + ". A story counts every session " +
				"of its goal. Reaching it holds the run and asks you. A change applies to runs started after it.",
			Kind: ForkInt, Min: forkPriceMin, Max: forkPriceMax})
	}
	for _, k := range forkPriceOffKeys {
		ForkUpstreamDefaults[k] = Defaults[k]
		Defaults[k] = forkCfgOff
	}
}

// forkPrice is the price that applies to a task: its link row, the size and the unit.
type forkPrice struct {
	USD        float64
	Size, Unit string
	link       TsrLink
}

// forkPriceOf finds the link that prices task: the goal's story link (unit story), else the task's own (unit task).
// ok is false with no such link, or no known size.
func (r *Runner) forkPriceOf(task string) (forkPrice, bool) {
	s, err := r.forkSQLite()
	if err != nil {
		return forkPrice{}, false
	}
	t, err := r.Store.Task(task)
	if err != nil {
		return forkPrice{}, false
	}
	sized := func(ls []TsrLink, kind, unit string) (forkPrice, bool) {
		for _, l := range ls {
			if slices.Contains(TsrSizes, l.Size) && (kind == "" || l.Kind == kind) {
				return forkPrice{USD: r.forkPriceSetting(l.Size), Size: l.Size, Unit: unit, link: l}, true
			}
		}
		return forkPrice{}, false
	}
	if t.Goal != "" {
		if ls, err := s.ForkTsrLinksOfGoal(t.Goal); err == nil {
			if p, ok := sized(ls, TsrKindStory, ForkPriceUnitStory); ok {
				return p, true
			}
		}
	}
	if ls, err := s.ForkTsrLinksOfTask(task); err == nil {
		return sized(ls, "", ForkPriceUnitTask)
	}
	return forkPrice{}, false
}

func (r *Runner) forkPriceSetting(size string) float64 {
	n, err := strconv.Atoi(strings.TrimSpace(r.Store.Cfg(ForkPriceKeys[size])))
	if err != nil || n < forkPriceMin || n > forkPriceMax {
		n = forkPriceDefaults[size]
	}
	return float64(n)
}

// ForkPriceLimit is the price of task's size and its unit; not ok without a sized link (upstream's limit applies).
// The price is kept with the link row for the run it was first read for: a story keeps one for its goal, a task one
// per attempt, so a setting change reaches the next run and not a running one.
func (r *Runner) ForkPriceLimit(task string) (usd float64, unit string, ok bool) {
	p, ok := r.forkPriceOf(task)
	if !ok {
		return 0, "", false
	}
	runKey := ForkPriceUnitStory
	if p.Unit == ForkPriceUnitTask {
		run, _ := r.Store.Run(task)
		if run == nil {
			return p.USD, p.Unit, true // no run yet: nothing to keep it for
		}
		runKey = run.Dispatched
	}
	if p.link.PriceRun == runKey && p.link.Price > 0 {
		return p.link.Price, p.Unit, true
	}
	if s, err := r.forkSQLite(); err == nil {
		_, _ = s.db.Exec(`UPDATE `+forkTsrTable+` SET `+forkTsrColPrice+`=?, `+forkTsrColPriceRun+`=? WHERE key=? AND goal=? AND task=?`,
			p.USD, runKey, p.link.Key, p.link.Goal, p.link.Task)
	}
	return p.USD, p.Unit, true
}

// forkTaskLimitBase is taskLimit's base (seam S102): the price of the task's size, else task_budget_usd. The owner's own
// task budget still raises it.
func (r *Runner) forkTaskLimitBase(task string) (float64, bool) {
	if usd, _, ok := r.ForkPriceLimit(task); ok {
		return usd, true
	}
	return cfgFloat(r.Store, "task_budget_usd")
}

// forkStorySpend is taskSpendOf for a task priced as a story (seam S103): every session of every task of its goal,
// builder, reviewers and judge alike, counts as spend. ok is false for any other task.
func (r *Runner) forkStorySpend(task string) (taskSpend, bool) {
	p, ok := r.forkPriceOf(task)
	if !ok || p.Unit != ForkPriceUnitStory {
		return taskSpend{}, false
	}
	ids, roles, err := r.forkPriceSessions(p, task)
	if err != nil {
		return taskSpend{err: err}, true
	}
	var sp taskSpend
	for sid, v := range SessionCosts(r.Env.UserHome, ids) {
		sp.Coding += v
		if judgeSession(roles[sid]) {
			sp.Judge += v
		}
	}
	return sp, true
}

// forkPriceHold holds a run that reached the price of its size, instead of failing it (seam S104 in overBudget): its
// work, branch and PR stay, and the owner is asked once. false: the run is not priced by size (upstream fails it).
func (r *Runner) forkPriceHold(run *Run, spent, limit float64) bool {
	p, ok := r.forkPriceOf(run.Task)
	if !ok || run.Eval {
		return false
	}
	why := fmt.Sprintf("%s%s reached: $%.2f of $%.2f (%s)", forkPriceHoldPrefix, p.Size, spent, limit, p.Unit)
	r.hold(run, why)
	if err := r.Store.PutRun(run); err != nil {
		r.printf("%s: cannot save the price hold: %v\n", run.Task, err)
		return true
	}
	q := fmt.Sprintf("%s is held for you: %s. Its work stays on its branch and PR %s. To continue, raise its limit "+
		"(`hivemill task budget %s USD --owner-words ...`); to stop, stop the goal.", run.Task, why, or(run.PRURL, "-"), run.Task)
	if s, err := r.sq(); err == nil {
		id, created, err := s.AddAsk(Ask{Ref: heldRef(run), Project: run.Project, Goal: run.Goal, Task: run.Task, Question: q, AskedBy: "runner", To: AskToOwner})
		switch {
		case err != nil:
			r.printf("%s: cannot file the price question: %v\n", run.Task, err)
		case created:
			_ = r.Log.Emit("ask.added", nil, Event{Project: run.Project, Data: map[string]any{"id": id, "by": "runner", "task": run.Task}})
		}
	}
	r.ownerAlert("hivemill-price-limit", q)
	r.endSessions(run)
	r.closeSessions(run)
	return true
}

// forkPriceResume continues a run held at its price once the owner raised the task's limit (seam S105 in
// SetTaskBudget): the hold becomes a budget stop and the task is retried in place on its branch and PR.
func (r *Runner) forkPriceResume(task string) {
	run, err := r.Store.Run(task)
	if err != nil || run == nil || run.State != Held || !strings.HasPrefix(run.MergeHold, forkPriceHoldPrefix) {
		return
	}
	run.State, run.FailKind, run.FailReason, run.Ended = Failed, reasonBudget, "budget: "+run.MergeHold, nowISO()
	if err := r.Store.PutRun(run); err != nil {
		r.printf("%s: cannot release the price hold: %v\n", task, err)
		return
	}
	if out, err := r.retryTaskH(task, forkPriceResumeNote, false, true); err != nil {
		r.printf("%s: price raised: no retry: %v\n", task, err)
	} else {
		r.printf("%s: price raised: %s", task, out)
	}
}
