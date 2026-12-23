package workflow

import (
	"fmt"
	"strings"

	"factory/go/internal/hm"
)

// Caller is who runs an engine command (docs/workflow-engine.md, "Roles").
type Caller string

const (
	CallerOwner    Caller = "owner"    // no agent identity, or the name owner: the timer, the owner's shell
	CallerBoss     Caller = "boss"     // the runner's boss session
	CallerBuilder  Caller = "builder"  // the builder of the command's run
	CallerReviewer Caller = "reviewer" // the reviewer of the command's child, this round
)

// ownerActor is hm.Env.Actor of the owner when it is named (an empty Actor is the owner too).
const ownerActor = "owner"

// errRole is a refusal by caller (exit 3).
type errRole struct{ msg string }

func (e errRole) Error() string { return e.msg }

// who checks the caller against allowed: the owner always passes; the boss when its agents row says boss; the builder
// and the reviewer only when the agents row has the launch role the engine starts them with and the name is the one
// workflow.db records for this run (builder) or child (reviewer). Anything else, an unknown name included, is refused.
func (e *Engine) who(goal, child string, allowed ...Caller) (Caller, error) {
	actor := e.Env.Actor
	if actor == "" || actor == ownerActor {
		return CallerOwner, nil
	}
	role := ""
	if e.F != nil {
		role = e.F.Role(actor)
	}
	for _, c := range allowed {
		switch {
		case c == CallerBoss && actor == hm.BossName && role == hm.BossName:
			return c, nil
		case c == CallerBuilder && role == hm.WorkflowLaunchBuilder && goal != "" && e.recorded(
			"SELECT COALESCE(builder, '') FROM runs WHERE goal_id=?", actor, goal):
			return c, nil
		case c == CallerReviewer && role == hm.WorkflowLaunchReviewer && goal != "" && child != "" && e.recorded(
			"SELECT COALESCE(reviewer, '') FROM children WHERE goal_id=? AND child_key=?", actor, goal, child):
			return c, nil
		}
	}
	names := make([]string, len(allowed))
	for i, c := range allowed {
		names[i] = string(c)
	}
	if role == "" {
		role = "unknown"
	}
	return "", errRole{fmt.Sprintf("%s (role %s) may not do this; allowed: %s", actor, role,
		strings.Join(append([]string{string(CallerOwner)}, names...), ", "))}
}

// recorded reports whether the query's one value equals name.
func (e *Engine) recorded(query, name string, args ...any) bool {
	var v string
	return e.State.QueryRow(query, args...).Scan(&v) == nil && v == name
}
