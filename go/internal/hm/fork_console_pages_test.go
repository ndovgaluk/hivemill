package hm

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The tracking table of docs/fork-console-pages.md: one row per page route, with the templates that draw it and a
// hash over them, so an upstream change to a page is noticed by the React screen that copies it.
const (
	forkPagesDoc       = "../../../docs/fork-console-pages.md"
	forkPagesUpdate    = "FORK_PAGES_UPDATE"
	forkTemplateDir    = "assets/obs"
	forkPagesHashLen   = 12
	forkPagesCols      = 6 // Route, Kind, Template files, React screen, Template hash, State
	forkPagesColRoute  = 0
	forkPagesColKind   = 1
	forkPagesColFiles  = 2
	forkPagesColHash   = 4
	forkPagesColState  = 5
	forkPagesStateFork = "fork" // a page only the fork has: no upstream template behind it, so no files and no hash
	forkPagesNone      = "-"
	forkPagesStale     = "upstream changed this page: update the React screen, then the hash"
)

// forkPagesHash is the first forkPagesHashLen hex of the SHA-256 over the files' bytes, in the listed order.
func forkPagesHash(files []string) (string, bool) {
	h := sha256.New()
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(forkTemplateDir, f))
		if err != nil {
			return "", false
		}
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))[:forkPagesHashLen], true
}

func forkPagesCells(line string) []string {
	cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

func TestForkConsolePagesTracked(t *testing.T) {
	doc, err := os.ReadFile(filepath.FromSlash(forkPagesDoc))
	if err != nil {
		t.Fatal(err)
	}
	h := obsFixtureHandler(t)
	lines := strings.Split(string(doc), "\n")
	rows, changed := map[string]bool{}, false
	for i, line := range lines {
		c := forkPagesCells(line)
		if len(c) != forkPagesCols || !strings.HasPrefix(c[forkPagesColRoute], "`/") {
			continue
		}
		route := strings.Trim(c[forkPagesColRoute], "`")
		rows[route] = true
		if fork, msg := forkPagesForkRow(c); fork {
			if msg != "" {
				t.Errorf("%s: %s", route, msg)
			}
			continue
		}
		files := strings.Split(c[forkPagesColFiles], ", ")
		sum, ok := forkPagesHash(files)
		if !ok {
			t.Errorf("%s: a listed template file does not exist under %s: %v", route, forkTemplateDir, files)
			continue
		}
		if w := forkDo(t, h, http.MethodGet, forkTwin(route)); w.Code == http.StatusOK {
			var env struct{ Kind string }
			if json.Unmarshal(w.Body.Bytes(), &env) == nil && env.Kind != c[forkPagesColKind] {
				t.Errorf("%s: the row says kind %q, the page answers %q", route, c[forkPagesColKind], env.Kind)
			}
		}
		if c[forkPagesColHash] == sum {
			continue
		}
		if os.Getenv(forkPagesUpdate) != "" {
			c[forkPagesColHash], changed = sum, true
			lines[i] = "| " + strings.Join(c, " | ") + " |"
			continue
		}
		t.Errorf("%s: template hash %s, the files give %s: %s (%s)", route, c[forkPagesColHash], sum, forkPagesStale, files)
	}
	for _, r := range forkPageRoutes() {
		if !rows[r] {
			t.Errorf("%s: a page route with no row in %s", r, forkPagesDoc)
		}
	}
	if changed {
		if err := os.WriteFile(filepath.FromSlash(forkPagesDoc), []byte(strings.Join(lines, "\n")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// forkPagesForkRow says whether a row is a fork-only page, and what is wrong with it ("" when nothing): such a row
// lists no template and no hash, and only such a row may.
func forkPagesForkRow(c []string) (bool, string) {
	fork := c[forkPagesColState] == forkPagesStateFork
	none := c[forkPagesColFiles] == forkPagesNone && c[forkPagesColHash] == forkPagesNone
	switch {
	case fork && !none:
		return true, "a fork-only page lists no template files and no hash (" + forkPagesNone + ")"
	case !fork && (c[forkPagesColFiles] == forkPagesNone || c[forkPagesColHash] == forkPagesNone):
		return true, "only a row in state " + forkPagesStateFork + " may leave out its templates or hash"
	}
	return fork, ""
}

func TestForkPagesForkRow(t *testing.T) {
	row := func(files, hash, state string) []string {
		return []string{"`" + forkSettingsPath + "`", obsKindSettings, files, "x", hash, state}
	}
	for _, c := range []struct {
		row       []string
		fork, bad bool
	}{
		{row(forkPagesNone, forkPagesNone, forkPagesStateFork), true, false},
		{row("page.html", "abc", forkPagesStateFork), true, true},
		{row(forkPagesNone, forkPagesNone, "done"), true, true},
		{row("page.html", "abc", "done"), false, false},
	} {
		fork, msg := forkPagesForkRow(c.row)
		if fork != c.fork || (msg != "") != c.bad {
			t.Errorf("%v: fork %v, %q", c.row, fork, msg)
		}
	}
}
