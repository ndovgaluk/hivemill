package spend

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// SessionRequests sums to what SessionCosts reports (the two readers cannot drift), caches files, and marks a
// transcript it cannot read.
func TestForkSessionRequests(t *testing.T) {
	root := t.TempDir()
	const model = "claude-sonnet-5-5"
	t0 := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	writeSession(t, root, "project", "s1",
		entry(req{id: "a", model: model, at: t0.Add(2 * time.Minute), in: 100, out: 40, read: 1000, write: 300, write1h: 100}),
		entry(req{id: "b", model: model, at: t0, in: 10, out: 5}))
	sub := filepath.Join(root, "project", "s1", "subagents")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	// the subagent repeats request b (counted once) and adds c
	if err := os.WriteFile(filepath.Join(sub, "agent-1.jsonl"), []byte(entry(req{id: "b", model: model, at: t0, in: 10, out: 5})+"\n"+
		entry(req{id: "c", model: model, at: t0.Add(time.Minute), in: 7, out: 3})+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeSession(t, root, "project", "other", entry(req{id: "z", model: model, at: t0, in: 1}))

	c := &RequestCache{}
	got, bad := c.SessionRequests(root, []string{"s1"})
	reqs := got["s1"]
	if len(reqs) != 3 || len(bad) != 0 || len(got) != 1 {
		t.Fatalf("requests: %+v unreadable %v", got, bad)
	}
	for i := 1; i < len(reqs); i++ {
		if reqs[i].At.Before(reqs[i-1].At) {
			t.Fatal("requests out of time order")
		}
	}
	want := SessionCosts(root, []string{"s1"})["s1"]
	var cost float64
	var in, out, read, write int64
	for _, r := range reqs {
		cost += r.Cost
		in, out, read = in+r.Usage.Input, out+r.Usage.Output, read+r.Usage.CacheRead
		write += r.Usage.CacheWrite5m + r.Usage.CacheWrite1h
		if !r.Priced || r.Session != "s1" {
			t.Errorf("request %+v", r)
		}
	}
	if !near(cost, want.Cost) || in != want.Input || out != want.Output || read != want.CacheRead || write != want.CacheWrite ||
		len(reqs) != want.Requests {
		t.Fatalf("per request %v %d %d %d %d, SessionCosts %+v", cost, in, out, read, write, want)
	}

	files := c.FilesRead
	c.SessionRequests(root, []string{"s1"})
	if c.FilesRead != files {
		t.Errorf("a second read parsed %d files again", c.FilesRead-files)
	}
	main := filepath.Join(root, "project", "s1.jsonl")
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(main, later, later); err != nil {
		t.Fatal(err)
	}
	c.SessionRequests(root, []string{"s1"})
	if c.FilesRead != files+1 {
		t.Errorf("a changed file is read again: %d", c.FilesRead-files)
	}
	if err := os.Chmod(main, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(main, 0o644) })
	if err := os.Chtimes(main, t0, t0); err != nil {
		t.Fatal(err)
	}
	if _, bad := c.SessionRequests(root, []string{"s1"}); !bad["s1"] {
		t.Error("an unreadable transcript is reported")
	}
}
