package hm

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The React console's format helpers (web/app/src/lib/format.ts) must write what upstream's template helpers write.
// Upstream has no unit test of these helpers, so this test calls the Go functions on a list of inputs and pins their
// output in forkFormatCasesFile; vitest runs the TS helpers on the same file. A Go change fails here (run with
// forkFormatCasesUpdate=1 to rewrite the file, then fix format.ts until vitest passes).
const (
	forkFormatCasesFile   = "../../../web/app/src/__tests__/format-cases.json"
	forkFormatCasesUpdate = "FORK_FORMAT_CASES_UPDATE"
	forkCasesTZMin        = 660 // the zone when and clock are written in; also in the file as tz_offset_min
	forkCasesNow          = "2026-03-01T12:00:00Z"
	forkCasesDayLayout    = "2 Jan" // the only layout the templates pass to insDay
)

type forkFormatCase struct {
	Fn   string `json:"fn"`
	Args []any  `json:"args"`
	Want string `json:"want"`
}

type forkFormatCases struct {
	TZOffsetMin int              `json:"tz_offset_min"`
	Now         string           `json:"now"`
	Cases       []forkFormatCase `json:"cases"`
}

func forkFormatCaseList() forkFormatCases {
	f64 := func(v float64) *float64 { return &v }
	i64 := func(v int64) *int64 { return &v }
	mb := func(v int) *int { return &v }
	str := func(name string) func(string) string { return obsFuncs[name].(func(string) string) }
	var cs []forkFormatCase
	add := func(fn, want string, args ...any) { cs = append(cs, forkFormatCase{fn, args, want}) }
	for _, v := range []float64{0, 0.004, -0.004, -0.005, 0.005, 1.5, 12.345, -12.345, 999.995, 1234.5, 1234567.891, -1234567.891} {
		add("usd", usd(v), v)
	}
	for _, v := range []int64{0, 1, 59, 60, 61, 3599, 3600, 3661, 7260, 86399, 90061} {
		add("dur", dur(v), v)
	}
	add("fp", fp(nil), nil)
	for _, v := range []float64{0, 0.125, 0.375, 1.005, 2, -3.14159, 1234.5} {
		add("fp", fp(f64(v)), v)
	}
	for _, v := range []string{"", "abc", "abcdefgh", "abcdefghij"} {
		add("short", str("short")(v), v)
	}
	tok := obsFuncs["tokens"].(func(int64) string)
	for _, v := range []int64{0, 7, 999, 1000, 1499, 1500, 2500, 3500, 999_499, 999_999, 1_000_000, 1_250_000, 1_350_000, 999_999_999, 1_000_000_000, 1_234_567_890, 2_250_000_000} {
		add("tokens", tok(v), v)
	}
	for _, v := range []string{"", "not a time", "2026-03-01T10:05:00Z", "2026-03-01T23:59:59Z", "2026-03-01T10:05:00+02:00", "2026-03-01T10:05:00.123Z", "2026-03-01"} {
		add("when", str("when")(v), v)
		add("clock", str("clock")(v), v)
	}
	took := obsFuncs["took"].(func(string, string) string)
	for _, p := range [][2]string{{"2026-03-01T10:00:00Z", "2026-03-01T10:00:40Z"}, {"2026-03-01T10:00:00Z", "2026-03-01T11:05:00Z"}, {"2026-03-01T10:00:00Z", ""}, {"", "2026-03-01T10:00:00Z"}, {"2026-03-01T10:00:00Z", "2026-03-01T09:00:00Z"}, {"2026-03-01T10:00:00Z", "2026-03-01T10:00:00Z"}} {
		add("took", took(p[0], p[1]), p[0], p[1])
	}
	now := parseTS(forkCasesNow)
	for _, v := range []string{"", "bad", "2026-03-01T11:59:30Z", "2026-03-01T11:00:00Z", "2026-02-28T09:30:00Z", "2026-03-01T12:00:05Z"} {
		// ago is time.Since in Go; the React helper counts from the envelope's now: the same formula against forkCasesNow
		t, want := parseTS(v), "0s"
		if !t.IsZero() && now.Sub(t) >= 0 {
			want = dur(int64(now.Sub(t).Seconds()))
		}
		add("ago", want, v)
	}
	for _, n := range []int{0, 1, 2, 11} {
		add("plural", plural(n, "task", "tasks"), n, "task", "tasks")
	}
	add("memGB", memGB(nil), nil)
	for _, v := range []int{0, 512, 1024, 1280, 1536, 16384, 15999} {
		add("memGB", memGB(mb(v)), v)
	}
	pr := obsFuncs["prNum"].(func(string) string)
	for _, v := range []string{"https://github.com/o/r/pull/42", "42", "", "https://github.com/o/r/pull/"} {
		add("prNum", pr(v), v)
	}
	add("qlPct", qlPct(nil), nil)
	for _, v := range []float64{0, 12.5, 13.5, 99.4, 99.5, 100} {
		add("qlPct", qlPct(f64(v)), v)
	}
	add("qlDur", qlDur(nil), nil)
	for _, v := range []int64{0, 45, 3700} {
		add("qlDur", qlDur(i64(v)), v)
	}
	for _, v := range []string{"2026-03-01", "2026-12-25", "not a day", ""} {
		add("insDay", dayText(v, forkCasesDayLayout), v)
	}
	return forkFormatCases{TZOffsetMin: forkCasesTZMin, Now: forkCasesNow, Cases: cs}
}

func TestForkFormatCases(t *testing.T) {
	saved := time.Local
	time.Local = time.FixedZone("fork-cases", forkCasesTZMin*60)
	t.Cleanup(func() { time.Local = saved })
	got, err := json.MarshalIndent(forkFormatCaseList(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.FromSlash(forkFormatCasesFile)
	if os.Getenv(forkFormatCasesUpdate) != "" {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v: run with %s=1 to write it", err, forkFormatCasesUpdate)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("upstream's template helpers now write other text than %s pins: run with %s=1, then fix web/app/src/lib/format.ts until npm test passes", forkFormatCasesFile, forkFormatCasesUpdate)
	}
}
