package hm

import (
	"strings"

	"factory/go/internal/tsr"
)

// The real price written back to Taskosaur (docs/fork-price-limits.md, HM-150): after a run's sessions end and at a
// story run's finish, the USD and token totals of the linked unit go to its Taskosaur key (story: every session of the
// goal, on the story key; task: the task's sessions, on its key). A failure is an event and the next call writes again.

const (
	forkPriceWriteFailed = "fork-price-writeback-failed"
	forkDerivedPrice     = "price"
)

// forkPriceSessions are the session ids priced together with task: the goal's for a story, the task's own otherwise.
func (r *Runner) forkPriceSessions(p forkPrice, task string) ([]string, map[string]bool, error) {
	tasks := []string{task}
	if p.Unit == ForkPriceUnitStory {
		s, err := r.forkSQLite()
		if err != nil {
			return nil, nil, err
		}
		ts, err := s.Tasks(p.link.Goal, "")
		if err != nil {
			return nil, nil, err
		}
		tasks = tasks[:0]
		for _, t := range ts {
			tasks = append(tasks, t.ID)
		}
	}
	var ids []string
	judge := map[string]bool{}
	for _, t := range tasks {
		sess, err := r.Store.Sessions(t)
		if err != nil {
			return nil, nil, err
		}
		for _, x := range sess {
			ids = append(ids, x.SID)
			judge[x.SID] = judgeSession(x.Role)
		}
	}
	return ids, judge, nil
}

// forkPriceTotals are the USD and the tokens (input, output and cache together) of the sessions.
func (r *Runner) forkPriceTotals(ids []string) (usd float64, tokens int64) {
	for _, u := range SessionUsages(r.Env.UserHome, ids) {
		usd += u.USD
		tokens += int64(u.Input + u.Output + u.CacheRead + u.CacheWrite)
	}
	return usd, tokens
}

// forkPriceWriteBack writes task's priced unit to its Taskosaur key (seam S107 after endSessions; the engine's finish).
// It never blocks a run: an error is recorded as an event and the next call writes the totals again.
func (r *Runner) forkPriceWriteBack(task string) {
	p, ok := r.forkPriceOf(task)
	if !ok {
		return
	}
	fail := func(err error) {
		_ = r.Store.Event(r.actor(), "task", task, forkPriceWriteFailed, p.link.Key+": "+err.Error())
	}
	ids, _, err := r.forkPriceSessions(p, task)
	if err != nil {
		fail(err)
		return
	}
	usd, tokens := r.forkPriceTotals(ids)
	c, err := tsr.Load(TsrConfigDir(r.Env))
	if err != nil {
		fail(err)
		return
	}
	t, err := c.TaskByKey(p.link.Key)
	if err == nil {
		err = c.SetPrice(t.ID, usd, tokens)
	}
	if err != nil {
		fail(err)
	}
}

// ForkPriceWriteBack is forkPriceWriteBack for the story-run engine's finish step.
func (r *Runner) ForkPriceWriteBack(task string) { r.forkPriceWriteBack(task) }

// forkPriceView is derived.price on the task and goal pages: what the ceiling compares, against the limit.
type forkPriceView struct {
	Unit     string  `json:"unit"`
	Size     string  `json:"size"`
	Limit    float64 `json:"limit"`
	SpentUSD float64 `json:"spent_usd"`
	Tokens   int64   `json:"tokens"`
	Held     bool    `json:"held"`
}

// forkPriceDerived is the price of the task page's task, or of the goal page's story; nil without a sized link.
func (r *Runner) forkPriceDerived(p *obsPage) *forkPriceView {
	task := ""
	switch {
	case p.Task != nil:
		task = p.Task.Task
	case p.GoalPg != nil:
		s, err := r.forkSQLite()
		if err != nil {
			return nil
		}
		ts, err := s.Tasks(p.GoalPg.ID, "")
		if err != nil || len(ts) == 0 {
			return nil
		}
		task = ts[0].ID
	}
	if task == "" {
		return nil
	}
	pr, ok := r.forkPriceOf(task)
	if !ok || (p.Task == nil && pr.Unit != ForkPriceUnitStory) {
		return nil
	}
	limit, _, _ := r.taskLimit(task)
	ids, _, err := r.forkPriceSessions(pr, task)
	if err != nil {
		return nil
	}
	_, tokens := r.forkPriceTotals(ids)
	v := &forkPriceView{Unit: pr.Unit, Size: pr.Size, Limit: limit, SpentUSD: r.taskSpendOf(task).Coding, Tokens: tokens}
	if run, _ := r.Store.Run(task); run != nil && run.State == Held && strings.HasPrefix(run.MergeHold, forkPriceHoldPrefix) {
		v.Held = true
	}
	return v
}
