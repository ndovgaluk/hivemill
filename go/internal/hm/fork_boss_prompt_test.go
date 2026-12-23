package hm

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// HM-143: the boss BossStart launches gets upstream's boss.md followed by the fork's story-run steps (seam S98), in
// the spawn prompt file its launch writes.
func TestForkBossPromptCarriesTheStoryRunSteps(t *testing.T) {
	r, _, f := plannerRunner(t, "")
	f.terms = []Terminal{{Name: BossName, Agent: "claude-code", Status: "idle"}}
	if err := r.BossStart(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(r.Env.StateDir(), "spawn", BossName+".prompt.md"))
	up, uerr := readRoleFile(filepath.Join(r.Env.Home, "roles", "hivemill", forkBossUpstream))
	if err != nil || uerr != nil || !bytes.HasPrefix(b, up) || !bytes.HasSuffix(b, forkBossAddendum) {
		t.Fatalf("boss prompt: %v %v (%d bytes)", err, uerr, len(b))
	}
	for _, step := range []string{"hivemill-workflow start --story KEY", "hivemill-workflow resume --goal ID", "workflow_engine",
		"hivemill tsr create --type STORY|TASK", "Grill yourself"} {
		if !bytes.Contains(forkBossAddendum, []byte(step)) {
			t.Errorf("addendum lacks %q", step)
		}
	}
	if other := filepath.Join(r.Env.Home, "roles", "hivemill", forkJudgeUpstream); forkBossPrompt(other) != other {
		t.Fatal("another prompt got the boss addendum")
	}
}
