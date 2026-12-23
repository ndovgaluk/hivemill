package main

import (
	"slices"
	"testing"
)

// forkKnowledgebase holds the fork's dated session notes about its Python line; they name files of that line, so the
// docs scan skips the folder (seam S48, like S1 for the doc contracts). Only that folder: see the test below.
const forkKnowledgebase = "knowledgebase"

func forkDocsSkip(rel string) bool { return rel == forkKnowledgebase }

// The skip stays exactly docs/knowledgebase: any other folder or file is scanned, and a note there that names a role
// file still reaches the existence check.
func TestForkDocsSkipOnlyKnowledgebase(t *testing.T) {
	if !forkDocsSkip(forkKnowledgebase) {
		t.Fatal("docs/knowledgebase is not skipped")
	}
	for _, rel := range []string{".", "design", "research", "knowledgebase/x", "fork-taskosaur.md", "Knowledgebase"} {
		if forkDocsSkip(rel) {
			t.Errorf("%q is skipped; only %q may be", rel, forkKnowledgebase)
		}
	}
	if got := docsRoleFiles("see roles/zz-missing.md"); !slices.Equal(got, []string{"roles/zz-missing.md"}) {
		t.Errorf("a missing role file outside the folder is not found by the scan: %q", got)
	}
}
