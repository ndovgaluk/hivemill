package hm

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// HM-176: no owner-tunable value is hidden in the code. A package-level constant or variable named like a tunable and
// set from a number literal fails this test unless it is on builtinScanAllowed with its reason: a new tunable is a
// config key on the Built-in tab (docs/fork-ui.md), never a constant.
var builtinScanName = regexp.MustCompile(`(?i)(TTL|Timeout|Max|Min|Limit|Grace|Idle|Keep|Every|After|Tries|Retries|Cap)$`)

// builtinScanRoots are the module's source roots, from this package's folder.
var builtinScanRoots = []string{"../../internal", "../../cmd"}

// builtinScanned lists the matching declarations as "path:name".
func builtinScanned(t *testing.T, roots []string) []string {
	t.Helper()
	var out []string
	fset := token.NewFileSet()
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel("../..", path)
			for _, decl := range f.Decls {
				g, ok := decl.(*ast.GenDecl)
				if !ok || (g.Tok != token.CONST && g.Tok != token.VAR) {
					continue
				}
				for _, sp := range g.Specs {
					vs := sp.(*ast.ValueSpec)
					for i, n := range vs.Names {
						if i < len(vs.Values) && builtinScanName.MatchString(n.Name) && hasNumber(vs.Values[i]) {
							out = append(out, filepath.ToSlash(rel)+":"+n.Name)
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	sort.Strings(out)
	return out
}

// hasNumber says whether e holds a number literal (15 * time.Minute, 3, 0.25).
func hasNumber(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if l, ok := n.(*ast.BasicLit); ok && (l.Kind == token.INT || l.Kind == token.FLOAT) {
			found = true
		}
		return !found
	})
	return found
}

func TestBuiltinNoHiddenTunables(t *testing.T) {
	for _, d := range builtinScanned(t, builtinScanRoots) {
		if _, ok := builtinScanAllowed[d]; !ok {
			t.Errorf("%s looks like an owner-tunable value: make it a config key on the Built-in tab (fork_settings_builtin.go), or add it to builtinScanAllowed with its reason", d)
		}
	}
}

// The reasons a matching declaration is not a Built-in setting.
const (
	scanKey      = "the default of a config key on the Built-in tab; the code reads the key"
	scanBound    = "a range bound of a config key, not a value of its own"
	scanSafety   = "a safety bound against hostile or broken input; raising it would weaken a guard"
	scanAuthRule = "a sign-in rule fixed by the HM-177 contract (password length, request size, session life)"
	scanTool     = "a CI tool or installer step that runs without a factory store"
	scanSize     = "a size cap of text or a list kept in memory or the DB, not a behaviour the owner tunes"
	scanInner    = "an internal cache or walk limit of one request, below what the owner sees"
	scanAuth     = "the console sign-in lifetimes: the sign-in rework (HM-177) owns them"
	scanDead     = "no code reads it (LoadJudgeCI has no caller)"
	scanTest     = "a test override (-1 means the config key)"
	scanProto    = "fixed by the other side's protocol (Taskosaur's scale, hc's or the feed's limits)"
	scanFlag     = "the default of a command flag the owner sets per project in its review command (--timeout)"
)

// builtinScanAllowed is every matching declaration that stays a constant, with its reason.
var builtinScanAllowed = map[string]string{
	"internal/hm/fork_auth_limit.go:forkAnonPerMin":            scanAuthRule,
	"internal/hm/fork_auth_limit.go:forkEvNameMax":             scanProto,
	"internal/hm/fork_auth_limit.go:forkLoginPerMin":           scanAuthRule,
	"internal/hm/fork_auth_limit.go:forkRateCap":               scanSafety,
	"internal/hm/fork_auth.go:forkLoginLimit":                  scanSafety,
	"internal/hm/fork_auth.go:forkRememberTTL":                 scanAuthRule,
	"internal/hm/fork_auth_store.go:ForkPassMax":               scanAuthRule,
	"internal/hm/fork_auth_store.go:ForkPassMin":               scanAuthRule,
	"cmd/film-render/render.go:filmReadyTimeout":               scanTool,
	"cmd/hivemill/fork_tsr_plan_cmd.go:tsrComplexityMax":       scanProto,
	"cmd/hivemill/gate_dryrun.go:gateDryRunCloneLimit":         scanTool,
	"internal/blockcond/eval.go:releaseListCap":                scanTool,
	"internal/citools/freshbox/command.go:outputLimit":         scanTool,
	"internal/citools/langshare/langshare.go:gitTimeout":       scanTool,
	"internal/citools/langshare/langshare.go:shebangLimit":     scanTool,
	"internal/citools/sizeclass/sizeclass.go:MediumMax":        scanTool,
	"internal/citools/sizeclass/sizeclass.go:SmallMax":         scanTool,
	"internal/ghx/ghx.go:JudgeCITTL":                           scanDead,
	"internal/gitx/gitx.go:rcTimeout":                          scanInner,
	"internal/guard/archive.go:archiveWalkMax":                 scanSafety,
	"internal/guard/archive_list.go:archiveSizeMax":            scanSafety,
	"internal/guard/archive_list.go:tarDepthMax":               scanSafety,
	"internal/guard/archive_list.go:tarHeaderMax":              scanSafety,
	"internal/guard/archive_list.go:tarSparseMax":              scanSafety,
	"internal/guard/archive_list.go:tarStreamMax":              scanSafety,
	"internal/guard/bossinbox.go:BossInboxMaxMin":              scanBound,
	"internal/guard/bossinbox.go:bossInboxLimit":               scanKey,
	"internal/guard/commands.go:curlGlobMax":                   scanSafety,
	"internal/guard/export_ci_prepush.go:ciPrePushGitTimeout":  scanSafety,
	"internal/guard/guardexport.go:ExportMaxAgeMin":            scanBound,
	"internal/guard/ptcheck.go:inflateMax":                     scanSafety,
	"internal/guard/ptcheck.go:ptGitTimeoutMax":                scanSafety,
	"internal/hm/background.go:backgroundReadLimit":            scanSize,
	"internal/hm/boss.go:ownerSaidKeep":                        scanSize,
	"internal/hm/boss.go:ownerSaidMax":                         scanSize,
	"internal/hm/branches.go:auditPRLimit":                     scanSize,
	"internal/hm/clean.go:otherDirMin":                         scanInner,
	"internal/hm/clean.go:sizeTotalLimit":                      scanInner,
	"internal/hm/clean.go:sizeWalkLimit":                       scanInner,
	"internal/hm/fork_control_post.go:forkCtlReasonMax":        scanSize,
	"internal/hm/fork_derived_insights.go:forkChartSlotMax":    scanSize,
	"internal/hm/fork_devdigest.go:DevDigestDefaultTimeout":    scanFlag,
	"internal/hm/fork_devdigest.go:devDigestRequestTimeout":    scanInner,
	"internal/hm/fork_price.go:forkPriceMax":                   scanBound,
	"internal/hm/fork_price.go:forkPriceMin":                   scanBound,
	"internal/hm/fork_rounds.go:ForkJudgeRoundsMax":            scanKey,
	"internal/hm/fork_settings.go:forkSettingMax":              scanBound,
	"internal/hm/fork_settings_builtin.go:biProofTimeoutMax":   scanBound,
	"internal/hm/fork_settings_console.go:ForkSidebarMax":      scanBound,
	"internal/hm/fork_settings_console.go:ForkSidebarMin":      scanBound,
	"internal/hm/fork_settings_set.go:forkValueMax":            scanBound,
	"internal/hm/goal.go:goalMax":                              scanSize,
	"internal/hm/guard_overlay.go:guardOverlayMax":             scanSize,
	"internal/hm/mainci.go:failingOutputMax":                   scanSize,
	"internal/hm/obs_console_auth.go:consoleLoginTTL":          scanAuth,
	"internal/hm/obs_console_auth.go:consoleSessionTTL":        scanAuth,
	"internal/hm/obs_http.go:coreTTL":                          scanInner,
	"internal/hm/obs_logcache.go:obsLogsMax":                   scanSize,
	"internal/hm/obs_refresh.go:obsReloadMin":                  scanInner,
	"internal/hm/obs_settings_guard.go:guardAgeMax":            scanBound,
	"internal/hm/obs_settings_guard.go:guardAgeMin":            scanBound,
	"internal/hm/obs_settings_machines.go:obsMachineLabelsMax": scanSize,
	"internal/hm/obs_skill_catalog.go:skillHeaderLimit":        scanSize,
	"internal/hm/obs_summary.go:needTextMax":                   scanSize,
	"internal/hm/obs_summary.go:summaryTTL":                    scanInner,
	"internal/hm/obs_transcript.go:transcriptLineCap":          scanSize,
	"internal/hm/obs_transcript.go:transcriptTextCap":          scanSize,
	"internal/hm/prbody.go:prWordsMax":                         scanSize,
	"internal/hm/proofrun.go:hcMaxTimeout":                     scanProto,
	"internal/hm/reap.go:reapWaitMax":                          scanTest,
	"internal/hm/release_output.go:releaseLineLimit":           scanSize,
	"internal/hm/release_output.go:releaseOutputLimit":         scanSize,
	"internal/hm/selfupdate.go:suBadKeep":                      scanSize,
	"internal/hm/standby.go:standbyLimit":                      scanTest,
	"internal/hm/trust_write.go:trustJSONLimit":                scanSafety,
	"internal/install/host.go:downloadIdleLimit":               scanTool,
	"internal/install/host.go:httpStatusTimeout":               scanTool,
	"internal/lanecheck/lanecheck.go:fetchTimeout":             scanTool,
	"internal/lanecheck/lanecheck.go:ghTimeout":                scanTool,
	"internal/lanecheck/lanecheck.go:gitTimeout":               scanTool,
	"internal/lanecheck/lanecheck.go:prLimit":                  scanTool,
	"internal/langshare/langshare.go:gitTimeout":               scanTool,
	"internal/macfacts/report.go:ProbeTimeout":                 scanTool,
	"internal/machinesync/machinesync.go:DefaultRunTimeout":    scanTool,
	"internal/machinesync/machinesync.go:DefaultTimeout":       scanTool,
	"internal/nonewpy/nonewpy.go:gitTimeout":                   scanTool,
	"internal/prflow/prflow.go:ghLimit":                        scanTool,
	"internal/tsr/api.go:CostEntriesMax":                       scanProto,
	"internal/tsr/consts.go:MaxTries":                          scanKey,
	"internal/tsr/consts.go:RequestTimeout":                    scanKey,
	"internal/tsr/feed.go:feedPingGrace":                       scanProto,
	"internal/tsr/feed.go:feedReadLimit":                       scanSafety,
	"internal/workflow/merge.go:prWordsMax":                    scanSize,
	"internal/workflow/state.go:failedTestsMax":                scanSize,
}
