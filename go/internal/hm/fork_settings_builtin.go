package hm

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"factory/go/internal/guard"
	"factory/go/internal/kit/spend"
	"factory/go/internal/tokens"
	"factory/go/internal/tsr"
)

// HM-174..176: values that were hard-coded in the program, now config keys shown on the Settings tab "Built-in".
// Each default is exactly the old literal, so nothing changes until the owner edits a value. The code reads a key
// through the getters below; a stored value that does not parse falls back to the default with one log line.

// Cfger is what the getters read a key from: a Store, the workflow engine's Factory.
type Cfger interface{ Cfg(key string) string }

// Built-in value kinds.
const (
	BIInt    = "int"    // whole number within Min..Max
	BIFloat  = "float"  // decimal within Min..Max
	BIChoice = "choice" // one of Options
	BIText   = "text"   // one line (a path)
	BIPrices = "prices" // JSON: model to the five USD per million token prices
	BIList   = "list"   // entries, one per line (BIListSep), in order, no blanks or doubles
	// BIListSep separates the entries of a BIList value.
	BIListSep = "\n"
)

// Built-in groups, in the order the tab shows them.
const (
	BIGroupLimits   = "limits"
	BIGroupTiming   = "timing"
	BIGroupCapacity = "capacity"
	BIGroupMoney    = "money"
	BIGroupModels   = "models"
	BIGroupUI       = "ui"
	BIGroupPaths    = "paths"
	BIGroupOther    = "other"
)

// BIGroups is the tab's group order.
var BIGroups = []string{BIGroupLimits, BIGroupTiming, BIGroupCapacity, BIGroupMoney, BIGroupModels, BIGroupUI, BIGroupPaths, BIGroupOther}

// Built-in keys (rows 1 to 46 of the HM-164 inventory). Exported where another package reads them.
const (
	biConflictRounds       = "conflict_rounds_max"
	biSessionIdleMin       = "session_idle_min"
	biWorkGraceMin         = "run_work_grace_min"
	biProofTimeoutS        = "proof_timeout_s"
	biOverloadPerCPU       = "machine_overload_per_cpu"
	BIModelPrices          = "model_prices"
	biBossWakeGapS         = "boss_wake_gap_s"
	biBossWakeAckS         = "boss_wake_ack_s"
	BIWorkflowFixRounds    = "workflow_fix_rounds_max"
	BIWorkflowResumes      = "workflow_builder_resumes_max"
	biChannelPromoteH      = "channel_promote_h"
	biPRDropGraceMin       = "pr_drop_grace_min"
	biAtticKeepD           = "clean_attic_keep_d"
	BIFastMultiplier       = "fast_price_multiplier"
	biBossWakeAttempts     = "boss_wake_max_attempts"
	biPlannerAttempts      = "planner_max_attempts"
	biResumeWindowH        = "resume_window_h"
	BIWorkflowSilentMax    = "workflow_reviewer_silent_max"
	BIWorkflowTestFails    = "workflow_test_failures_max"
	BIWorkflowTestsStale   = "workflow_tests_stale_min"
	BIWorkflowSpawnRetries = "workflow_spawn_retries"
	BIWorkflowPushRefusals = "workflow_push_refusals_max"
	BIWorkflowHandoffMax   = "workflow_handoff_refusals_max"
	BIWorkflowBuildAlert   = "workflow_build_alert_min"
	biLargeCriteria        = "task_workflow_large_criteria"
	biLargePaths           = "task_workflow_large_paths"
	biStableFailAlert      = "stable_fail_alert"
	biUpdateMaxStarts      = "update_max_starts"
	biPRSweepMax           = "pr_sweep_max"
	biRefreshSlotMin       = "refresh_slot_ttl_min"
	biLocalCIAgedMin       = "local_ci_aged_min"
	biCIMachineGraceS      = "local_ci_machine_grace_s"
	biGateBaseBudgetS      = "gate_base_budget_s"
	biGateHookTimeoutS     = "gate_hook_timeout_s"
	biGateAffectedS        = "gate_affected_timeout_s"
	biAffectedBudgetS      = "affected_budget_s"
	biSessionReadyS        = "session_ready_s"
	biPermissionMode       = "session_permission_mode"
	biJudgeDiffMax         = "judge_diff_max_chars"
	biJudgeStartMax        = "judge_start_max"
	biCILogJobs            = "ci_log_jobs"
	biCILogTotal           = "ci_log_total_bytes"
	biCILogLines           = "ci_log_lines"
	biPreflightTTLMin      = "preflight_ttl_min"
	biPreflightFailMin     = "preflight_fail_ttl_min"
	biGoCacheIdleD         = "go_cache_idle_d"
	biTmpIdleH             = "tmp_idle_h"
	biTmpPressureIdleH     = "tmp_pressure_idle_h"
	biTmpScratchIdleH      = "tmp_scratch_idle_h"
	biUnknownWtIdleD       = "unknown_worktree_idle_d"
	biTmpWarnPct           = "tmp_warn_pct"
	biDiskWarnPct          = "disk_warn_pct"
	biUsageHaltPct         = "usage_halt_pct"
	biFlowWaitWarnS        = "flow_wait_warn_s"
	biFlowWaitBadS         = "flow_wait_bad_s"
	BIGuardExportMaxAgeS   = guard.ExportMaxAgeKey
	biReleaseTimeoutMin    = "release_timeout_min"
	biTsrCacheTTLS         = "tsr_cache_ttl_s"
	biObsStaleMin          = "obs_stale_min"
	biFlowCostShareWarn    = "flow_cost_share_warn"
	biUITasksPage          = "ui_tasks_page"
	biUITasksMax           = "ui_tasks_max"
	biUIChangelogPage      = "ui_changelog_page"
	biUIBoardCards         = "ui_board_cards"
	biUIBoardShown         = "ui_board_shown"
	biUITranscriptTurns    = "ui_transcript_turns"
	biUIFlowHistory        = "ui_flow_history"
	biUINeedsShown         = "ui_needs_shown"
	biUINeedsMax           = "ui_needs_max"
	biUISearchMax          = "ui_settings_search_max"
	biUIAgentsEndedMax     = "ui_agents_ended_max"
	biUIAgentsEndedH       = "ui_agents_ended_h"
	biUINowShown           = "ui_now_shown"
	biUIChartMinDays       = "ui_chart_min_days"
	biUINavShown           = "ui_nav_shown"
	biUINavDoneGoals       = "ui_nav_done_goals"
	biUINavStoppedGoals    = "ui_nav_stopped_goals"
	biUINavDoneTasks       = "ui_nav_done_tasks"
	biUIDefaultDays        = "ui_default_days"
	biUIFailedWindowH      = "ui_failed_window_h"
	biUIUsageNearPts       = "ui_usage_near_pts"
	biUILimitNearPct       = "ui_limit_near_pct"
	// HM-176
	biUserCacheIdleD       = "user_cache_idle_d"
	biMaestroKeepD         = "maestro_keep_d"
	biGoCacheTrimKeepH     = "go_cache_trim_keep_h"
	biGoCacheTrimPct       = "go_cache_trim_pct"
	biCleanStaleN          = "clean_stale_n"
	biCleanEarlyRecentMin  = "clean_early_recent_min"
	biTmpSizeRecentMin     = "tmp_size_recent_min"
	biCIRerunTries         = "ci_rerun_tries"
	biCIRerunGapMin        = "ci_rerun_gap_min"
	biLocalCIFallbackJobs  = "local_ci_fallback_jobs"
	biMachineUpdateTries   = "machine_update_tries"
	biDaemonLockFreshMin   = "daemon_lock_fresh_min"
	biStandbyTimeoutMin    = "standby_check_timeout_min"
	biUpstreamTimeoutS     = "upstream_timeout_s"
	biStartupBackupAgeMin  = "startup_backup_age_min"
	biCredentialSkipMin    = "credential_skip_min"
	biRequiredMinRunS      = "required_min_run_s"
	biReapWaitS            = "reap_wait_s"
	biMachineReapS         = "machine_reap_s"
	biBuildCopGuardH       = "buildcop_guard_age_h"
	biUsageRemoteSkewS     = "usage_remote_skew_s"
	biLoadTTLS             = "load_ttl_s"
	biLocalCISizeTTLS      = "local_ci_size_ttl_s"
	biGHTimeoutS           = "gh_timeout_s"
	biHCTimeoutS           = "hc_timeout_s"
	biHCCheckTimeoutS      = "hc_check_timeout_s"
	biGitTimeoutS          = "git_timeout_s"
	biTsrTimeoutS          = "tsr_timeout_s"
	biTsrTries             = "tsr_tries"
	biTsrFeedMaxDelayS     = "tsr_feed_max_delay_s"
	biTsrMaxStreams        = "tsr_max_streams"
	biHubTTLS              = "hub_ttl_s"
	biHubStaleS            = "hub_stale_s"
	biHubTimeoutS          = "hub_timeout_s"
	biPollingTTLS          = "polling_ttl_s"
	biPlannerWakeBytes     = "planner_wake_bytes"
	biBossBriefMax         = "boss_brief_max"
	BIBossInboxMax         = guard.BossInboxMaxKey
	BIDefaultGoalPriority  = "default_goal_priority"
	BIDefaultTaskPriority  = "default_task_priority"
	biSpendBigContext      = "spend_big_context"
	biSpendChatterShare    = "spend_chatter_share"
	biSpendCacheWriteShare = "spend_cache_write_share"
	biCursorModels         = "cursor_models"
)

// Builtin is one built-in setting.
type Builtin struct {
	Key, Group, Label, Help, Default, Kind string
	Min, Max                               float64
	Options                                []string
}

var (
	builtinRegistry = builtinTable() // a variable, not init(): other package variables read it
	builtinWarned   sync.Map         // key+value already logged as unparsable
)

// Builtins lists the built-in settings in registration order.
func Builtins() []Builtin { return slices.Clone(builtinRegistry) }

// BuiltinOf is the built-in setting of key.
func BuiltinOf(key string) (Builtin, bool) {
	i := slices.IndexFunc(builtinRegistry, func(b Builtin) bool { return b.Key == key })
	if i < 0 {
		return Builtin{}, false
	}
	return builtinRegistry[i], true
}

// Check returns the cleaned value, or why it is refused.
func (b Builtin) Check(value string) (string, error) {
	v := strings.TrimSpace(value)
	switch b.Kind {
	case BIInt:
		n, err := strconv.Atoi(v)
		if err != nil || float64(n) < b.Min || float64(n) > b.Max {
			return "", fmt.Errorf("%s must be a whole number from %g to %g", b.Key, b.Min, b.Max)
		}
		return strconv.Itoa(n), nil
	case BIFloat:
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || math.IsNaN(f) || f < b.Min || f > b.Max {
			return "", fmt.Errorf("%s must be a number from %g to %g", b.Key, b.Min, b.Max)
		}
		return strconv.FormatFloat(f, 'f', -1, 64), nil
	case BIChoice:
		if !slices.Contains(b.Options, v) {
			return "", fmt.Errorf("%s must be one of: %s", b.Key, strings.Join(b.Options, ", "))
		}
	case BIText:
		if v == "" || strings.ContainsAny(v, "\r\n") {
			return "", fmt.Errorf("%s must be one line, not empty", b.Key)
		}
	case BIPrices:
		if _, err := parsePrices(v); err != nil {
			return "", fmt.Errorf("%s: %v", b.Key, err)
		}
	case BIList:
		var out []string
		for _, e := range strings.Split(v, BIListSep) {
			if e = strings.TrimSpace(e); e == "" || strings.ContainsAny(e, " \t") || slices.Contains(out, e) {
				return "", fmt.Errorf("%s must be one entry per line, each one word, none twice", b.Key)
			}
			out = append(out, e)
		}
		return strings.Join(out, BIListSep), nil
	}
	return v, nil
}

// builtinRaw is key's checked value from c, else its default (one log line per bad value).
func builtinRaw(c Cfger, key string) string {
	b, ok := BuiltinOf(key)
	if !ok {
		panic("hm: not a built-in setting: " + key) // a programming error, caught by the tests
	}
	if c == nil {
		return b.Default
	}
	raw := c.Cfg(key)
	if raw == "" {
		return b.Default
	}
	v, err := b.Check(raw)
	if err != nil {
		if _, seen := builtinWarned.LoadOrStore(key+"\x00"+raw, true); !seen {
			log.Printf("hivemill: %v; using the default %s", err, b.Default)
		}
		return b.Default
	}
	return v
}

// BuiltinInt is an int built-in setting.
func BuiltinInt(c Cfger, key string) int {
	n, _ := strconv.Atoi(builtinRaw(c, key))
	return n
}

// BuiltinFloat is a float built-in setting.
func BuiltinFloat(c Cfger, key string) float64 {
	f, _ := strconv.ParseFloat(builtinRaw(c, key), 64)
	return f
}

// BuiltinStr is a choice or text built-in setting.
func BuiltinStr(c Cfger, key string) string { return builtinRaw(c, key) }

// BuiltinDur is an int built-in setting in unit (time.Second for a _s key, time.Minute for _min, ...).
func BuiltinDur(c Cfger, key string, unit time.Duration) time.Duration {
	return time.Duration(BuiltinInt(c, key)) * unit
}

// priceRowJSON is one model's prices in model_prices.
type priceRowJSON struct {
	Input        float64 `json:"input"`
	Output       float64 `json:"output"`
	CacheRead    float64 `json:"cache_read"`
	CacheWrite5m float64 `json:"cache_write_5m"`
	CacheWrite1h float64 `json:"cache_write_1h"`
}

func parsePrices(v string) (map[string]priceRowJSON, error) {
	var m map[string]priceRowJSON
	if err := json.Unmarshal([]byte(v), &m); err != nil || len(m) == 0 {
		return nil, fmt.Errorf("must be a JSON object of model to input, output, cache_read, cache_write_5m and cache_write_1h prices")
	}
	for name, p := range m {
		for _, f := range []float64{p.Input, p.Output, p.CacheRead, p.CacheWrite5m, p.CacheWrite1h} {
			if f < 0 || f > 10000 || math.IsNaN(f) {
				return nil, fmt.Errorf("%s: a price must be from 0 to 10000 USD per million tokens", name)
			}
		}
	}
	return m, nil
}

// defaultPricesJSON is the built-in price table as model_prices JSON.
func defaultPricesJSON() string {
	m := map[string]priceRowJSON{}
	for name, p := range tokens.Prices {
		m[name] = priceRowJSON{p.Input, p.Output, p.CacheRead, p.CacheWrite5m, p.CacheWrite1h}
	}
	b, _ := json.Marshal(m) // map keys sorted: a stable default
	return string(b)
}

// forkApplyPrices hands the owner's model_prices and fast_price_multiplier to tokens (Cost has no store).
func forkApplyPrices(c Cfger) {
	m, _ := parsePrices(BuiltinStr(c, BIModelPrices))
	rows := make(map[string]tokens.PriceRow, len(m))
	for name, p := range m {
		rows[name] = tokens.PriceRow{Input: p.Input, Output: p.Output, CacheRead: p.CacheRead, CacheWrite5m: p.CacheWrite5m, CacheWrite1h: p.CacheWrite1h}
	}
	tokens.SetPrices(rows, BuiltinFloat(c, BIFastMultiplier))
	forkSnapBuiltins(c)  // HM-175: the console's display values
	forkTuneStoreless(c) // HM-176
}

const (
	biHelpUnlock = " Changes take effect on the next pass."
)

// biPermissionModes are the values Claude Code accepts for --permission-mode.
var biPermissionModes = []string{"acceptEdits", "auto", "bypassPermissions", "default", "dontAsk", "plan"}

// builtinTable is the built-in settings; each also gets its default in Defaults.
func builtinTable() (reg []Builtin) {
	registerBuiltin := func(b Builtin) {
		Defaults[b.Key] = b.Default
		reg = append(reg, b)
	}
	i := func(key, group, label, help string, def, min, max int) {
		registerBuiltin(Builtin{Key: key, Group: group, Label: label, Help: help + biHelpUnlock, Default: strconv.Itoa(def), Kind: BIInt, Min: float64(min), Max: float64(max)})
	}
	i(biConflictRounds, BIGroupLimits, "Merge-conflict rounds", "Rounds a run is sent back to merge its base before a T3 conflict is held for the owner.", 3, 1, 20)
	i(biSessionIdleMin, BIGroupTiming, "Idle session window (minutes)", "A session quiet this long is nudged; quiet for this long again, it fails as stalled.", 15, 1, 240)
	i(biWorkGraceMin, BIGroupTiming, "Work grace (minutes)", "Time from the run_max_working_min resume until the run fails as timed out.", 30, 1, 1440)
	i(biProofTimeoutS, BIGroupTiming, "Gate proof timeout (seconds)", "Upper limit of one gate proof.", 900, 60, 7200)
	registerBuiltin(Builtin{Key: biOverloadPerCPU, Group: BIGroupCapacity, Label: "Overload per CPU",
		Help: "A machine whose 1-minute load per CPU is above this is skipped by placement and the proof fallback." + biHelpUnlock, Default: "1.5", Kind: BIFloat, Min: 0.1, Max: 20})
	registerBuiltin(Builtin{Key: BIModelPrices, Group: BIGroupMoney, Label: "Model prices (USD per million tokens)",
		Help: "Every budget, spend and waste number is priced with this table." + biHelpUnlock, Default: defaultPricesJSON(), Kind: BIPrices})
	i(biBossWakeGapS, BIGroupTiming, "Boss wake gap (seconds)", "At most one boss wake note per this long.", 300, 10, 3600)
	i(biBossWakeAckS, BIGroupTiming, "Boss wake re-send (seconds)", "A boss item not acknowledged is typed again after this.", 900, 60, 86400)
	i(BIWorkflowFixRounds, BIGroupLimits, "Workflow change rounds", "Change rounds per child before a workflow run stops.", ForkJudgeRoundsMax, 1, 20)
	i(BIWorkflowResumes, BIGroupLimits, "Workflow builder resumes", "Early ends of the builder resumed per workflow run.", 3, 0, 20)
	i(biChannelPromoteH, BIGroupTiming, "Stable promotion (hours)", "Clean edge run time before the build becomes the stable one.", 24, 1, 720)
	i(biPRDropGraceMin, BIGroupTiming, "PR drop grace (minutes)", "A failed run's PR is closed after this with no re-file.", 30, 1, 1440)
	i(biAtticKeepD, BIGroupTiming, "Attic keep (days)", "How long the attic keeps saved worktrees.", 60, 1, 3650)
	registerBuiltin(Builtin{Key: BIFastMultiplier, Group: BIGroupMoney, Label: "Fast mode price multiplier",
		Help: "Price multiplier for speed=fast on the models that offer it (Opus, Fable)." + biHelpUnlock, Default: "2", Kind: BIFloat, Min: 1, Max: 10})
	i(biBossWakeAttempts, BIGroupLimits, "Boss wake attempts", "Deliveries of one boss item before it is left to the owner.", 3, 1, 20)
	i(biPlannerAttempts, BIGroupLimits, "Planner wake attempts", "Times a wake row is typed before the planner counts as stuck and is restarted.", 3, 1, 20)
	i(biResumeWindowH, BIGroupTiming, "Resume window (hours)", "Window in which resume_max counts planner and boss reopens.", 24, 1, 720)
	i(BIWorkflowSilentMax, BIGroupLimits, "Workflow silent reviewer ends", "Reviewer ends with no result before a workflow run stops.", 2, 1, 10)
	i(BIWorkflowTestFails, BIGroupLimits, "Workflow local test failures", "Failed affected runs per workflow run before it stops for the owner.", 3, 1, 20)
	i(BIWorkflowTestsStale, BIGroupTiming, "Workflow local test stale (minutes)", "A local test run with no result after this is an error.", 30, 5, 600)
	i(BIWorkflowSpawnRetries, BIGroupLimits, "Workflow spawn retries", "Spawn refusals in a row retried before the engine acts.", 5, 1, 50)
	i(BIWorkflowPushRefusals, BIGroupLimits, "Workflow push refusals", "Refused landing pushes before a workflow run stops.", 3, 1, 20)
	i(BIWorkflowHandoffMax, BIGroupLimits, "Workflow handoff refusals", "Refused handoffs before a workflow run stops.", 3, 1, 20)
	i(BIWorkflowBuildAlert, BIGroupTiming, "Workflow build alert repeat (minutes)", "Repeat interval of the workflow build alert.", 60, 5, 1440)
	i(biLargeCriteria, BIGroupLimits, "Large task: criteria", "A task with at least this many acceptance criteria is large (task_workflows=large).", 4, 1, 100)
	i(biLargePaths, BIGroupLimits, "Large task: scope paths", "A task with at least this many scope paths is large (task_workflows=large).", 6, 1, 100)
	i(biStableFailAlert, BIGroupLimits, "Stable pass failures before alert", "Failed stable passes in a row before the owner is alerted.", 3, 1, 50)
	i(biUpdateMaxStarts, BIGroupLimits, "Update starts before rollback", "Daemon starts of a new build without a completed pass before it is rolled back.", 3, 1, 20)
	i(biPRSweepMax, BIGroupCapacity, "PRs per sweep", "PRs looked at per pass (the gh rate limit is shared).", 10, 1, 200)
	i(biRefreshSlotMin, BIGroupTiming, "Base refresh slot (minutes)", "Longest hold of a repo's base-refresh slot.", 40, 5, 600)
	i(biLocalCIAgedMin, BIGroupTiming, "Local CI aged job (minutes)", "A local CI job older than this goes ahead of younger ones.", 20, 1, 600)
	i(biCIMachineGraceS, BIGroupTiming, "Local CI machine grace (seconds)", "How long a waiting gate bears an unreachable machine.", 180, 10, 3600)
	i(biGateBaseBudgetS, BIGroupTiming, "Gate base-commit budget (seconds)", "Total time for proofs run again on the base commit; 0 runs none there.", 480, 0, 3600)
	i(biGateHookTimeoutS, BIGroupTiming, "Gate hook timeout (seconds)", "Timeout of the Stop-hook gate; also written into new sessions' settings.", 1800, 60, 7200)
	i(biGateAffectedS, BIGroupTiming, "Gate affected-tests limit (seconds)", "Wall limit of the native `hivemill affected` gate.", 1800, 60, 7200)
	i(biAffectedBudgetS, BIGroupTiming, "Affected tests budget (seconds)", "Deadline the gate passes to `hivemill affected --budget`.", 1200, 60, 7200)
	i(biSessionReadyS, BIGroupTiming, "Session ready wait (seconds)", "Wait for a new session to be ready, then close and retry.", 90, 10, 600)
	registerBuiltin(Builtin{Key: biPermissionMode, Group: BIGroupOther, Label: "Session permission mode",
		Help: "The --permission-mode of every role session." + biHelpUnlock, Default: "auto", Kind: BIChoice, Options: biPermissionModes})
	i(biJudgeDiffMax, BIGroupLimits, "Judge diff size (characters)", "Characters of the diff the judge gets.", 60000, 1000, 1000000)
	i(biJudgeStartMax, BIGroupLimits, "Judge start failures", "Passes per round on which a clone-mode judge may fail to start.", 10, 1, 100)
	i(biCILogJobs, BIGroupLimits, "CI log jobs", "Failed CI jobs whose logs go into the resume.", 10, 1, 100)
	i(biCILogTotal, BIGroupLimits, "CI log total (bytes)", "Total CI log tail put into the resume (one `hc send` argument).", 60000, 1000, 200000)
	i(biCILogLines, BIGroupLimits, "CI log lines", "Lines per CI log tail in the resume.", 80, 5, 2000)
	i(biPreflightTTLMin, BIGroupTiming, "Preflight pass cache (minutes)", "How long a passing project preflight is reused.", 60, 1, 1440)
	i(biPreflightFailMin, BIGroupTiming, "Preflight fail cache (minutes)", "How long a failing project preflight is reused.", 5, 1, 1440)
	i(biGoCacheIdleD, BIGroupTiming, "Go cache idle (days)", "Go build caches idle this long are emptied above disk_trim_pct.", 7, 1, 365)
	i(biTmpIdleH, BIGroupTiming, "Temp leftovers idle (hours)", "Temp leftovers idle this long are removed.", 3, 1, 720)
	i(biTmpPressureIdleH, BIGroupTiming, "Temp under pressure idle (hours)", "Same, on a temp filesystem under pressure.", 2, 1, 720)
	i(biTmpScratchIdleH, BIGroupTiming, "Scratch folders idle (hours)", "hivemill-* and session scratch folders idle this long are removed.", 24, 1, 720)
	i(biUnknownWtIdleD, BIGroupTiming, "Stray worktrees entry (days)", "Age at which an entry of worktrees/ that is no task worktree is removed.", 14, 1, 365)
	i(biTmpWarnPct, BIGroupLimits, "Temp warning (%)", "Temp filesystem use that raises a health alert.", 90, 10, 100)
	i(biDiskWarnPct, BIGroupLimits, "Disk warning (%)", "Disk use that raises a health alert.", 85, 10, 100)
	i(biUsageHaltPct, BIGroupLimits, "Usage halt line (%)", "Where the Spend and Guardrails pages draw the weekly halt line. It moves the line on the page only: the halt itself runs outside hivemill.", 95, 1, 100)
	i(biFlowWaitWarnS, BIGroupUI, "Flow wait warning (seconds)", "A wait in the flow diagram shown as a warning.", 600, 10, 86400)
	i(biFlowWaitBadS, BIGroupUI, "Flow wait bad (seconds)", "A wait in the flow diagram shown as bad.", 3600, 10, 604800)
	i(BIGuardExportMaxAgeS, BIGroupTiming, "Guard export max age (seconds)", "The guard fails closed when its export is older than this. It travels in the guard export, so it applies from the next export (about a minute).",
		int(guard.GuardExportMaxAge/time.Second), int(guard.ExportMaxAgeMin/time.Second), int(guard.ExportMaxAgeCeil/time.Second))
	i(biReleaseTimeoutMin, BIGroupTiming, "Release command limit (minutes)", "Each release_cmd call.", 120, 5, 1440)
	i(biTsrCacheTTLS, BIGroupTiming, "Taskosaur cache (seconds)", "How fresh Taskosaur data must be when the realtime feed is down.", 30, 5, 3600)
	i(biObsStaleMin, BIGroupUI, "Machine stale after (minutes)", "A machine's last event is shown as stale after this.", 30, 1, 1440)
	registerBuiltin(Builtin{Key: biFlowCostShareWarn, Group: BIGroupUI, Label: "Unattributed cost warning (share)",
		Help: "Share of unattributed or overhead cost in the flow that warns, from 0 to 1." + biHelpUnlock, Default: "0.25", Kind: BIFloat, Min: 0, Max: 1})
	i(biUITasksPage, BIGroupUI, "Tasks page size", "Tasks per page on the Tasks list.", 50, 5, 1000)
	i(biUITasksMax, BIGroupUI, "Tasks listed at most", "Most tasks the Tasks list shows.", 5000, 50, 100000)
	i(biUIChangelogPage, BIGroupUI, "Changelog page size", "Entries per page on the Changelog.", 50, 5, 1000)
	i(biUIBoardCards, BIGroupUI, "Board cards", "Cards kept per board group.", 30, 1, 500)
	i(biUIBoardShown, BIGroupUI, "Board items shown", "Items shown per board panel before a 'more' line.", 5, 1, 100)
	i(biUITranscriptTurns, BIGroupUI, "Transcript turns", "Newest transcript turns shown.", 500, 10, 10000)
	i(biUIFlowHistory, BIGroupUI, "Flow history rows", "Rows per page of the flow history.", 50, 5, 1000)
	i(biUINeedsShown, BIGroupUI, "Needs-you rows shown", "Rows of 'Needs you' shown before 'more'.", 8, 1, 100)
	i(biUINeedsMax, BIGroupUI, "Needs-you rows in the API", "Most 'Needs you' rows the summary carries.", 60, 1, 1000)
	i(biUISearchMax, BIGroupUI, "Settings search length", "Longest settings search, in characters.", 100, 10, 1000)
	i(biUIAgentsEndedMax, BIGroupUI, "Ended agents listed", "Ended agents listed on the Machines page.", 20, 0, 500)
	i(biUIAgentsEndedH, BIGroupUI, "Ended agents window (hours)", "Ended agents are listed for this long.", 24, 1, 720)
	i(biUINowShown, BIGroupUI, "Rows on Now", "Rows shown on the Now panel.", 8, 1, 100)
	i(biUIChartMinDays, BIGroupUI, "Chart minimum span (days)", "Shortest span of a chart.", 14, 1, 365)
	i(biUINavShown, BIGroupUI, "Sidebar items", "Goals or tasks in the sidebar before 'N more'.", 5, 1, 100)
	i(biUINavDoneGoals, BIGroupUI, "Sidebar done goals", "Done goals behind the sidebar's '+'.", 5, 0, 100)
	i(biUINavStoppedGoals, BIGroupUI, "Sidebar stopped goals", "Stopped goals behind the sidebar's '+'.", 3, 0, 100)
	i(biUINavDoneTasks, BIGroupUI, "Sidebar done tasks", "Done tasks behind the sidebar's '+'.", 3, 0, 100)
	i(biUIDefaultDays, BIGroupUI, "Default range (days)", "Range of the range pages when the address names none.", 30, 1, 3650)
	i(biUIFailedWindowH, BIGroupUI, "Failed window (hours)", "Window for 'failed' in the summary.", 24, 1, 720)
	i(biUIUsageNearPts, BIGroupUI, "Usage near (points)", "Points below the stop at which a usage meter shows 'near'.", 10, 1, 50)
	i(biUILimitNearPct, BIGroupUI, "Limit near (%)", "Share of a limit shown as near.", 80, 1, 100)
	i(biUserCacheIdleD, BIGroupTiming, "User cache idle (days)", "User cache folders idle this long are removed.", 7, 1, 365)
	i(biMaestroKeepD, BIGroupTiming, "Maestro output kept (days)", "Maestro test output older than this is removed.", 7, 1, 365)
	i(biGoCacheTrimKeepH, BIGroupTiming, "Go cache trim keeps (hours)", "Go build cache entries used more recently than this are never trimmed.", 24, 1, 720)
	i(biGoCacheTrimPct, BIGroupLimits, "Go cache trim target (%)", "A Go cache over go_cache_max_gb is trimmed to this share of it.", 80, 10, 100)
	i(biCleanStaleN, BIGroupLimits, "Clean misses before an alert", "Clean intervals without a success before the health alert.", 3, 1, 100)
	i(biCleanEarlyRecentMin, BIGroupTiming, "Early reclaim spares (minutes)", "Files written more recently survive the early reclaim under disk pressure.", 30, 1, 1440)
	i(biTmpSizeRecentMin, BIGroupTiming, "Temp size trim spares (minutes)", "Sessions written more recently are never trimmed by size.", 30, 1, 1440)
	i(biCIRerunTries, BIGroupLimits, "CI rerun tries", "`gh run rerun` attempts for a cancelled CI run.", 5, 1, 50)
	i(biCIRerunGapMin, BIGroupTiming, "CI rerun gap (minutes)", "A cancelled CI run is rerun at most once per this.", 10, 1, 1440)
	i(biLocalCIFallbackJobs, BIGroupCapacity, "Local CI fallback slots", "Slots when local_ci_jobs=auto cannot read the machine.", 1, 1, 64)
	i(biMachineUpdateTries, BIGroupLimits, "Machine update tries", "Pushes of one build to a machine before it is left alone.", 3, 1, 50)
	i(biDaemonLockFreshMin, BIGroupTiming, "Daemon lock freshness (minutes)", "The daemon lock and watchdog limit (at least 3 passes).", 15, 3, 240)
	i(biStandbyTimeoutMin, BIGroupTiming, "Standby check limit (minutes)", "Wall limit of one standby check.", 30, 1, 1440)
	i(biUpstreamTimeoutS, BIGroupTiming, "Upstream call limit (seconds)", "One ssh call to the upstream factory.", 60, 5, 3600)
	i(biStartupBackupAgeMin, BIGroupTiming, "Startup backup gap (minutes)", "No new startup snapshot when one is newer than this.", 5, 1, 1440)
	i(biCredentialSkipMin, BIGroupTiming, "Credential check skip (minutes)", "A machine whose credential check failed is skipped this long.", 10, 1, 1440)
	i(biRequiredMinRunS, BIGroupTiming, "Required check minimum (seconds)", "Least time a required check is started with.", 30, 0, 3600)
	i(biReapWaitS, BIGroupTiming, "Reap wait (seconds)", "A new attempt waits this long for a reap in flight.", 30, 1, 600)
	i(biMachineReapS, BIGroupTiming, "Remote reap limit (seconds)", "One reap on a remote machine.", 80, 10, 600)
	i(biBuildCopGuardH, BIGroupTiming, "Build cop memory (hours)", "How long a settled guard incident is remembered.", 24, 1, 720)
	i(biUsageRemoteSkewS, BIGroupTiming, "Usage clock skew (seconds)", "Allowed clock skew of a remote usage reading.", 60, 0, 3600)
	i(biLoadTTLS, BIGroupTiming, "Load reading cache (seconds)", "How long one reading of a machine's load holds.", 60, 1, 3600)
	i(biLocalCISizeTTLS, BIGroupTiming, "CI slot reading cache (seconds)", "Cache of the CPU and memory reading used for auto slots.", 60, 1, 3600)
	i(biGHTimeoutS, BIGroupTiming, "gh call limit (seconds)", "One gh call.", 120, 5, 3600)
	i(biHCTimeoutS, BIGroupTiming, "hc call limit (seconds)", "One hc call.", 90, 5, 3600)
	i(biHCCheckTimeoutS, BIGroupTiming, "hc check limit (seconds)", "The hc call of the session preflight.", 20, 1, 600)
	i(biGitTimeoutS, BIGroupTiming, "git call limit (seconds)", "One git call.", 180, 5, 3600)
	i(biTsrTimeoutS, BIGroupTiming, "Taskosaur request limit (seconds)", "One Taskosaur API request.", 15, 1, 300)
	i(biTsrTries, BIGroupLimits, "Taskosaur tries", "Tries of one Taskosaur API request.", 3, 1, 10)
	i(biTsrFeedMaxDelayS, BIGroupTiming, "Taskosaur feed backoff cap (seconds)", "Longest wait before the realtime feed reconnects.", 60, 2, 3600)
	i(biTsrMaxStreams, BIGroupCapacity, "Taskosaur feed streams", "Concurrent Taskosaur feed streams to the console.", 32, 1, 1000)
	i(biHubTTLS, BIGroupTiming, "Peer factory refresh (seconds)", "A peer factory is asked at most this often.", 15, 1, 3600)
	i(biHubStaleS, BIGroupTiming, "Peer factory stale (seconds)", "A peer answer older than this is marked stale.", 60, 1, 86400)
	i(biHubTimeoutS, BIGroupTiming, "Peer factory limit (seconds)", "One peer factory's answer.", 3, 1, 60)
	i(biPollingTTLS, BIGroupTiming, "Polling spend cache (seconds)", "One read of the transcripts serves the polling spend this long.", 300, 10, 86400)
	i(biPlannerWakeBytes, BIGroupLimits, "Planner wake line (bytes)", "Size of one planner wake line.", 600, 100, 10000)
	i(biBossBriefMax, BIGroupLimits, "Boss brief size (bytes)", "Size of the boss brief.", 1500, 200, 20000)
	i(BIBossInboxMax, BIGroupLimits, "Boss inbox size (characters)", "Inbox characters added to each owner prompt. It travels in the guard export.", 8000, guard.BossInboxMaxMin, guard.BossInboxMaxCeil)
	i(BIDefaultGoalPriority, BIGroupOther, "Default goal priority", "Priority of a new goal when none is given (lower dispatches first).", 2, 0, 99)
	i(BIDefaultTaskPriority, BIGroupOther, "Default task priority", "Priority of a new task when none is given (lower dispatches first).", 1, 0, 99)
	i(biSpendBigContext, BIGroupLimits, "Spend: big context (tokens)", "A session whose average context per request is above this is flagged.", 200000, 1000, 2000000)
	registerBuiltin(Builtin{Key: biSpendChatterShare, Group: BIGroupLimits, Label: "Spend: chatter share",
		Help: "Tiny turns above this share of all requests are flagged, from 0 to 1." + biHelpUnlock, Default: "0.3", Kind: BIFloat, Min: 0, Max: 1})
	registerBuiltin(Builtin{Key: biSpendCacheWriteShare, Group: BIGroupLimits, Label: "Spend: cache write share",
		Help: "Cache writes above this share of the cost are flagged, from 0 to 1." + biHelpUnlock, Default: "0.3", Kind: BIFloat, Min: 0, Max: 1})
	registerBuiltin(Builtin{Key: biCursorModels, Group: BIGroupModels, Label: "Cursor org models",
		Help: "The models the Cursor org may use, in order." + biHelpUnlock, Default: strings.Join(tokens.DefaultCursorModels, BIListSep), Kind: BIList})
	return reg
}

// The Runner's built-in values, one getter per key (read each use, so a change applies on the next pass).

func (r *Runner) biConflictRounds() int { return BuiltinInt(r.Store, biConflictRounds) }
func (r *Runner) biSessionIdle() time.Duration {
	return BuiltinDur(r.Store, biSessionIdleMin, time.Minute)
}
func (r *Runner) biWorkGrace() time.Duration { return BuiltinDur(r.Store, biWorkGraceMin, time.Minute) }
func (r *Runner) biProofTimeout() time.Duration {
	return BuiltinDur(r.Store, biProofTimeoutS, time.Second)
}
func (r *Runner) biOverloadPerCPU() float64 { return BuiltinFloat(r.Store, biOverloadPerCPU) }
func (r *Runner) biBossWakeGap() time.Duration {
	return BuiltinDur(r.Store, biBossWakeGapS, time.Second)
}
func (r *Runner) biBossWakeAck() time.Duration {
	return BuiltinDur(r.Store, biBossWakeAckS, time.Second)
}
func (r *Runner) biBossWakeAttempts() int { return BuiltinInt(r.Store, biBossWakeAttempts) }
func (r *Runner) biPromoteAfter() time.Duration {
	return BuiltinDur(r.Store, biChannelPromoteH, time.Hour)
}
func (r *Runner) biPRDropGrace() time.Duration {
	return BuiltinDur(r.Store, biPRDropGraceMin, time.Minute)
}
func (r *Runner) biAtticKeep() time.Duration { return BuiltinDur(r.Store, biAtticKeepD, 24*time.Hour) }
func (r *Runner) biPlannerAttempts() int     { return BuiltinInt(r.Store, biPlannerAttempts) }
func (r *Runner) biResumeWindow() time.Duration {
	return BuiltinDur(r.Store, biResumeWindowH, time.Hour)
}
func (r *Runner) biStableFailAlert() int { return BuiltinInt(r.Store, biStableFailAlert) }
func (r *Runner) biUpdateMaxStarts() int { return BuiltinInt(r.Store, biUpdateMaxStarts) }
func (r *Runner) biPRSweepMax() int      { return BuiltinInt(r.Store, biPRSweepMax) }
func (r *Runner) biRefreshSlot() time.Duration {
	return BuiltinDur(r.Store, biRefreshSlotMin, time.Minute)
}
func (r *Runner) biCIAged() time.Duration { return BuiltinDur(r.Store, biLocalCIAgedMin, time.Minute) }
func (r *Runner) biCIMachineGrace() time.Duration {
	return BuiltinDur(r.Store, biCIMachineGraceS, time.Second)
}
func (r *Runner) biGateBaseBudget() time.Duration {
	if d, ok := biBaseBudgetTest.Load(r); ok { // a test's sub-second budget
		return d.(time.Duration)
	}
	return BuiltinDur(r.Store, biGateBaseBudgetS, time.Second)
}

// biBaseBudgetTest holds a test's gate base budget per Runner: the key counts whole seconds, a test needs less.
var biBaseBudgetTest sync.Map

func (r *Runner) biGateHookTimeout() time.Duration {
	return BuiltinDur(r.Store, biGateHookTimeoutS, time.Second)
}
func (r *Runner) biGateAffected() time.Duration {
	return BuiltinDur(r.Store, biGateAffectedS, time.Second)
}
func (r *Runner) biAffectedBudget() int { return BuiltinInt(r.Store, biAffectedBudgetS) }
func (r *Runner) biSessionReady() time.Duration {
	return BuiltinDur(r.Store, biSessionReadyS, time.Second)
}
func (r *Runner) biPermissionMode() string { return BuiltinStr(r.Store, biPermissionMode) }
func (r *Runner) biJudgeDiffMax() int      { return BuiltinInt(r.Store, biJudgeDiffMax) }
func (r *Runner) biJudgeStartMax() int     { return BuiltinInt(r.Store, biJudgeStartMax) }
func (r *Runner) biCILogJobs() int         { return BuiltinInt(r.Store, biCILogJobs) }

// biLarge is task_workflow_large_criteria and _paths.
func (r *Runner) biLarge() (criteria, paths int) {
	return BuiltinInt(r.Store, biLargeCriteria), BuiltinInt(r.Store, biLargePaths)
}

// biProofTimeoutMax is the highest proof_timeout_s: BoundedProof, run on a worker without the store, accepts up to it.
const biProofTimeoutMax = 7200 * time.Second

// forkGateHookRe is the timeout of the `hivemill gate hook` Stop hook in a rendered role settings file.
var forkGateHookRe = regexp.MustCompile(`("command":\s*"[^"]*hivemill gate hook",\s*"timeout":\s*)\d+`)

// forkGateHookTimeout writes gate_hook_timeout_s into the Stop hook of text, so the hook and the runner's own limit
// cannot drift; 0 keeps the template's.
func forkGateHookTimeout(text string, d time.Duration) string {
	if d <= 0 {
		return text
	}
	return forkGateHookRe.ReplaceAllString(text, "${1}"+strconv.Itoa(int(d/time.Second)))
}

// The console's display values (HM-175) are read in page code that has no store: a snapshot of every built-in value,
// taken with the price table on each pass and request (forkApplyPrices).
// shortcut: one snapshot per process, like the price table; a test that sets one must not run in parallel.
var biSnap atomic.Pointer[map[string]string]

func forkSnapBuiltins(c Cfger) {
	m := make(map[string]string, len(builtinRegistry))
	for _, b := range builtinRegistry {
		m[b.Key] = BuiltinStr(c, b.Key)
	}
	biSnap.Store(&m)
}

type biSnapCfg struct{}

func (biSnapCfg) Cfg(key string) string {
	if m := biSnap.Load(); m != nil {
		return (*m)[key]
	}
	return ""
}

// biUI is a display value from the snapshot (the default before the first request).
func biUI(key string) int                                  { return BuiltinInt(biSnapCfg{}, key) }
func biUIDur(key string, unit time.Duration) time.Duration { return BuiltinDur(biSnapCfg{}, key, unit) }
func biUIFloat(key string) float64                         { return BuiltinFloat(biSnapCfg{}, key) }

func (r *Runner) biCILogTotal() int { return BuiltinInt(r.Store, biCILogTotal) }
func (r *Runner) biCILogLines() int { return BuiltinInt(r.Store, biCILogLines) }
func (r *Runner) biPreflightTTL() time.Duration {
	return BuiltinDur(r.Store, biPreflightTTLMin, time.Minute)
}
func (r *Runner) biPreflightFail() time.Duration {
	return BuiltinDur(r.Store, biPreflightFailMin, time.Minute)
}
func (r *Runner) biGoCacheIdle() time.Duration {
	return BuiltinDur(r.Store, biGoCacheIdleD, 24*time.Hour)
}
func (r *Runner) biTmpIdle() time.Duration { return BuiltinDur(r.Store, biTmpIdleH, time.Hour) }
func (r *Runner) biTmpPressIdle() time.Duration {
	return BuiltinDur(r.Store, biTmpPressureIdleH, time.Hour)
}
func (r *Runner) biTmpScratchIdle() time.Duration {
	return BuiltinDur(r.Store, biTmpScratchIdleH, time.Hour)
}
func (r *Runner) biUnknownWtIdle() time.Duration {
	return BuiltinDur(r.Store, biUnknownWtIdleD, 24*time.Hour)
}
func (r *Runner) biTmpWarnPct() int       { return BuiltinInt(r.Store, biTmpWarnPct) }
func (r *Runner) biDiskWarnPct() int      { return BuiltinInt(r.Store, biDiskWarnPct) }
func (r *Runner) biUsageHaltPct() float64 { return float64(BuiltinInt(r.Store, biUsageHaltPct)) }
func (r *Runner) biReleaseTimeout() time.Duration {
	return BuiltinDur(r.Store, biReleaseTimeoutMin, time.Minute)
}

// HM-176
func (r *Runner) biUserCacheIdle() time.Duration {
	return BuiltinDur(r.Store, biUserCacheIdleD, 24*time.Hour)
}
func (r *Runner) biMaestroKeep() time.Duration {
	return BuiltinDur(r.Store, biMaestroKeepD, 24*time.Hour)
}
func (r *Runner) biGoCacheTrimPct() int { return BuiltinInt(r.Store, biGoCacheTrimPct) }
func (r *Runner) biCleanStaleN() int    { return BuiltinInt(r.Store, biCleanStaleN) }
func (r *Runner) biEarlyRecent() time.Duration {
	return BuiltinDur(r.Store, biCleanEarlyRecentMin, time.Minute)
}
func (r *Runner) biTmpSizeRecent() time.Duration {
	return BuiltinDur(r.Store, biTmpSizeRecentMin, time.Minute)
}
func (r *Runner) biRerunTries() int         { return BuiltinInt(r.Store, biCIRerunTries) }
func (r *Runner) biRerunGap() time.Duration { return BuiltinDur(r.Store, biCIRerunGapMin, time.Minute) }
func (r *Runner) biLocalCIFallback() int    { return BuiltinInt(r.Store, biLocalCIFallbackJobs) }
func (r *Runner) biMachineUpdateTries() int { return BuiltinInt(r.Store, biMachineUpdateTries) }
func (r *Runner) biDaemonLockFresh() time.Duration {
	return BuiltinDur(r.Store, biDaemonLockFreshMin, time.Minute)
}
func (r *Runner) biUpstreamTimeout() time.Duration {
	return BuiltinDur(r.Store, biUpstreamTimeoutS, time.Second)
}
func (r *Runner) biStartupBackupAge() time.Duration {
	return BuiltinDur(r.Store, biStartupBackupAgeMin, time.Minute)
}
func (r *Runner) biCredentialSkip() time.Duration {
	return BuiltinDur(r.Store, biCredentialSkipMin, time.Minute)
}
func (r *Runner) biMachineReap() time.Duration {
	return BuiltinDur(r.Store, biMachineReapS, time.Second)
}
func (r *Runner) biRemoteSkew() int        { return BuiltinInt(r.Store, biUsageRemoteSkewS) }
func (r *Runner) biLoadTTL() time.Duration { return BuiltinDur(r.Store, biLoadTTLS, time.Second) }
func (r *Runner) biLocalCISizeTTL() time.Duration {
	return BuiltinDur(r.Store, biLocalCISizeTTLS, time.Second)
}

// biOverride is a test's override of a duration (anything but -1), else the key.
func biOverride(test time.Duration, c Cfger, key string, unit time.Duration) time.Duration {
	if test != -1 {
		return test
	}
	return BuiltinDur(c, key, unit)
}

// biList is a list key's entries (BIList: one per line, blanks dropped).
func biList(c Cfger, key string) []string {
	var out []string
	for _, v := range strings.Split(BuiltinStr(c, key), BIListSep) {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// forkTuneStoreless passes the built-in values of the packages that open no store (tsr, tokens, kit/spend) to them.
func forkTuneStoreless(c Cfger) {
	tsr.SetTuning(BuiltinDur(c, biTsrTimeoutS, time.Second), BuiltinInt(c, biTsrTries), BuiltinDur(c, biTsrFeedMaxDelayS, time.Second))
	tokens.SetCursorModels(biList(c, biCursorModels))
	spend.SetThresholds(BuiltinInt(c, biSpendBigContext), BuiltinFloat(c, biSpendChatterShare), BuiltinFloat(c, biSpendCacheWriteShare))
}
