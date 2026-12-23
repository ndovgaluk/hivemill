package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

const (
	planEpic   = "DEV-1"
	planStory  = "DEV-2" // under the epic
	planStray  = "DEV-9" // under another epic
	planNewKey = "DEV-30"
)

// planTsr is a Taskosaur with an epic, a story under it and a stray task; it records what create and set send.
type planTsr struct {
	mu      sync.Mutex
	created []map[string]any
	patched []map[string]any
	labeled []map[string]any
}

func newPlanTsr(t *testing.T, uh string) *planTsr {
	t.Helper()
	f := &planTsr{}
	tasks := map[string]tsr.Task{
		planEpic:  {ID: "e1", Key: planEpic, ProjectID: "p1"},
		planStory: {ID: "s2", Key: planStory, ParentTaskID: "e1", ProjectID: "p1"},
		planStray: {ID: "x9", Key: planStray, ParentTaskID: "other", ProjectID: "p1"},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/tasks/key/"):
			json.NewEncoder(w).Encode(tasks[strings.TrimPrefix(r.URL.Path, "/api/tasks/key/")])
		case r.URL.Path == "/api/labels":
			json.NewEncoder(w).Encode([]tsr.Label{{ID: "lb1", Name: "backend"}, {ID: "lb2", Name: "frontend"}})
		case r.URL.Path == "/api/task-labels/assign-multiple":
			f.labeled = append(f.labeled, body)
			w.Write([]byte("{}"))
		case strings.HasPrefix(r.URL.Path, "/api/task-statuses/"):
			json.NewEncoder(w).Encode([]tsr.Status{{ID: "st-done", Category: tsr.CategoryDone}, {ID: "st-todo", Category: tsr.CategoryTodo}})
		case r.Method == http.MethodPost:
			f.created = append(f.created, body)
			json.NewEncoder(w).Encode(tsr.Task{ID: "n1", Key: planNewKey})
		case r.Method == http.MethodPatch:
			f.patched = append(f.patched, body)
			w.Write([]byte("{}"))
		}
	}))
	t.Cleanup(srv.Close)
	dir := filepath.Join(uh, ".config", "factory")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]string{tsr.URLFile: srv.URL + "/api", tsr.TokenFile: forkTsrTestAuth} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(v+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func planArgs(parent, goal string) []string {
	return []string{"tsr", tsrCreate, "--" + tsrFlagType, tsr.TypeTask, "--" + tsrFlagParent, parent, "--" + tsrFlagTitle, "zz task",
		"--" + tsrFlagSize, hm.TsrSizeS, "--" + tsrFlagComplexity, "2", "--" + tsrFlagGoal, goal,
		"--" + tsrFlagAgentMin, "30", "--" + tsrFlagHumanMin, "240", "--" + tsrFlagLabels, "Backend"}
}

// The boss creates under the configured epic for a goal it made, and the key is linked with its estimate; outside
// the epic, for the owner's goal, or from a task session it is refused; set sends the new estimate.
func TestForkTsrCreateAndSet(t *testing.T) {
	c, uh := tsrHome(t)
	f := newPlanTsr(t, uh)
	c.ok("config", hm.ForkTsrEpicKey, planEpic)
	c.ok("project", "add", "www", "--repo", "zz-test/www", "--path", t.TempDir())
	c.ok("goal", "new", "--project", "www", "--title", "the owner's") // G-001
	db, err := sql.Open("sqlite", filepath.Join(os.Getenv("FACTORY_HOME"), "db", "factory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("INSERT INTO agents(name,role,status) VALUES(?,?,'live')", hm.BossName, hm.BossName); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FACTORY_AGENT", hm.BossName)
	c.ok("goal", "new", "--project", "www", "--title", "the boss's") // G-002
	if code, out, errs := c.run("", planArgs(planStory, "G-002")...); code != 0 {
		t.Fatalf("create under the epic: exit %d %q %q", code, out, errs)
	}
	if len(f.created) != 1 || f.created[0]["parentTaskId"] != "s2" || f.created[0]["size"] != hm.TsrSizeS ||
		f.created[0]["complexity"] != float64(2) || f.created[0]["statusId"] != "st-todo" || f.created[0]["projectId"] != "p1" ||
		f.created[0]["originalEstimate"] != float64(30) || f.created[0]["humanEstimate"] != float64(240) ||
		len(f.labeled) != 1 || f.labeled[0]["taskId"] != "n1" || fmt.Sprint(f.labeled[0]["labelIds"]) != "[lb1]" {
		t.Fatalf("created %v", f.created)
	}
	for _, args := range [][]string{planArgs(planStray, "G-002"), planArgs(planStory, "G-001")} {
		if code, _, _ := c.run("", args...); code == 0 {
			t.Errorf("%v: accepted, want refused", args)
		}
	}
	t.Setenv("FACTORY_AGENT", "claude-coder-t-0001-a7")
	if code, _, _ := c.run("", planArgs(planStory, "G-002")...); code != 3 {
		t.Errorf("a task session: exit %d, want 3", code)
	}
	if code, _, _ := c.run("", append(planArgs(planStory, "G-002"), "--"+tsrFlagLabels, "nosuch")...); code == 0 {
		t.Error("an unknown label: accepted, want refused")
	}
	if len(f.created) != 1 {
		t.Fatalf("a refused create reached Taskosaur: %v", f.created)
	}
	t.Setenv("FACTORY_AGENT", hm.BossName)
	c.ok("tsr", tsrSet, planNewKey, "--"+tsrFlagSize, hm.TsrSizeM, "--"+tsrFlagComplexity, "3")
	if len(f.patched) != 1 || f.patched[0]["size"] != hm.TsrSizeM || f.patched[0]["complexity"] != float64(3) {
		t.Fatalf("patched %v", f.patched)
	}
	t.Setenv("FACTORY_AGENT", "")
	if out := c.ok("tsr", tsrLinks, "--"+tsrFlagGoal, "G-002"); !strings.HasPrefix(out, planNewKey+"\tG-002\t"+hm.TsrKindChild) || !strings.HasSuffix(out, "\t"+hm.TsrSizeM+"\t3\n") {
		t.Fatalf("links %q, want the key linked with its new estimate", out)
	}
}
