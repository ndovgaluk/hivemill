package hm

import (
	"fmt"
	"strings"

	"factory/go/internal/tsr"
)

// The boss plans before it builds (docs/fork-taskosaur.md "How the boss plans", HM-151): it may create Taskosaur
// stories and tasks, only under the configured epic, and set their size and complexity.

const (
	ForkTsrProjectKey = "fork_tsr_project"
	ForkTsrEpicKey    = "fork_tsr_epic"
	forkGroupTsr      = "Taskosaur"
)

func init() {
	Defaults[ForkTsrProjectKey], Defaults[ForkTsrEpicKey] = "", ""
	ForkRegisterSetting(ForkSetting{Key: ForkTsrProjectKey, Group: forkGroupTsr, Label: "Project the boss plans in",
		Help: "The Taskosaur project slug of the epic below; empty: any. A create in another project is refused.", Kind: ForkKey, AllowEmpty: true})
	ForkRegisterSetting(ForkSetting{Key: ForkTsrEpicKey, Group: forkGroupTsr, Label: "Epic the boss plans under",
		Help: "The Taskosaur epic key the boss may create stories and tasks under (the epic, or a story directly under it). Empty: the boss creates nothing.",
		Kind: ForkKey, AllowEmpty: true})
}

// ForkTsrCreateScope checks that parent is the configured epic or a task directly under it, in the configured
// project, and gives the project new tasks go in.
func (r *Runner) ForkTsrCreateScope(c *tsr.Client, parent string) (projectID string, err error) {
	epicKey := strings.TrimSpace(r.Store.Cfg(ForkTsrEpicKey))
	if epicKey == "" {
		return "", fmt.Errorf("%w: %s is not set: nothing may be created", ErrRefused, ForkTsrEpicKey)
	}
	epic, err := c.TaskByKey(epicKey)
	if err != nil {
		return "", err
	}
	if p := strings.TrimSpace(r.Store.Cfg(ForkTsrProjectKey)); p != "" && !strings.EqualFold(p, epic.Project.Slug) {
		return "", fmt.Errorf("%w: epic %s is in project %s, not %s", ErrRefused, epicKey, epic.Project.Slug, p)
	}
	if !strings.EqualFold(parent, epicKey) {
		pt, err := c.TaskByKey(parent)
		if err != nil {
			return "", err
		}
		if pt.ParentTaskID != epic.ID {
			return "", fmt.Errorf("%w: %s is not under epic %s (%s)", ErrRefused, parent, epicKey, ForkTsrEpicKey)
		}
	}
	return epic.ProjectID, nil
}
