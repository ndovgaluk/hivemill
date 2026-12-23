package workflow

import (
	"errors"
	"strings"
	"testing"
)

// Ported from main's choose_test.go (HM-137). main drove the last two through `start`, which comes with the start
// part of HM-134; until then they pin the same rule on chooseFor and the origin event start writes.

// main: TestChooseEveryCombination
func TestChooseEveryCombination(t *testing.T) {
	for _, size := range []string{"", "XS", "S", "M", "L", "XL"} {
		for c := 0; c <= 5; c++ {
			for _, kids := range []bool{false, true} {
				got, err := Choose(size, c, kids)
				if size == "" && c == 0 {
					if !errors.Is(err, ErrUnrated) {
						t.Errorf("unrated (children %v): %q %v", kids, got, err)
					}
					continue
				}
				want := WorkflowSimple
				switch {
				case size == "L" || size == "XL" || c >= 4 || kids:
					want = WorkflowHuge
				case size == "M" || c == 3:
					want = WorkflowMedium
				}
				if err != nil || got != want {
					t.Errorf("size %q complexity %d children %v: %q %v, want %q", size, c, kids, got, err, want)
				}
			}
		}
	}
}

// main: TestStartChoosesOrTakesTheGivenWorkflow (the choice over a batch, and the origin status prints)
func TestChoiceAndItsOriginInStatus(t *testing.T) {
	if w, err := chooseFor([]planStory{{key: "ONE", size: "M", complexity: 2}, {key: "TWO", size: "S", complexity: 1}}); err != nil || w != WorkflowMedium {
		t.Fatalf("batch: %q %v", w, err)
	}
	env, _ := testEnv(t, "")
	addRun(t, env, testGoal1, testCreated)
	e := openEngine(t, env)
	for _, c := range []struct{ action, want string }{{eventWorkflowChosen, originChosen}, {eventWorkflowGiven, originGiven}} {
		if err := e.F.Event(ActorEngine, EventEntity, testGoal1, c.action, WorkflowHuge); err != nil {
			t.Fatal(err)
		}
		if _, out, _ := run(env, cmdStatus); out != "G-001 DVDG-1 huge ("+c.want+") new ci=github\n" {
			t.Fatalf("%s: %q", c.action, out)
		}
	}
}

// main: TestStartRefusesAnUnratedStory
func TestAnUnratedStoryIsAUsageError(t *testing.T) {
	_, err := chooseFor([]planStory{{key: "ST-1"}})
	var u usageError
	if !errors.As(err, &u) || !strings.Contains(err.Error(), "ST-1: neither size nor complexity is set; rate it") {
		t.Fatalf("unrated: %v", err)
	}
}
