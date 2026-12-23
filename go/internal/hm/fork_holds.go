package hm

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// The fork's holds on goals and on the whole factory (docs/fork-stop-and-pause.md, HM-112): a row in fork_holds says
// that the owner paused or stopped a goal (or halted the factory), why, since when, by whom, and what it stopped.

// Hold scopes and values.
const (
	HoldScopeGoal    = "goal"
	HoldScopeFactory = "factory"
	HoldPaused       = "paused"
	HoldStopped      = "stopped"
	HoldHalted       = "halted"
)

// Events of the goal controls.
const (
	EvGoalPaused  = "goal.paused"
	EvGoalResumed = "goal.resumed"
	EvGoalStopped = "goal.stopped"
	EvFactoryHalt = "factory.halted"
	EvFactoryGo   = "factory.started"
)

const (
	forkHoldsTable   = "fork_holds"
	forkHoldsSchemaQ = `CREATE TABLE IF NOT EXISTS ` + forkHoldsTable + ` (scope TEXT NOT NULL, id TEXT NOT NULL, hold TEXT NOT NULL, reason TEXT NOT NULL DEFAULT '', since TEXT NOT NULL, "by" TEXT NOT NULL DEFAULT '', stopped TEXT NOT NULL DEFAULT '{}', PRIMARY KEY(scope, id))`
	forkHoldsCols    = `scope, id, hold, reason, since, "by", stopped` // by is an SQL keyword
)

// ForkStopped is what a hold stopped: the tasks whose runs it ended.
type ForkStopped struct {
	Tasks []string `json:"tasks,omitempty"`
	// the factory's halt also records what was on before, so start restores exactly that
	DrainWas   bool `json:"drain_was,omitempty"`
	PlannerWas bool `json:"planner_was,omitempty"`
	BossWas    bool `json:"boss_was,omitempty"`
}

// ForkHoldRow is one row of fork_holds.
type ForkHoldRow struct {
	Scope, ID, Hold, Reason, Since, By string
	Stopped                            ForkStopped
}

func scanForkHold(sc interface{ Scan(...any) error }) (*ForkHoldRow, error) {
	var h ForkHoldRow
	var stopped string
	if err := sc.Scan(&h.Scope, &h.ID, &h.Hold, &h.Reason, &h.Since, &h.By, &stopped); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(stopped), &h.Stopped); err != nil {
		return nil, fmt.Errorf("fork hold %s %s: stopped record: %w", h.Scope, h.ID, err)
	}
	return &h, nil
}

// ForkHold is the hold of scope and id, nil when there is none.
func (s *SQLite) ForkHold(scope, id string) (*ForkHoldRow, error) {
	h, err := scanForkHold(s.db.QueryRow(`SELECT `+forkHoldsCols+` FROM `+forkHoldsTable+` WHERE scope=? AND id=?`, scope, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return h, err
}

// ForkSetHold writes h, replacing a hold of the same scope and id.
func (s *SQLite) ForkSetHold(h ForkHoldRow) error {
	b, err := json.Marshal(h.Stopped)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT OR REPLACE INTO `+forkHoldsTable+`(`+forkHoldsCols+`) VALUES(?,?,?,?,?,?,?)`,
		h.Scope, h.ID, h.Hold, h.Reason, h.Since, h.By, string(b))
	return err
}

// ForkClearHold removes the hold of scope and id; clearing one that is not there is not an error.
func (s *SQLite) ForkClearHold(scope, id string) error {
	_, err := s.db.Exec(`DELETE FROM `+forkHoldsTable+` WHERE scope=? AND id=?`, scope, id)
	return err
}

// ForkHolds is every hold, by scope then id.
func (s *SQLite) ForkHolds() ([]ForkHoldRow, error) {
	rows, err := s.db.Query(`SELECT ` + forkHoldsCols + ` FROM ` + forkHoldsTable + ` ORDER BY scope, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ForkHoldRow
	for rows.Next() {
		h, err := scanForkHold(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *h)
	}
	return out, rows.Err()
}

// forkGoalHeld refuses to set a held goal active (seam in SetGoalStatus): only `hivemill goal resume` lifts a pause.
func (s *SQLite) forkGoalHeld(id, status string) error {
	if status != navGoalActive {
		return nil
	}
	h, err := s.ForkHold(HoldScopeGoal, id)
	if err != nil || h == nil {
		return err
	}
	if h.Hold == HoldStopped {
		return fmt.Errorf("%w: goal %s was stopped: start a new goal", ErrRefused, id)
	}
	return fmt.Errorf("%w: goal %s is paused: `hivemill goal resume %s`", ErrRefused, id, id)
}
