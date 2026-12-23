package hm

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"factory/go/internal/tokens"
	"factory/go/internal/tsr"
)

// The defaults are the literals they replaced (HM-174): nothing changes until the owner edits a value.
func TestBuiltinDefaultsAreTheOldLiterals(t *testing.T) {
	old := map[string]string{
		biConflictRounds: "3", biSessionIdleMin: "15", biWorkGraceMin: "30", biProofTimeoutS: "900", biOverloadPerCPU: "1.5",
		biBossWakeGapS: "300", biBossWakeAckS: "900", BIWorkflowFixRounds: "4", BIWorkflowResumes: "3", biChannelPromoteH: "24",
		biPRDropGraceMin: "30", biAtticKeepD: "60", BIFastMultiplier: "2", biBossWakeAttempts: "3", biPlannerAttempts: "3",
		biResumeWindowH: "24", BIWorkflowSilentMax: "2", BIWorkflowTestFails: "3", BIWorkflowTestsStale: "30",
		BIWorkflowSpawnRetries: "5", BIWorkflowPushRefusals: "3", BIWorkflowHandoffMax: "3", BIWorkflowBuildAlert: "60",
		biLargeCriteria: "4", biLargePaths: "6", biStableFailAlert: "3", biUpdateMaxStarts: "3", biPRSweepMax: "10",
		biRefreshSlotMin: "40", biLocalCIAgedMin: "20", biCIMachineGraceS: "180", biGateBaseBudgetS: "480",
		biGateHookTimeoutS: "1800", biGateAffectedS: "1800", biAffectedBudgetS: "1200", biSessionReadyS: "90",
		biPermissionMode: "auto", biJudgeDiffMax: "60000", biJudgeStartMax: "10", biCILogJobs: "10",
		// HM-175
		biCILogTotal: "60000", biCILogLines: "80", biPreflightTTLMin: "60", biPreflightFailMin: "5", biGoCacheIdleD: "7",
		biTmpIdleH: "3", biTmpPressureIdleH: "2", biTmpScratchIdleH: "24", biUnknownWtIdleD: "14", biTmpWarnPct: "90", biDiskWarnPct: "85",
		biUsageHaltPct: "95", biFlowWaitWarnS: "600", biFlowWaitBadS: "3600", BIGuardExportMaxAgeS: "900",
		biReleaseTimeoutMin: "120", biTsrCacheTTLS: "30", biObsStaleMin: "30", biFlowCostShareWarn: "0.25",
		biUITasksPage: "50", biUITasksMax: "5000", biUIChangelogPage: "50", biUIBoardCards: "30", biUIBoardShown: "5",
		biUITranscriptTurns: "500", biUIFlowHistory: "50", biUINeedsShown: "8", biUINeedsMax: "60", biUISearchMax: "100",
		biUIAgentsEndedMax: "20", biUIAgentsEndedH: "24", biUINowShown: "8", biUIChartMinDays: "14", biUINavShown: "5",
		biUINavDoneGoals: "5", biUINavStoppedGoals: "3", biUINavDoneTasks: "3", biUIDefaultDays: "30",
		biUIFailedWindowH: "24", biUIUsageNearPts: "10", biUILimitNearPct: "80",
		// HM-176
		biUserCacheIdleD: "7", biMaestroKeepD: "7", biGoCacheTrimKeepH: "24", biGoCacheTrimPct: "80", biCleanStaleN: "3",
		biCleanEarlyRecentMin: "30", biTmpSizeRecentMin: "30", biCIRerunTries: "5", biCIRerunGapMin: "10",
		biLocalCIFallbackJobs: "1", biMachineUpdateTries: "3", biDaemonLockFreshMin: "15", biStandbyTimeoutMin: "30",
		biUpstreamTimeoutS: "60", biStartupBackupAgeMin: "5", biCredentialSkipMin: "10", biRequiredMinRunS: "30",
		biReapWaitS: "30", biMachineReapS: "80", biBuildCopGuardH: "24", biUsageRemoteSkewS: "60", biLoadTTLS: "60",
		biLocalCISizeTTLS: "60", biGHTimeoutS: "120", biHCTimeoutS: "90", biHCCheckTimeoutS: "20", biGitTimeoutS: "180",
		biTsrTimeoutS: "15", biTsrTries: "3", biTsrFeedMaxDelayS: "60", biTsrMaxStreams: "32", biHubTTLS: "15",
		biHubStaleS: "60", biHubTimeoutS: "3", biPollingTTLS: "300", biPlannerWakeBytes: "600", biBossBriefMax: "1500",
		BIBossInboxMax: "8000", BIDefaultGoalPriority: "2", BIDefaultTaskPriority: "1", biSpendBigContext: "200000",
		biSpendChatterShare: "0.3", biSpendCacheWriteShare: "0.3",
		biCursorModels: "grok-4.7-high" + BIListSep + "composer-2.5" + BIListSep + "claude-sonnet-5-5",
	}
	for _, b := range builtinRegistry {
		want, ok := old[b.Key]
		if b.Key == BIModelPrices {
			want, ok = defaultPricesJSON(), true
		}
		if !ok {
			t.Errorf("%s: no old literal in this test", b.Key)
			continue
		}
		if got := BuiltinStr(nil, b.Key); got != want || Defaults[b.Key] != want {
			t.Errorf("%s: default %q (Defaults %q), want the old %q", b.Key, got, Defaults[b.Key], want)
		}
	}
	if len(old)+1 != len(builtinRegistry) {
		t.Errorf("%d built-in keys, the table has %d", len(builtinRegistry), len(old)+1)
	}
}

func TestBuiltinRangeAndFallback(t *testing.T) {
	r, s := testRunner(t, "")
	if err := s.SetCfg(biSessionIdleMin, "0"); err == nil {
		t.Error("SetCfg took session_idle_min 0, outside 1..240")
	}
	if err := s.SetCfg(biPermissionMode, "yolo"); err == nil {
		t.Error("SetCfg took an unknown permission mode")
	}
	if _, err := s.db.Exec(`INSERT INTO hm_config(key,value) VALUES(?,?)`, biSessionIdleMin, "soon"); err != nil {
		t.Fatal(err)
	}
	if got := r.biSessionIdle(); got != 15*time.Minute {
		t.Errorf("an unparsable stored value gives %s, want the default 15m", got)
	}
}

// A stored session_idle_min changes the idle window idleWatch uses.
func TestBuiltinSessionIdleWindow(t *testing.T) {
	for _, tc := range []struct {
		stored    string
		stillIdle bool // the 20-minute idle spell is still inside the window
	}{{"", false}, {"30", true}} {
		r, s, run := transcriptRun(t, time.Now().Add(-time.Hour))
		if tc.stored != "" {
			if err := s.SetCfg(biSessionIdleMin, tc.stored); err != nil {
				t.Fatal(err)
			}
		}
		run.IdleSince, run.IdleNudges = time.Now().Add(-20*time.Minute).Format(time.RFC3339), 1
		r.idleWatch(run, []Terminal{{Name: run.Agent, Status: "idle"}})
		if got := run.IdleSince != ""; got != tc.stillIdle {
			t.Errorf("session_idle_min %q: still idle %v, want %v (%s %s)", tc.stored, got, tc.stillIdle, run.State, run.FailReason)
		}
	}
}

func TestBuiltinGateHookTimeoutRendered(t *testing.T) {
	r, s := testRunner(t, "")
	if err := s.SetCfg(biGateHookTimeoutS, "2400"); err != nil {
		t.Fatal(err)
	}
	path, err := renderSettings(r.Env, "task", "", r.biGateHookTimeout())
	if err != nil {
		t.Fatal(err)
	}
	var st struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Command string `json:"command"`
				Timeout int    `json:"timeout"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	b, _ := readRoleFile(path)
	if err := json.Unmarshal(b, &st); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, m := range st.Hooks["Stop"] {
		for _, h := range m.Hooks {
			if strings.HasSuffix(h.Command, "hivemill gate hook") {
				found = h.Timeout == 2400
			}
		}
	}
	if !found {
		t.Errorf("the Stop gate hook does not carry the 2400 s timeout: %s", b)
	}
}

// Not parallel: the price table is one per process (tokens.SetPrices).
func TestBuiltinModelPrices(t *testing.T) {
	_, s := testRunner(t, "")
	t.Cleanup(func() { tokens.SetPrices(nil, 0) })
	u := tokens.Usage{Input: 1_000_000}
	before, _ := tokens.Cost("claude-opus-5-5", u, "")
	if err := s.SetCfg(BIModelPrices, `{"claude-opus-5-5":{"input":1,"output":1,"cache_read":1,"cache_write_5m":1,"cache_write_1h":1}}`); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCfg(BIFastMultiplier, "3"); err != nil {
		t.Fatal(err)
	}
	forkApplyPrices(s)
	after, _ := tokens.Cost("claude-opus-5-5", u, "")
	fast, _ := tokens.Cost("claude-opus-5-5", u, "fast")
	if before != 4 || after != 1 || fast != 3 {
		t.Errorf("cost before %v, after %v, fast %v; want 4, 1, 3", before, after, fast)
	}
	if err := s.SetCfg(BIModelPrices, `{"m":{"input":-1}}`); err == nil {
		t.Error("a negative price was taken")
	}
}

func TestBuiltinTabListsEveryKey(t *testing.T) {
	c := openRig(t)
	w := c.do(http.MethodGet, forkTwin(forkBuiltinPath), nil, "", nil)
	var env struct {
		Page struct {
			Console struct{ Builtin forkBuiltinPage }
		} `json:"page"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("%d %v %.300s", w.Code, err, w.Body.String())
	}
	seen := map[string]bool{}
	for _, g := range env.Page.Console.Builtin.Groups {
		for _, r := range g.Rows {
			seen[r.Key] = true
		}
	}
	var miss []string
	for _, b := range builtinRegistry {
		if !seen[b.Key] {
			miss = append(miss, b.Key)
		}
	}
	if len(miss) > 0 {
		t.Errorf("Built-in tab misses %v", miss)
	}
}

// HM-175: a stored display value reaches the page code through the snapshot taken on each request, and a stored
// runner value reaches its getter. Not parallel: the snapshot is per process.
func TestBuiltinDisplayAndRunnerValues(t *testing.T) {
	r, s := testRunner(t, "")
	t.Cleanup(func() { forkSnapBuiltins(nil) })
	items := func(n int) int {
		shown, _ := navCapped(n, func(int) forkNavItem { return forkNavItem{} })
		return len(shown)
	}
	pct := func(v int) *int { return &v }
	wait := func(v int64) *int64 { return &v }
	check := func(when string, nav int, near string, sev string, lines int, guardAge string) {
		t.Helper()
		forkApplyPrices(r.Store)
		if got := items(9); got != nav {
			t.Errorf("%s: sidebar shows %d of 9, want %d", when, got, nav)
		}
		if got := (Setting{Pct: pct(70)}).Near(); got != near {
			t.Errorf("%s: a limit at 70%% is %q, want %q", when, got, near)
		}
		if got := forkFlowWaitSev(wait(300)); got != sev {
			t.Errorf("%s: a 300 s wait is %q, want %q", when, got, sev)
		}
		if got := r.biCILogLines(); got != lines {
			t.Errorf("%s: CI log lines %d, want %d", when, got, lines)
		}
		doc, err := s.GuardExportDoc(time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if got := doc["config"].(map[string]string)[BIGuardExportMaxAgeS]; got != guardAge {
			t.Errorf("%s: the guard export carries max age %q, want %q", when, got, guardAge)
		}
	}
	check("defaults", 5, "", FlowSevOK, 80, "900")
	for k, v := range map[string]string{biUINavShown: "2", biUILimitNearPct: "60", biFlowWaitWarnS: "120", biCILogLines: "200",
		BIGuardExportMaxAgeS: "1800"} {
		if err := s.SetCfg(k, v); err != nil {
			t.Fatal(k, err)
		}
	}
	check("stored", 2, (Setting{Pct: pct(99)}).Near(), FlowSevWarn, 200, "1800")
}

// HM-176: the store-free packages get the stored values on each pass and request, and a list key is checked.
func TestBuiltinStorelessAndList(t *testing.T) {
	r, s := testRunner(t, "")
	t.Cleanup(func() { forkApplyPrices(nil) })
	for _, bad := range []string{"", "a" + BIListSep + "a", "two words"} {
		if err := s.SetCfg(biCursorModels, bad); err == nil {
			t.Errorf("SetCfg took cursor_models %q", bad)
		}
	}
	forkApplyPrices(r.Store)
	if got := tsr.Timeout(); got != 15*time.Second {
		t.Errorf("default Taskosaur limit %s", got)
	}
	for k, v := range map[string]string{biCursorModels: " zeta " + BIListSep + "alpha" + BIListSep + "claude-x", biTsrTimeoutS: "40",
		biCIRerunTries: "9", biGitTimeoutS: "7"} {
		if err := s.SetCfg(k, v); err != nil {
			t.Fatal(k, err)
		}
	}
	forkApplyPrices(r.Store)
	if got := tokens.CursorModelSlugs(); !slices.Equal(got, []string{"alpha", "zeta"}) {
		t.Errorf("Cursor model slugs %v, want [alpha zeta]", got)
	}
	if got := tsr.Timeout(); got != 40*time.Second {
		t.Errorf("Taskosaur limit %s, want 40s", got)
	}
	if got := r.biRerunTries(); got != 9 {
		t.Errorf("CI rerun tries %d, want 9", got)
	}
	if got := gitOptions(r.Env).Timeout; got != 7*time.Second {
		t.Errorf("git limit %s, want 7s", got)
	}
}
