package hm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// HM-173: the Settings tab "Files": every owner setting kept in a file, in the factory's config table or in an
// environment variable, shown and changed from the console with Reset to default. Secrets are write-only.

const (
	forkFilesPath      = "/settings/files"
	forkFilesTab       = "files"
	forkFilesLabel     = "Files"
	forkFilesTitle     = "Settings: files"
	forkFilesSetPath   = "/settings/files/set"
	forkFilesResetPath = "/settings/files/reset"
	forkFilesAnchor    = "#file-"
	forkFilesPlain     = "Files settings: open this page in a browser.\n"

	// row kinds the React tab draws (screens/settings/Files.tsx FileKind)
	forkFileText   = "text"
	forkFileSecret = "secret"
	forkFileChoice = "choice"
	forkFileLink   = "link" // shown here, changed on the linked row: one place per setting

	forkFileSet    = "set"
	forkFileNotSet = "not set"
	forkFileEnvWin = "The environment variable %s is set (%s) and wins; the stored value applies when it is not set."

	forkModeSecret  = 0o600
	forkModePlain   = 0o644
	forkModeDir     = 0o700
	forkTimeLayout  = "2006-01-02 15:04"
	forkDigestTimer = "hivemill-digest.timer"
	forkDigestPlist = "hivemill.digest.plist"
	forkOtelHeaders = "otel-headers"
	forkCoordOff    = "off"
	forkGOOSDarwin  = "darwin"
)

var (
	forkSSHName      = regexp.MustCompile(`^[A-Za-z0-9._@-]{1,253}$`)
	forkCommitRe     = regexp.MustCompile(`^[0-9a-f]{40}$`)
	forkClockRe      = regexp.MustCompile(`^([01]?\d|2[0-3]):([0-5]\d)$`)
	forkPlistHourRe  = regexp.MustCompile(`(<key>Hour</key>\s*<integer>)\d{1,2}(</integer>)`)
	forkPlistMinRe   = regexp.MustCompile(`(<key>Minute</key>\s*<integer>)\d{1,2}(</integer>)`)
	forkCalendarLine = regexp.MustCompile(`(?m)^(OnCalendar=\S*\s)\d{1,2}:\d{2}(.*)$`)
	errForkNotHere   = errors.New("this row is changed on the page it links to")
)

// forkFileRow is one row of the Files tab (page JSON consoleView.Files.rows).
type forkFileRow struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Help    string   `json:"help"`
	Where   string   `json:"where"` // the file (under the home), the config table or the environment variable
	Kind    string   `json:"kind"`
	Value   string   `json:"value"` // "" for a secret
	Shown   string   `json:"shown"` // what the row shows: the value, or set / not set
	Changed bool     `json:"changed"`
	Options []string `json:"options"`
	Link    string   `json:"link"`     // a link row: where it is changed
	EnvNote string   `json:"env_note"` // an environment variable overrides the stored value
}

type forkFilesPage struct {
	Rows  []forkFileRow `json:"rows"`
	Flash string        `json:"flash"`
}

// forkFileDef is one Files setting: how it is read, written and reset.
type forkFileDef struct {
	key, label, help, where, kind string
	options                       []string
	link                          string
	read                          func(s *obsServer) (string, bool) // value, stored (Reset applies)
	write                         func(s *obsServer, v string) error
	reset                         func(s *obsServer) error
	env                           string // an environment variable that wins over the stored value
}

func (s *obsServer) forkCfgDir(dir, name string) string {
	return filepath.Join(s.r.Env.UserHome, ".config", dir, name)
}

// forkWriteFile writes p atomically: a temporary file renamed over it, mode 0600 for a secret, else the file's own
// mode (0644 for a new one).
func forkWriteFile(p string, data []byte, secret bool) error {
	mode := os.FileMode(forkModePlain)
	if st, err := os.Stat(p); err == nil {
		mode = st.Mode().Perm()
	}
	if secret {
		mode = forkModeSecret
	}
	if err := os.MkdirAll(filepath.Dir(p), forkModeDir); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), "."+filepath.Base(p)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

func forkRemove(p string) error {
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func forkReadTrim(p string) (string, bool) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(b)), true
}

// forkPlainFile is a one-value file under ~/.config/DIR/NAME; check refuses a value the reading code would not parse.
func forkPlainFile(dir, name, label, help string, secret bool, check func(string) error) forkFileDef {
	kind := forkFileText
	if secret {
		kind = forkFileSecret
	}
	d := forkFileDef{key: name, label: label, help: help, where: filepath.Join("~", ".config", dir, name), kind: kind}
	d.read = func(s *obsServer) (string, bool) { return forkReadTrim(s.forkCfgDir(dir, name)) }
	d.write = func(s *obsServer, v string) error {
		if err := check(v); err != nil {
			return err
		}
		return forkWriteFile(s.forkCfgDir(dir, name), []byte(v+"\n"), secret)
	}
	d.reset = func(s *obsServer) error { return forkRemove(s.forkCfgDir(dir, name)) }
	return d
}

func forkCheckURL(v string) error {
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("enter an http or https address")
	}
	return nil
}

func forkCheckOneLine(v string) error {
	if v == "" || strings.ContainsAny(v, "\r\n") {
		return fmt.Errorf("enter one line")
	}
	return nil
}

func forkCheckAbs(v string) error {
	if !filepath.IsAbs(v) {
		return fmt.Errorf("enter an absolute path")
	}
	return nil
}

func forkCheckCoordinator(v string) error {
	if v != forkCoordOff && !forkSSHName.MatchString(v) {
		return fmt.Errorf("enter an ssh name (letters, digits, . _ @ -) or %s", forkCoordOff)
	}
	return nil
}

// haltOverride file fields (obs_spend_tokens.go haltOverride): pct and until (unix seconds).
type forkHaltOverride struct {
	Pct   float64 `json:"pct"`
	Until float64 `json:"until"`
}

func (s *obsServer) forkHaltPath() string { return s.forkCfgDir("hivemill", "halt-override.json") }

func (s *obsServer) forkHaltRead() (forkHaltOverride, bool) {
	var ov forkHaltOverride
	return ov, readJSONFile(s.forkHaltPath(), &ov)
}

func (s *obsServer) forkHaltWrite(ov forkHaltOverride) error {
	b, _ := json.Marshal(ov)
	return forkWriteFile(s.forkHaltPath(), b, false)
}

func forkHaltDefs() []forkFileDef {
	where := filepath.Join("~", ".config", "hivemill", "halt-override.json")
	reset := func(s *obsServer) error { return forkRemove(s.forkHaltPath()) }
	pct := forkFileDef{key: "halt_override_pct", label: "Temporary halt percent", where: where, kind: forkFileText, reset: reset,
		help: "A lower usage halt (percent of the weekly allowance) until the time below. Reset removes the override."}
	pct.read = func(s *obsServer) (string, bool) {
		ov, ok := s.forkHaltRead()
		if !ok || ov.Pct <= 0 {
			return "", ok
		}
		return strconv.FormatFloat(ov.Pct, 'f', -1, 64), true
	}
	pct.write = func(s *obsServer, v string) error {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f <= 0 || f > 100 || math.IsNaN(f) {
			return fmt.Errorf("enter a percent above 0, at most 100")
		}
		ov, _ := s.forkHaltRead()
		ov.Pct = f
		return s.forkHaltWrite(ov)
	}
	until := forkFileDef{key: "halt_override_until", label: "Temporary halt until", where: where, kind: forkFileText, reset: reset,
		help: "Local time, " + forkTimeLayout + ". After it the normal halt applies again."}
	until.read = func(s *obsServer) (string, bool) {
		ov, ok := s.forkHaltRead()
		if !ok || ov.Until <= 0 {
			return "", ok
		}
		return time.Unix(int64(ov.Until), 0).Format(forkTimeLayout), true
	}
	until.write = func(s *obsServer, v string) error {
		t, err := time.ParseInLocation(forkTimeLayout, v, time.Local)
		if err != nil {
			return fmt.Errorf("enter a local time as %s", forkTimeLayout)
		}
		ov, _ := s.forkHaltRead()
		ov.Until = float64(t.Unix())
		return s.forkHaltWrite(ov)
	}
	return []forkFileDef{pct, until}
}

// forkDashboardDefs: one row per field of ~/.config/hivemill/dashboard.json (the herdr-app dashboard); a value is
// JSON (a number, true/false, a "string" or a list).
func (s *obsServer) forkDashboardDefs() []forkFileDef {
	p := s.forkCfgDir("hivemill", "dashboard.json")
	var obj map[string]json.RawMessage
	if b, err := os.ReadFile(p); err != nil || json.Unmarshal(b, &obj) != nil {
		return nil
	}
	var out []forkFileDef
	for _, k := range forkSortedKeys(obj) {
		field := k
		d := forkFileDef{key: "dashboard." + field, label: "Dashboard: " + field, where: filepath.Join("~", ".config", "hivemill", "dashboard.json"),
			kind: forkFileText, help: "A field of the herdr-app dashboard settings, as JSON. Reset removes the field."}
		d.read = func(*obsServer) (string, bool) { return string(obj[field]), true }
		update := func(set func(map[string]json.RawMessage) error) error {
			cur := map[string]json.RawMessage{}
			if b, err := os.ReadFile(p); err == nil && json.Unmarshal(b, &cur) != nil {
				return fmt.Errorf("dashboard.json is not a JSON object; fix it on disk first")
			}
			if err := set(cur); err != nil {
				return err
			}
			b, _ := json.MarshalIndent(cur, "", "  ")
			return forkWriteFile(p, append(b, '\n'), false)
		}
		d.write = func(_ *obsServer, v string) error {
			if !json.Valid([]byte(v)) {
				return fmt.Errorf("enter a JSON value: a number, true or false, a \"string\" or a list")
			}
			return update(func(m map[string]json.RawMessage) error { m[field] = json.RawMessage(v); return nil })
		}
		d.reset = func(*obsServer) error {
			return update(func(m map[string]json.RawMessage) error { delete(m, field); return nil })
		}
		out = append(out, d)
	}
	return out
}

func forkSortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// forkDigestDef is the morning digest's time in the installed systemd timer or launchd agent; a change rewrites the
// unit's time and reloads it.
func forkDigestDef() forkFileDef {
	d := forkFileDef{key: "digest_time", label: "Morning digest time", kind: forkFileText,
		where: filepath.Join("~", ".config", "systemd", "user", forkDigestTimer) + " / " + filepath.Join("~", "Library", "LaunchAgents", forkDigestPlist),
		help:  "When the morning digest is sent, HH:MM local time. Saving rewrites the timer and reloads it."}
	d.read = func(s *obsServer) (string, bool) {
		v, src := digestTime(s.r.Env.UserHome)
		return v, src != srcDefault
	}
	set := func(s *obsServer, v string) error {
		m := forkClockRe.FindStringSubmatch(v)
		if m == nil {
			return fmt.Errorf("enter a time as HH:MM")
		}
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi(m[2])
		timer := filepath.Join(s.r.Env.UserHome, ".config", "systemd", "user", forkDigestTimer)
		if b, err := os.ReadFile(timer); err == nil {
			nb := forkCalendarLine.ReplaceAll(b, []byte(fmt.Sprintf("${1}%02d:%02d${2}", h, mi)))
			if err := forkWriteFile(timer, nb, false); err != nil {
				return err
			}
			s.r.Tools.Sh("", time.Minute, nil, "systemctl", "--user", "daemon-reload")
			s.r.Tools.Sh("", time.Minute, nil, "systemctl", "--user", "restart", forkDigestTimer)
			return nil
		}
		plist := filepath.Join(s.r.Env.UserHome, "Library", "LaunchAgents", forkDigestPlist)
		if b, err := os.ReadFile(plist); err == nil && runtime.GOOS == forkGOOSDarwin {
			nb := forkPlistHourRe.ReplaceAll(b, []byte(fmt.Sprintf("${1}%d${2}", h)))
			nb = forkPlistMinRe.ReplaceAll(nb, []byte(fmt.Sprintf("${1}%d${2}", mi)))
			if err := forkWriteFile(plist, nb, false); err != nil {
				return err
			}
			s.r.Tools.Sh("", time.Minute, nil, "launchctl", "unload", plist)
			s.r.Tools.Sh("", time.Minute, nil, "launchctl", "load", plist)
			return nil
		}
		return fmt.Errorf("the digest timer is not installed (hivemill install sets it up)")
	}
	d.write = set
	d.reset = func(s *obsServer) error {
		b, err := Asset("hivemill.digest.plist.in")
		if err != nil {
			return err
		}
		m := digestPlistRe.FindSubmatch(b)
		if m == nil {
			return fmt.Errorf("the built-in digest time is unreadable")
		}
		h, _ := strconv.Atoi(string(m[1]))
		mi, _ := strconv.Atoi(string(m[2]))
		return set(s, fmt.Sprintf("%02d:%02d", h, mi))
	}
	return d
}

// forkSkillDefs: one row per skill pin of FACTORY_HOME/kit/skills.json. A new pin replaces the old commit (and its
// 12-character prefix in the install line) in the file's text, so nothing else in it moves.
func (s *obsServer) forkSkillDefs() []forkFileDef {
	p := filepath.Join(s.r.Env.Home, "kit", "skills.json")
	skills, _, err := readSkillsJSON(s.r.Env.Home)
	if err != nil {
		return nil
	}
	builtIn := map[string]string{}
	if b, err := Asset("skills.json"); err == nil {
		var reg struct {
			Skills []skillEntry `json:"skills"`
		}
		if json.Unmarshal(b, &reg) == nil {
			for _, e := range reg.Skills {
				builtIn[e.Name] = e.Commit
			}
		}
	}
	var out []forkFileDef
	for _, e := range skills {
		name := e.Name
		d := forkFileDef{key: "skill." + name, label: "Skill pin: " + name, where: filepath.Join("FACTORY_HOME", "kit", "skills.json"), kind: forkFileText,
			help: "The commit of " + e.Repo + " this skill is installed at (40 hex characters). Reset: the built-in pin."}
		d.read = func(s *obsServer) (string, bool) {
			cur := forkSkillCommit(s, name)
			return cur, cur != builtIn[name]
		}
		d.write = func(s *obsServer, v string) error {
			if !forkCommitRe.MatchString(v) {
				return fmt.Errorf("enter a full commit: 40 lowercase hex characters")
			}
			old := forkSkillCommit(s, name)
			b, err := os.ReadFile(p)
			if err != nil || old == "" {
				return fmt.Errorf("kit/skills.json is not in the factory home")
			}
			nb := bytes.ReplaceAll(b, []byte(old), []byte(v))
			nb = bytes.ReplaceAll(nb, []byte(old[:12]), []byte(v[:12]))
			if !json.Valid(nb) {
				return fmt.Errorf("the new pin would break kit/skills.json")
			}
			return forkWriteFile(p, nb, false)
		}
		d.reset = func(s *obsServer) error {
			if builtIn[name] == "" {
				return fmt.Errorf("%s has no built-in pin", name)
			}
			return d.write(s, builtIn[name])
		}
		out = append(out, d)
	}
	return out
}

func forkSkillCommit(s *obsServer, name string) string {
	skills, _, _ := readSkillsJSON(s.r.Env.Home)
	for _, e := range skills {
		if e.Name == name {
			return e.Commit
		}
	}
	return ""
}

// forkFactoryFlagOptions are the values of the merge-gate flags of the factory's config table (consoleFactoryFlags).
var forkFactoryFlagOptions = map[string][]string{"judge_ci_gate": {"pr", "none"}, "red_main_freeze": {"0", "1"}, "stale_policy": {"behind_ok", "strict"}}

// forkFactoryDefs are the factory config table keys (FactoryCfg, not hm_config).
func forkFactoryDefs() []forkFileDef {
	var out []forkFileDef
	add := func(key, help string, options []string, check func(string) error) {
		d := forkFileDef{key: key, label: key, help: help, where: "config table (factory.db)", kind: forkFileText, options: options}
		if options != nil {
			d.kind = forkFileChoice
		}
		d.read = func(s *obsServer) (string, bool) {
			v, err := s.r.Store.FactoryCfgErr(key)
			if err != nil || v == "" {
				return consoleFactoryFlags[key], false
			}
			return v, true
		}
		d.write = func(s *obsServer, v string) error {
			if err := check(v); err != nil {
				return err
			}
			st, ok := s.r.Store.(interface{ SetFactoryCfg(string, string) error })
			if !ok {
				return fmt.Errorf("this store cannot write the config table")
			}
			return st.SetFactoryCfg(key, v)
		}
		d.reset = func(s *obsServer) error {
			st, ok := s.r.Store.(*SQLite)
			if !ok {
				return fmt.Errorf("this store cannot write the config table")
			}
			_, err := st.db.Exec(`DELETE FROM config WHERE key=?`, key)
			return err
		}
		out = append(out, d)
	}
	for _, k := range FactoryKeyNames() {
		key := k
		add(key, FactoryKeys[key], nil, func(v string) error { return CheckFactoryKey(key, v) })
	}
	for _, k := range forkSortedKeys(forkFactoryFlagOptions) {
		opts := forkFactoryFlagOptions[k]
		add(k, consoleOwnerWhy[k], opts, func(v string) error {
			for _, o := range opts {
				if v == o {
					return nil
				}
			}
			return fmt.Errorf("must be one of %s", strings.Join(opts, ", "))
		})
	}
	return out
}

// forkOtelHeadersFile is the stored OTEL_EXPORTER_OTLP_HEADERS; the variable wins when it is set (ForkOTLPHeaders).
func forkOtelHeadersFile(userHome string) string {
	return filepath.Join(userHome, ".config", "hivemill", forkOtelHeaders)
}

// ForkOTLPHeaders is OTLPHeaders of OTEL_EXPORTER_OTLP_HEADERS, else of the value saved on the Files tab.
func ForkOTLPHeaders(env, userHome string) map[string]string {
	if env == "" && userHome != "" {
		env, _ = forkReadTrim(forkOtelHeadersFile(userHome))
	}
	return OTLPHeaders(env)
}

func forkEnvDefs() []forkFileDef {
	headers := forkPlainFile("hivemill", forkOtelHeaders, "OTLP export headers",
		"OTEL_EXPORTER_OTLP_HEADERS for `hivemill obs otel`: k=v,k2=v2, values URL-encoded. Often holds a credential.", true, forkCheckOneLine)
	headers.env = "OTEL_EXPORTER_OTLP_HEADERS"
	link := func(env, label, help, href string) forkFileDef {
		d := forkFileDef{key: env, label: label, help: help, where: "environment: " + env, kind: forkFileLink, link: href}
		d.read = func(*obsServer) (string, bool) { return os.Getenv(env), false }
		return d
	}
	return []forkFileDef{
		headers,
		link("OTEL_EXPORTER_OTLP_ENDPOINT", "OTLP export address", "Used when otel_endpoint is not set; otel_endpoint wins.", forkSetPath+forkSetActLimits+"#set-otel_endpoint"),
		link("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "OTLP traces address", "Used when otel_endpoint is not set; otel_endpoint wins.", forkSetPath+forkSetActLimits+"#set-otel_endpoint"),
		link("SCRUB_TERMS_FILE", "Owner terms file (environment)", "Task sessions get it from scrub_terms_file above; set that row.", forkFilesPath+forkFilesAnchor+"scrub_terms_file"),
		link("console secrets", "Secrets set from the console", "Named secrets (~/.config/hivemill/secrets) are changed on API keys & secrets.", forkSetPath+forkSetActKeys),
	}
}

// forkFileDefs are the Files tab's settings, in the order the tab shows them.
func (s *obsServer) forkFileDefs() []forkFileDef {
	out := []forkFileDef{
		forkPlainFile("factory", "tsr-url", "Taskosaur API address", "Where the factory's Taskosaur tools send requests.", false, forkCheckURL),
		forkPlainFile("factory", "tsr-token", "Taskosaur API token", "The token the factory's Taskosaur tools send.", true, forkCheckOneLine),
		forkPlainFile(tsrConfigName, devDigestURLFile, "DevDigest API address", "Where `hivemill devdigest-gate` asks DevDigest's gate (HM-186); "+devDigestDefaultURL+" when not set.", false, forkCheckURL),
		forkPlainFile(tsrConfigName, devDigestTokenFile, "DevDigest API token", "The token `hivemill devdigest-gate` sends to DevDigest (HM-186).", true, forkCheckOneLine),
		forkPlainFile("factory", "ntfy-topic", "ntfy topic", "The ntfy.sh topic owner alerts are pushed to.", true, forkCheckOneLine),
		forkPlainFile("factory", "gh-worker-ro-token", "GitHub token, read-only", "The token task sessions read GitHub with.", true, forkCheckOneLine),
		forkPlainFile("factory", "gh-worker-rw-token", "GitHub token, read-write", "The token the runner pushes and opens PRs with.", true, forkCheckOneLine),
		forkPlainFile("factory", "live_home", "Extra live home", "Another factory home the guard keeps sessions out of (absolute path).", false, forkCheckAbs),
		forkPlainFile("hivemill", "coordinator", "Coordinator", "On a session machine: the ssh name of the coordinator, or off. A clone's extra lines are kept only by hivemill machine add.", false, forkCheckCoordinator),
	}
	out = append(out, forkHaltDefs()...)
	out = append(out, s.forkDashboardDefs()...)
	out = append(out, forkDigestDef())
	out = append(out, s.forkSkillDefs()...)
	out = append(out, forkFactoryDefs()...)
	return append(out, forkEnvDefs()...)
}

func (d forkFileDef) row(s *obsServer) forkFileRow {
	v, stored := d.read(s)
	r := forkFileRow{Key: d.key, Label: d.label, Help: d.help, Where: d.where, Kind: d.kind, Value: v, Shown: v, Changed: stored,
		Options: d.options, Link: d.link}
	if d.kind == forkFileSecret {
		r.Value, r.Shown = "", forkFileNotSet
		if v != "" {
			r.Shown = forkFileSet
		}
	}
	if d.kind != forkFileSecret && r.Shown == "" {
		r.Shown = forkFileNotSet
	}
	if d.env != "" {
		if ev := os.Getenv(d.env); ev != "" {
			r.EnvNote = fmt.Sprintf(forkFileEnvWin, d.env, forkFileSet)
		}
	}
	return r
}

func (s *obsServer) forkFilesPageOf() *forkFilesPage {
	pg := &forkFilesPage{Rows: []forkFileRow{}}
	for _, d := range s.forkFileDefs() {
		pg.Rows = append(pg.Rows, d.row(s))
	}
	return pg
}

func (s *obsServer) forkFileDef(key string) (forkFileDef, bool) {
	for _, d := range s.forkFileDefs() {
		if d.key == key {
			return d, true
		}
	}
	return forkFileDef{}, false
}

// forkFilesGet answers GET /settings/files.
func (s *obsServer) forkFilesGet(w http.ResponseWriter, req *http.Request, cv *consoleView) bool {
	if req.URL.Path != forkFilesPath {
		return false
	}
	cv.Tab = forkFilesTab
	cv.Files = s.forkFilesPageOf()
	cv.Files.Flash = savedLine(req.URL.Query().Get(forkSavedQuery))
	p := s.consoleShell(w, req, forkFilesTitle, cv)
	if forkPageJSON(w, req, p, http.StatusOK) {
		return true
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(forkFilesPlain))
	return true
}

// forkFilesPost answers POST /settings/files/set (key, value) and /settings/files/reset (key), after upstream's
// origin and token checks. A secret's value never reaches the answer or the audit.
func (s *obsServer) forkFilesPost(w http.ResponseWriter, req *http.Request) bool {
	if req.URL.Path != forkFilesSetPath && req.URL.Path != forkFilesResetPath {
		return false
	}
	key := strings.TrimSpace(req.PostForm.Get(forkSetFieldKey))
	d, ok := s.forkFileDef(key)
	if !ok || d.write == nil {
		msg := fmt.Sprintf(forkSetUnknown, key)
		if ok {
			msg = errForkNotHere.Error()
		}
		http.Error(w, msg, http.StatusUnprocessableEntity)
		return true
	}
	old, _ := d.read(s)
	var err error
	val := ""
	if req.URL.Path == forkFilesResetPath {
		err = d.reset(s)
	} else {
		val = strings.TrimSpace(req.PostForm.Get(forkSetFieldValue))
		if len(val) > forkValueMax {
			err = fmt.Errorf("at most %d characters", forkValueMax)
		} else {
			err = d.write(s, val)
		}
	}
	if err != nil {
		http.Error(w, d.label+": "+err.Error(), http.StatusUnprocessableEntity) // the check's words, never the value
		return true
	}
	now, _ := d.read(s)
	if d.kind == forkFileSecret {
		old, now = "", "" // by name only
	}
	s.consoleAudit(req, d.where+" "+d.key, old, now)
	settingsRedirect(w, req, forkFilesPath+forkSetSavedOne+forkFilesAnchor+key)
	return true
}
