package hm

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const forkSeamsDoc = "docs/fork-seams.md"

var forkSeamID = regexp.MustCompile(`^S[0-9]+$`)

type forkSeam struct{ id, file, line string }

// parseForkSeams reads the seam rows of the table in docs/fork-seams.md; `\|` inside a cell is a literal bar, and a
// cell may be a double-backtick code span (for a line that holds a backtick).
func parseForkSeams(doc string) []forkSeam {
	const bar = "\x00"
	var seams []forkSeam
	for row := range strings.SplitSeq(doc, "\n") {
		row = strings.TrimSpace(row)
		if !strings.HasPrefix(row, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(strings.ReplaceAll(row, `\|`, bar), "|"), "|")
		if len(cells) < 3 {
			continue
		}
		cell := func(i int) string {
			return strings.ReplaceAll(strings.TrimSpace(strings.Trim(strings.TrimSpace(cells[i]), "`")), bar, "|")
		}
		if forkSeamID.MatchString(cell(0)) {
			seams = append(seams, forkSeam{cell(0), cell(1), cell(2)})
		}
	}
	return seams
}

func TestForkSeamsPresent(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "roles", "hivemill")); err != nil {
		t.Skip("no repo checkout around this package")
	}
	doc, err := os.ReadFile(filepath.Join(root, forkSeamsDoc))
	if err != nil {
		t.Fatal(err)
	}
	seams := parseForkSeams(string(doc))
	if len(seams) == 0 {
		t.Fatalf("%s lists no seam rows", forkSeamsDoc)
	}
	for _, s := range seams {
		body, err := os.ReadFile(filepath.Join(root, s.file))
		if err != nil {
			t.Errorf("%s: file %s: %v", s.id, s.file, err)
			continue
		}
		if !strings.Contains(string(body), s.line) {
			t.Errorf("%s: %s no longer contains %q", s.id, s.file, s.line)
		}
	}
}

func TestParseForkSeams(t *testing.T) {
	doc := "| Id | File | Line | Why |\n|---|---|---|---|\n| S1 | `a.go` | `x \\|\\| y` | w |\n| S2 | `b.go` | `` x(`y`) `` | w |\n| X1 | b | c | d |\n"
	got := parseForkSeams(doc)
	if len(got) != 2 || got[0] != (forkSeam{"S1", "a.go", "x || y"}) || got[1] != (forkSeam{"S2", "b.go", "x(`y`)"}) {
		t.Fatalf("got %+v", got)
	}
}
