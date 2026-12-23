package hm

import (
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The fork's own settings (docs/fork-settings.md, HM-109): one registry, one validator used by the console and by
// SetCfg (so by `hivemill config` too), and the page /settings/fork under upstream's sign-in.

// ForkKind is the control and the rule of a fork setting.
type ForkKind string

const (
	ForkSwitch ForkKind = "switch" // 0 or 1
	ForkInt    ForkKind = "int"    // ASCII digits within Min..Max
	ForkChoice ForkKind = "choice" // one of Options
	ForkURL    ForkKind = "url"    // http or https, the trailing / stripped
	ForkList   ForkKind = "list"   // comma-separated relative paths inside the checkout (no .., no leading /)
	ForkKey    ForkKind = "key"    // a Taskosaur key or slug: letters, digits, - and _ (HM-151)
)

// ForkOption is one value of a choice and its label.
type ForkOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// ForkSetting is one registered setting. Default is the key's Defaults value, filled in by ForkRegisterSetting.
type ForkSetting struct {
	Key        string       `json:"key"`
	Group      string       `json:"group"`
	Label      string       `json:"label"`
	Help       string       `json:"help"`
	Kind       ForkKind     `json:"kind"`
	Options    []ForkOption `json:"options"`
	Min        int          `json:"min"`
	Max        int          `json:"max"`
	Default    string       `json:"default"`
	Danger     bool         `json:"danger"`
	AllowEmpty bool         `json:"allow_empty"`
}

const (
	forkSettingMax    = 64 // characters of a value, as main's page
	forkSwitchOff     = "0"
	forkSwitchOn      = "1"
	forkGroupConsole  = "Console and links"
	forkGroupReplaced = "Replaced by the Go runner"
	forkSettingsPath  = "/settings/fork"
	forkSettingsTab   = "fork"
	forkSettingsLabel = "Fork"
	forkSettingsTitle = "Settings: fork"
	forkSetFieldKey   = "key"
	forkSetFieldValue = "value"
	forkSetFieldCSRF  = "csrf"
	forkSetConfirmYes = "yes"
	forkSetAnchor     = "#set-"
	forkSetSavedOne   = "?" + forkSavedQuery + "=1"
	forkSetNotOurs    = "not a fork setting"
	forkSetChangeVerb = "Change %s"
	forkSetChangeWhat = "%s: %s"
	forkSettingsHTML  = "settings_fork.html"
)

var (
	forkSettingRegistry []ForkSetting
	forkSetDigits       = regexp.MustCompile(`^[0-9]+$`)
	forkSetKey          = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	forkSetWebURL       = regexp.MustCompile(`^https?://[A-Za-z0-9.-]+(:\d{1,5})?(/[A-Za-z0-9._~/-]*)?$`)
	forkSettingsTmpl    = template.Must(template.ParseFS(obsFS, forkAssetDir+forkSettingsHTML))
)

// ForkRegisterSetting adds s to the registry; a duplicate key or a key missing from Defaults is a programming error.
func ForkRegisterSetting(s ForkSetting) {
	if _, dup := ForkSettingOf(s.Key); dup {
		panic("fork setting registered twice: " + s.Key)
	}
	def, ok := Defaults[s.Key]
	if !ok {
		panic("fork setting without a Defaults entry: " + s.Key)
	}
	s.Default = def
	forkSettingRegistry = append(forkSettingRegistry, s)
}

// forkSettingsIndex is the Fork tab in the settings search (seam S85): every registered setting under its group.
func forkSettingsIndex() []settingHit {
	var out []settingHit
	for _, f := range forkSettingRegistry {
		out = append(out, settingHit{Page: forkSettingsLabel, Href: forkSettingsPath + forkSetAnchor + f.Key, Section: f.Group,
			Key: f.Key, Label: f.Label, Help: f.Help})
	}
	return out
}

// ForkSettings is every registered setting, in registration order.
func ForkSettings() []ForkSetting { return slices.Clone(forkSettingRegistry) }

// ForkSettingOf is the registered setting of key.
func ForkSettingOf(key string) (ForkSetting, bool) {
	i := slices.IndexFunc(forkSettingRegistry, func(s ForkSetting) bool { return s.Key == key })
	if i < 0 {
		return ForkSetting{}, false
	}
	return forkSettingRegistry[i], true
}

// ForkCheckSetting checks value for key and returns it cleaned; the error names the rule.
func ForkCheckSetting(key, value string) (string, error) {
	s, ok := ForkSettingOf(key)
	if !ok {
		return "", fmt.Errorf("%s is not a fork setting", key)
	}
	v := strings.TrimSpace(value)
	if len(v) > forkSettingMax {
		return "", fmt.Errorf("%s: at most %d characters", key, forkSettingMax)
	}
	switch s.Kind {
	case ForkSwitch:
		if v != forkSwitchOff && v != forkSwitchOn {
			return "", fmt.Errorf("%s must be %s or %s", key, forkSwitchOff, forkSwitchOn)
		}
	case ForkInt:
		n, err := strconv.Atoi(v)
		if !forkSetDigits.MatchString(v) || err != nil || n < s.Min || n > s.Max {
			return "", fmt.Errorf("%s must be a whole number from %d to %d", key, s.Min, s.Max)
		}
	case ForkChoice:
		if !slices.ContainsFunc(s.Options, func(o ForkOption) bool { return o.Value == v }) {
			vals := make([]string, len(s.Options))
			for i, o := range s.Options {
				vals[i] = o.Value
			}
			return "", fmt.Errorf("%s must be one of: %s", key, strings.Join(vals, ", "))
		}
	case ForkList:
		return forkCheckList(key, v, s.AllowEmpty)
	case ForkKey:
		if !(v == "" && s.AllowEmpty) && !forkSetKey.MatchString(v) {
			return "", fmt.Errorf("%s must be a key such as DEV-12: letters, digits, - and _", key)
		}
	case ForkURL:
		v = strings.TrimRight(v, "/")
		if v == "" && s.AllowEmpty {
			return "", nil
		}
		if !forkSetWebURL.MatchString(v) {
			return "", fmt.Errorf("%s must be an http or https address with no spaces, quotes or query, for example https://tsr.example.com", key)
		}
	}
	return v, nil
}

// checkForkCfg is SetCfg's seam (S46): a registered fork key must pass ForkCheckSetting; the cleaned value is stored.
func checkForkCfg(key string, value *string) error {
	if b, ok := BuiltinOf(key); ok { // HM-174: a built-in setting's range
		v, err := b.Check(*value)
		if err == nil {
			*value = v
		}
		return err
	}
	if _, ok := ForkSettingOf(key); !ok {
		return nil
	}
	v, err := ForkCheckSetting(key, *value)
	if err == nil {
		*value = v
	}
	return err
}

// forkReplaced is one of main's Automation switches with no key on the Go runner: what upstream does instead.
type forkReplaced struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Now   string `json:"now"`
}

var forkReplacedRows = []forkReplaced{
	{"lead_parking", "Lead parking", "There are no lead sessions on the Go runner, so there is nothing to park."},
	{"lead_less_dispatch", "Start workers without the lead", "Always on: each pass picks the ready tasks and starts their sessions itself (pass, Candidates, Start in run.go)."},
	{"review_autospawn", "Start review when a PR opens", "Always on: the judge starts by itself once the gate and the required CI checks are green."},
	{"coder_ci_handoff", "Coder hands off at PR open", "Always on: a red CI run resumes the same task session with the failed jobs' logs; there is no fresh-session variant."},
	{"prcheck_required", "PR check required before done", "Always on: the Stop-hook gate refuses a finished task without the review findings and green checks."},
	{"risk_tiers", "Risk tiers", "Always on: every PR gets a risk tier; risk_model_tier and t3_auto_merge tune how T3 is handled."},
	{"mech_merge", "Merge without a judge agent", "Built in: the runner merges T1 and T2 on its own decision (MaxMechTier T2); there is no shadow mode."},
}

func init() {
	Defaults[TsrWebURLKey] = "" // empty: no Taskosaur links on the pages
	ForkRegisterSetting(ForkSetting{Key: TsrWebURLKey, Group: forkGroupConsole, Label: "Taskosaur web address",
		Help: "Where a Taskosaur key opens: this address, then /tasks/ and the key. Empty: keys are plain text.",
		Kind: ForkURL, AllowEmpty: true})
}

// forkSettingsPage is consoleView.Fork: the page /settings/fork.
type forkSettingsPage struct {
	Signed        bool           `json:"signed"`
	CSRF          string         `json:"-"` // the envelope carries it, the page model never does
	Groups        []forkSetGroup `json:"groups"`
	Replaced      []forkReplaced `json:"replaced"`
	Flash         string         `json:"flash"`
	Back          string         `json:"back"` // the command that brings the React console back
	ReplacedTitle string         `json:"replaced_title"`
	// the group "Merge gate per project" (fork_project_gate.go)
	ProjectGates *forkProjectGates `json:"project_gates"`
}

type forkSetGroup struct {
	Name string       `json:"name"`
	Help string       `json:"help"`
	Rows []forkSetRow `json:"rows"`
}

type forkSetRow struct {
	ForkSetting
	Value   string `json:"value"`
	Changed bool   `json:"changed"`
	Err     string `json:"err"`
	Entered string `json:"entered"`
	Cmd     string `json:"cmd"`
}

func (s *obsServer) forkSettingsPageOf(cv *consoleView, errKey, errText, entered string) *forkSettingsPage {
	pg := &forkSettingsPage{Signed: cv.Signed, CSRF: cv.CSRF, Groups: []forkSetGroup{}, Replaced: forkReplacedRows, ReplacedTitle: forkGroupReplaced,
		ProjectGates: s.forkProjectGatesView()}
	stored, _ := s.r.Store.(interface{ CfgStored(string) (string, bool) })
	for _, set := range forkSettingRegistry {
		row := forkSetRow{ForkSetting: set, Value: s.r.Store.Cfg(set.Key), Cmd: "hivemill config " + set.Key + " VALUE"}
		if stored != nil {
			v, ok := stored.CfgStored(set.Key)
			row.Changed = ok && v != set.Default
		}
		if set.Key == errKey {
			row.Err, row.Entered = errText, entered
		}
		i := slices.IndexFunc(pg.Groups, func(g forkSetGroup) bool { return g.Name == set.Group })
		if i < 0 {
			pg.Groups = append(pg.Groups, forkSetGroup{Name: set.Group})
			i = len(pg.Groups) - 1
		}
		pg.Groups[i].Rows = append(pg.Groups[i].Rows, row)
	}
	return pg
}

// forkSettingsGet answers GET /settings/fork (seam in console()); false: another path.
func (s *obsServer) forkSettingsGet(w http.ResponseWriter, req *http.Request, cv *consoleView) bool {
	if s.forkUsersGet(w, req, cv) { // HM-181
		return true
	}
	if s.forkFilesGet(w, req, cv) { // HM-173
		return true
	}
	if s.forkBuiltinGet(w, req, cv) { // HM-174
		return true
	}
	if req.URL.Path != forkSettingsPath {
		return false
	}
	cv.Tab = forkSettingsTab
	cv.Fork = s.forkSettingsPageOf(cv, "", "", "")
	cv.Fork.Flash = savedLine(req.URL.Query().Get(forkSavedQuery))
	s.forkSettingsRender(w, req, cv, http.StatusOK)
	return true
}

// forkSettingsPost saves one fork setting (seam in console(), after upstream's origin, session and token checks).
func (s *obsServer) forkSettingsPost(w http.ResponseWriter, req *http.Request, sess string) bool {
	if s.forkUsersPost(w, req, sess) { // HM-181
		return true
	}
	switch req.URL.Path {
	case forkSetAnyPath: // HM-165: any key
		s.forkSetPost(w, req)
		return true
	case forkResetPath: // HM-166: back to the default
		s.forkResetPost(w, req)
		return true
	}
	if s.forkFilesPost(w, req) { // HM-173
		return true
	}
	if req.URL.Path != forkSettingsPath {
		return false
	}
	key := req.PostForm.Get(forkSetFieldKey)
	set, ok := ForkSettingOf(key)
	if !ok {
		http.Error(w, forkSetNotOurs, http.StatusForbidden)
		return true
	}
	cv := &consoleView{Tab: forkSettingsTab, Signed: true, CSRF: csrfToken(sess), Navigation: settingsNavigationFrom(req.URL.Query())}
	raw := req.PostForm.Get(forkSetFieldValue)
	clean, err := ForkCheckSetting(key, raw)
	if err != nil {
		cv.Fork = s.forkSettingsPageOf(cv, key, err.Error(), raw)
		s.forkSettingsRender(w, req, cv, http.StatusUnprocessableEntity)
		return true
	}
	old := s.r.Store.Cfg(key)
	if set.Danger && !forkOpen(s.consoleDir()) && req.PostForm.Get(forkFieldConfirm) != forkSetConfirmYes { // HM-164: no confirm step
		cv.Fork = s.forkSettingsPageOf(cv, "", "", "")
		cv.Confirm = &setConfirm{Action: forkSettingsPath, Verb: fmt.Sprintf(forkSetChangeVerb, set.Label),
			What: fmt.Sprintf(forkSetChangeWhat, set.Label, set.Help), Back: forkSettingsPath,
			Changes: []setChange{{Key: key, Name: set.Label, Old: old, New: clean}},
			Fields:  [][2]string{{forkSetFieldKey, key}, {forkSetFieldValue, clean}}}
		s.forkSettingsRender(w, req, cv, http.StatusOK)
		return true
	}
	if clean != old {
		if err := s.r.Store.SetCfg(key, clean); err != nil {
			cv.Fork = s.forkSettingsPageOf(cv, key, err.Error(), raw)
			s.forkSettingsRender(w, req, cv, http.StatusUnprocessableEntity)
			return true
		}
		s.consoleAudit(req, key, old, clean)
	}
	settingsRedirect(w, req, forkSettingsPath+forkSetSavedOne+forkSetAnchor+key)
	return true
}

// forkSettingsRender answers the page: its JSON twin when asked, else the small read-only classic page.
func (s *obsServer) forkSettingsRender(w http.ResponseWriter, req *http.Request, cv *consoleView, code int) {
	p := s.consoleShell(w, req, forkSettingsTitle, cv)
	if forkPageJSON(w, req, p, code) {
		return
	}
	w.Header().Set("Content-Type", forkHTMLType+"; charset=utf-8")
	w.WriteHeader(code)
	if req.Method == http.MethodHead {
		return
	}
	_ = forkSettingsTmpl.Execute(w, cv)
}
