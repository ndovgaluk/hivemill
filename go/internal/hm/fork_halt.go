package hm

import (
	"fmt"
	"time"
)

// The urgent stop of the whole factory (docs/fork-stop-and-pause.md "Factory", HM-113): halt records what was on, then
// drains, stops every active run, the planner and the boss; start restores exactly that. While halted, the functions
// that would start work again refuse (forkHaltedErr, seams in SetDrain, SetProjectDrain, PlannerStart, BossStart and
// retryTaskH), so no command, console form or automatic step lifts it but `hivemill start`.

const (
	forkMetaOn      = "on"
	forkMetaPlanner = "planner"
)

// ForkHalted is the factory's halt record, nil when it is not halted (or the store is not the factory database).
func (r *Runner) ForkHalted() *ForkHoldRow {
	s, ok := r.Store.(*SQLite)
	if !ok {
		return nil
	}
	h, _ := s.ForkHold(HoldScopeFactory, HoldScopeFactory)
	return h
}

// forkHaltedErr refuses a start while the factory is halted.
func (r *Runner) forkHaltedErr() error {
	if h := r.ForkHalted(); h != nil {
		return fmt.Errorf("%w: the factory is halted (%s): `hivemill start` lifts it", ErrRefused, h.Reason)
	}
	return nil
}

// forkStepFailed prints a failed step of halt or start; the other steps still run.
func (r *Runner) forkStepFailed(step string, err error, failed *int) {
	if err != nil {
		r.printf("%s: failed: %v\n", step, err)
		*failed++
	}
}

// ForkHalt halts the factory. The record is written before anything stops, so a halt cut short still refuses starts.
func (r *Runner) ForkHalt(reason, actor string) error {
	s, err := r.forkSQLite()
	if err != nil {
		return err
	}
	if h := r.ForkHalted(); h != nil {
		return fmt.Errorf("%w: the factory is halted already, since %s by %s (%s): `hivemill start` lifts it", ErrRefused, h.Since, h.By, h.Reason)
	}
	h := ForkHoldRow{Scope: HoldScopeFactory, ID: HoldScopeFactory, Hold: HoldHalted, Reason: forkReason(reason, "halt"),
		Since: s.now(), By: forkActor(actor),
		Stopped: ForkStopped{DrainWas: r.Draining(), PlannerWas: r.Store.Meta(forkMetaPlanner) == forkMetaOn, BossWas: r.bossOn()}}
	if err := s.ForkSetHold(h); err != nil {
		return err
	}
	failed := 0
	r.forkStepFailed("drain", r.SetDrain(true), &failed)
	runs, err := r.Store.Runs()
	if err != nil {
		return err
	}
	for _, x := range runs {
		if !Active(x.State) {
			continue
		}
		if err := r.Stop(x.Task); err != nil {
			r.forkStepFailed(x.Task, err, &failed)
			continue
		}
		r.printf("%s stopped (branch and PR kept)\n", x.Task)
		if g, _ := s.ForkHold(HoldScopeGoal, x.Goal); g == nil { // a held goal's runs come back with its resume
			h.Stopped.Tasks = append(h.Stopped.Tasks, x.Task)
			r.forkStepFailed("record", s.ForkSetHold(h), &failed)
		}
	}
	if n := len(r.ForkCloseWorkflowSessions("")); n > 0 { // the story-run engine's sessions have no run to stop
		r.printf("%d story-run session(s) closed\n", n)
	}
	r.forkStepFailed(forkMetaPlanner, r.PlannerStop(), &failed)
	r.forkStepFailed(BossName, r.BossStop(), &failed)
	_ = r.Log.Emit(EvFactoryHalt, nil, Event{Data: map[string]any{"reason": h.Reason, "by": h.By, "stopped": h.Stopped.Tasks,
		"drain_was": h.Stopped.DrainWas, "planner_was": h.Stopped.PlannerWas, "boss_was": h.Stopped.BossWas}})
	r.printf("factory halted: %d run(s) stopped, %d step(s) failed; `hivemill start` restores it\n", len(h.Stopped.Tasks), failed)
	if failed > 0 {
		return ErrForkStopFailed
	}
	return nil
}

// ForkStart lifts the halt and restores what it stopped: the drain as it was, the stopped runs (no retry counted),
// the planner and the boss when they were on.
func (r *Runner) ForkStart(reason, actor string) error {
	s, err := r.forkSQLite()
	if err != nil {
		return err
	}
	h := r.ForkHalted()
	if h == nil {
		return fmt.Errorf("%w: the factory is not halted", ErrRefused)
	}
	if err := s.ForkClearHold(HoldScopeFactory, HoldScopeFactory); err != nil { // first: the restores below refuse while halted
		return err
	}
	failed := 0
	if !h.Stopped.DrainWas {
		r.forkStepFailed("drain off", r.SetDrain(false), &failed)
	}
	var restarted, refused []string
	for _, t := range h.Stopped.Tasks {
		run, err := s.Run(t)
		if err != nil || run == nil || !stoppedRun(run) {
			continue // it moved on since the halt
		}
		if g, _ := s.ForkHold(HoldScopeGoal, run.Goal); g != nil {
			continue // its goal was paused meanwhile: its resume restarts it
		}
		out, err := r.Retry(t, "factory started")
		if err != nil {
			r.printf("%s: not restarted: %v\n", t, err)
			refused = append(refused, t)
			continue
		}
		r.printf("%s", out)
		restarted = append(restarted, t)
	}
	if h.Stopped.PlannerWas {
		r.forkStepFailed(forkMetaPlanner, r.PlannerStart(time.Now()), &failed)
	}
	if h.Stopped.BossWas {
		r.forkStepFailed(BossName, r.BossStart(), &failed)
	}
	_ = r.Log.Emit(EvFactoryGo, nil, Event{Data: map[string]any{"reason": forkReason(reason, "start"), "by": forkActor(actor),
		"restarted": restarted, "refused": refused}})
	r.printf("factory started: %d run(s) restarted, %d refused, %d step(s) failed\n", len(restarted), len(refused), failed)
	if failed > 0 {
		return ErrForkStopFailed
	}
	return nil
}
