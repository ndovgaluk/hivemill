package hm

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Links from goals and tasks to Taskosaur keys, and the tsr_web_url setting (docs/fork-taskosaur.md, HM-106). A link
// names exactly one goal or one task; the story-run engine will write them through these functions too.

// TsrKind is what a linked Taskosaur task is to the goal or task: the story itself, or one of its children.
const (
	TsrKindStory = "story"
	TsrKindChild = "child"
)

// TsrConfigDir holds the tsr-url and tsr-token files (tsr.Load): the CLI and the console read the same ones.
func TsrConfigDir(env Env) string { return filepath.Join(env.UserHome, tsrConfigParent, tsrConfigName) }

const (
	tsrConfigParent = ".config"
	tsrConfigName   = "factory"
)

// TsrWebURLKey is the config key of Taskosaur's web address: a key's page is the value + /tasks/ + the key.
const TsrWebURLKey = "tsr_web_url"

const (
	forkTsrTable   = "fork_tsr_links"
	forkTsrColGoal = "goal"
	forkTsrColTask = "task"
	forkTsrSchemaQ = `CREATE TABLE IF NOT EXISTS ` + forkTsrTable + ` (key TEXT NOT NULL, goal TEXT NOT NULL DEFAULT '', task TEXT NOT NULL DEFAULT '', kind TEXT NOT NULL, created TEXT NOT NULL, ` + forkTsrEstimateCols + `, PRIMARY KEY(key, goal, task))`
	// HM-148: the Taskosaur estimate read at link time (empty and 0 until read)
	forkTsrColSize       = "size"
	forkTsrColComplexity = "complexity"
	forkTsrColEstimated  = "estimated"
	// HM-147: the price a run started with, and which run (the attempt's dispatch time, or forkPriceUnitStory)
	forkTsrColPrice     = "price_usd"
	forkTsrColPriceRun  = "price_run"
	forkTsrEstimateCols = forkTsrColSize + ` TEXT NOT NULL DEFAULT '', ` + forkTsrColComplexity + ` INTEGER NOT NULL DEFAULT 0, ` + forkTsrColEstimated +
		` TEXT NOT NULL DEFAULT '', ` + forkTsrColPrice + ` REAL NOT NULL DEFAULT 0, ` + forkTsrColPriceRun + ` TEXT NOT NULL DEFAULT ''`
)

// Taskosaur sizes (HM-148): a link's size counts only when it is one of these.
const (
	TsrSizeXS = "XS"
	TsrSizeS  = "S"
	TsrSizeM  = "M"
	TsrSizeL  = "L"
	TsrSizeXL = "XL"
)

// TsrSizes lists the sizes in order.
var TsrSizes = []string{TsrSizeXS, TsrSizeS, TsrSizeM, TsrSizeL, TsrSizeXL}

// TsrEstimate is a Taskosaur task's size and complexity (1 to 5; 0 is not rated), read when the link is made.
type TsrEstimate struct {
	Size       string
	Complexity int
}

// forkTsrAddCols are the estimate columns, added to a fork_tsr_links made before HM-148.
var forkTsrAddCols = []string{
	forkTsrColSize + ` TEXT NOT NULL DEFAULT ''`, forkTsrColComplexity + ` INTEGER NOT NULL DEFAULT 0`,
	forkTsrColEstimated + ` TEXT NOT NULL DEFAULT ''`, forkTsrColPrice + ` REAL NOT NULL DEFAULT 0`, forkTsrColPriceRun + ` TEXT NOT NULL DEFAULT ''`}

// forkCreateTables is OpenSQLite's schema step (seam S45): upstream's schema and the fork's tables, then the columns
// the fork added to its own tables later.
func forkCreateTables(db *sql.DB, schema string) error {
	if _, err := db.Exec(schema + forkSchema); err != nil {
		return err
	}
	have := map[string]bool{}
	rows, err := db.Query(`SELECT name FROM pragma_table_info('` + forkTsrTable + `')`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return err
		}
		have[n] = true
	}
	rows.Close()
	for _, c := range forkTsrAddCols {
		if name, _, _ := strings.Cut(c, " "); !have[name] {
			if _, err := db.Exec(`ALTER TABLE ` + forkTsrTable + ` ADD COLUMN ` + c); err != nil {
				return err
			}
		}
	}
	return nil
}

var (
	forkTsrKeyRE = regexp.MustCompile(`^[A-Za-z0-9]+-[0-9]+$`)
)

// TsrLink is one row of fork_tsr_links.
type TsrLink struct {
	Key, Goal, Task, Kind, Created string
	TsrEstimate
	Estimated string  // when the estimate was read; "" never
	Price     float64 // the price the run named by PriceRun started with (HM-147); 0 none yet
	PriceRun  string
}

// forkSchema is appended to upstream's schema in OpenSQLite (seam): the fork's tables, created if missing, so a
// database made before the fork gets them on its next open.
const forkSchema = ";\n" + forkTsrSchemaQ + ";\n" + forkHoldsSchemaQ + ";\n" + forkPoolSchemaQ + ";\n"

func forkTsrCheck(key, goal, task string) error {
	if !forkTsrKeyRE.MatchString(key) {
		return fmt.Errorf("taskosaur key %q: must be letters or digits, a dash, then digits (for example DEV-12)", key)
	}
	if (goal == "") == (task == "") {
		return fmt.Errorf("a taskosaur link names exactly one goal or one task")
	}
	return nil
}

// ForkTsrLink records that key belongs to goal or task; linking again is not an error and keeps one row. It records no
// estimate: callers that read Taskosaur use ForkTsrLinkEstimated.
func (s *SQLite) ForkTsrLink(key, goal, task, kind string) error {
	return s.ForkTsrLinkEstimated(key, goal, task, kind, nil)
}

// ForkTsrLinkEstimated is ForkTsrLink with the estimate read from Taskosaur just before (HM-148): linking again refreshes
// it. A nil est keeps what the row has.
func (s *SQLite) ForkTsrLinkEstimated(key, goal, task, kind string, est *TsrEstimate) error {
	if err := forkTsrCheck(key, goal, task); err != nil {
		return err
	}
	if kind != TsrKindStory && kind != TsrKindChild {
		return fmt.Errorf("taskosaur link kind must be %s or %s", TsrKindStory, TsrKindChild)
	}
	if est == nil {
		_, err := s.db.Exec(`INSERT INTO `+forkTsrTable+`(key,goal,task,kind,created) VALUES(?,?,?,?,?) ON CONFLICT DO NOTHING`,
			key, goal, task, kind, s.now())
		return err
	}
	_, err := s.db.Exec(`INSERT INTO `+forkTsrTable+`(key,goal,task,kind,created,`+forkTsrColSize+`,`+forkTsrColComplexity+`,`+
		forkTsrColEstimated+`) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(key,goal,task) DO UPDATE SET `+forkTsrColSize+`=excluded.`+
		forkTsrColSize+`, `+forkTsrColComplexity+`=excluded.`+forkTsrColComplexity+`, `+forkTsrColEstimated+`=excluded.`+
		forkTsrColEstimated, key, goal, task, kind, s.now(), est.Size, est.Complexity, s.now())
	return err
}

// ForkTsrUnlink removes one link; removing a link that is not there is not an error.
func (s *SQLite) ForkTsrUnlink(key, goal, task string) error {
	if err := forkTsrCheck(key, goal, task); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM `+forkTsrTable+` WHERE key=? AND goal=? AND task=?`, key, goal, task)
	return err
}

// ForkTsrLinks is every link, by goal, task, then key.
func (s *SQLite) ForkTsrLinks() ([]TsrLink, error) { return s.forkTsrQuery("", "") }

// ForkTsrLinksOfGoal is the links of one goal.
func (s *SQLite) ForkTsrLinksOfGoal(goal string) ([]TsrLink, error) {
	return s.forkTsrQuery(forkTsrColGoal, goal)
}

// ForkTsrLinksOfTask is the links of one task.
func (s *SQLite) ForkTsrLinksOfTask(task string) ([]TsrLink, error) {
	return s.forkTsrQuery(forkTsrColTask, task)
}

func (s *SQLite) forkTsrQuery(col, val string) ([]TsrLink, error) {
	q := `SELECT key,goal,task,kind,created,` + forkTsrColSize + `,` + forkTsrColComplexity + `,` + forkTsrColEstimated + `,` + forkTsrColPrice + `,` +
		forkTsrColPriceRun + ` FROM ` + forkTsrTable
	var args []any
	if col != "" { // col is forkTsrColGoal or forkTsrColTask, never caller text
		q += ` WHERE ` + col + `=?`
		args = append(args, val)
	}
	rows, err := s.db.Query(q+` ORDER BY goal,task,key`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TsrLink
	for rows.Next() {
		var l TsrLink
		if err := rows.Scan(&l.Key, &l.Goal, &l.Task, &l.Kind, &l.Created, &l.Size, &l.Complexity, &l.Estimated, &l.Price, &l.PriceRun); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// forkDerivedTsr is derived.tsr: the web address and every link by goal and by task, read once per request. With no
// links it is an empty object.
const forkDerivedTsr = "tsr"

var forkTsrWebPrefixes = []string{"http://", "https://"}

type forkTsrRef struct {
	Key  string `json:"key"`
	Kind string `json:"kind"`
}

type forkTsrView struct {
	WebURL string                  `json:"web_url,omitempty"`
	Goals  map[string][]forkTsrRef `json:"goals,omitempty"`
	Tasks  map[string][]forkTsrRef `json:"tasks,omitempty"`
}

// forkTsrDerived reads the links; a store that is not SQLite, or a failed read, gives no links (the pages then show
// no chips, as for an unlinked goal).
func forkTsrDerived(st Store) forkTsrView {
	s, ok := st.(*SQLite)
	if !ok {
		return forkTsrView{}
	}
	links, err := s.ForkTsrLinks()
	if err != nil || len(links) == 0 {
		return forkTsrView{}
	}
	v := forkTsrView{Goals: map[string][]forkTsrRef{}, Tasks: map[string][]forkTsrRef{}}
	if u := s.Cfg(TsrWebURLKey); slices.ContainsFunc(forkTsrWebPrefixes, func(pre string) bool { return strings.HasPrefix(u, pre) }) {
		v.WebURL = u
	}
	for _, l := range links {
		ref := forkTsrRef{Key: l.Key, Kind: l.Kind}
		if l.Goal != "" {
			v.Goals[l.Goal] = append(v.Goals[l.Goal], ref)
		} else {
			v.Tasks[l.Task] = append(v.Tasks[l.Task], ref)
		}
	}
	return v
}
