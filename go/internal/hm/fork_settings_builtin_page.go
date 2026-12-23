package hm

import (
	"net/http"
	"strconv"

	"factory/go/internal/cdp"
	"factory/go/internal/install"
)

// HM-174: the Settings tab "Built-in": the built-in settings by group, each saved and reset through /settings/set
// and /settings/reset like any other key.

const (
	forkBuiltinPath  = "/settings/builtin"
	forkBuiltinTab   = "builtin"
	forkBuiltinLabel = "Built-in"
	forkBuiltinTitle = "Settings: built-in"
	forkBuiltinPlain = "Built-in settings: open this page in a browser.\n"
	forkBrowserTool  = "browser (Chrome for Testing)"
)

// forkBuiltinRow is one built-in setting on the tab (page JSON consoleView.Builtin).
type forkBuiltinRow struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Help    string   `json:"help"`
	Kind    string   `json:"kind"`
	Value   string   `json:"value"`
	Default string   `json:"default"`
	Changed bool     `json:"changed"`
	Options []string `json:"options"`
	Min     float64  `json:"min"`
	Max     float64  `json:"max"`
}

type forkBuiltinGroup struct {
	Name string           `json:"name"`
	Rows []forkBuiltinRow `json:"rows"`
}

type forkBuiltinPage struct {
	Groups []forkBuiltinGroup   `json:"groups"`
	Pinned []install.PinnedTool `json:"pinned"` // HM-176 row 127: shown, not edited
	Flash  string               `json:"flash"`
}

func (s *obsServer) forkBuiltinPageOf() *forkBuiltinPage {
	sq, _ := s.r.Store.(*SQLite)
	byGroup := map[string][]forkBuiltinRow{}
	for _, b := range builtinRegistry {
		row := forkBuiltinRow{Key: b.Key, Label: b.Label, Help: b.Help, Kind: b.Kind, Value: BuiltinStr(s.r.Store, b.Key), Default: b.Default,
			Options: b.Options, Min: b.Min, Max: b.Max}
		if sq != nil {
			_, row.Changed = sq.CfgStored(b.Key)
		}
		byGroup[b.Group] = append(byGroup[b.Group], row)
	}
	pg := &forkBuiltinPage{Groups: []forkBuiltinGroup{}, Pinned: append(install.PinnedTools(), install.PinnedTool{Name: forkBrowserTool, Version: cdp.BrowserVersion})}
	for _, g := range BIGroups {
		if rows := byGroup[g]; len(rows) > 0 {
			pg.Groups = append(pg.Groups, forkBuiltinGroup{Name: g, Rows: rows})
		}
	}
	return pg
}

// forkBuiltinGet answers GET /settings/builtin.
func (s *obsServer) forkBuiltinGet(w http.ResponseWriter, req *http.Request, cv *consoleView) bool {
	if req.URL.Path != forkBuiltinPath {
		return false
	}
	cv.Tab = forkBuiltinTab
	cv.Builtin = s.forkBuiltinPageOf()
	cv.Builtin.Flash = savedLine(req.URL.Query().Get(forkSavedQuery))
	p := s.consoleShell(w, req, forkBuiltinTitle, cv)
	if forkPageJSON(w, req, p, http.StatusOK) {
		return true
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(forkBuiltinPlain)))
	_, _ = w.Write([]byte(forkBuiltinPlain))
	return true
}
