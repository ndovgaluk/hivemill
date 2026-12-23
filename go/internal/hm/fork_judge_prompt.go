package hm

import (
	_ "embed"
	"os"
	"path/filepath"
)

// The judge writes each REJECT reason as a rework brief (docs/fork-gates.md, HM-127; owner decision F7): the judge's
// prompt is upstream's task-judge.md followed by the fork's addendum. Upstream's file and its embedded copy stay as
// upstream ships them.

//go:embed assets/fork/judge-rework-brief.md
var forkJudgeAddendum []byte

// The boss follows the story-run steps (HM-143): upstream's boss.md followed by the fork's addendum, the same way.
//
//go:embed assets/fork/boss-story-runs.md
var forkBossAddendum []byte

const (
	forkJudgeUpstream = "task-judge.md"      // upstream's judge prompt under roles/hivemill
	forkJudgeFile     = "fork-task-judge.md" // the prompt the judge is started with
	forkBossUpstream  = "boss.md"            // upstream's boss prompt under roles/hivemill
	forkBossFile      = "fork-boss.md"       // the prompt the boss is started with
)

// forkJudgePrompt is the prompt file to start a session with (seams S74, S75). For upstream's judge prompt it writes
// fork-task-judge.md next to it (roles/hivemill in the home): upstream's prompt as upstream loads it (the home file, else the built-in
// copy) and the addendum, and returns that path. Any other prompt, or any error, returns upstreamPath: the judge must
// always start.
func forkJudgePrompt(upstreamPath string) string {
	return forkAddendumPrompt(upstreamPath, forkJudgeUpstream, forkJudgeFile, forkJudgeAddendum)
}

// forkBossPrompt is forkJudgePrompt for the boss (seam S98): boss.md plus the story-run steps in fork-boss.md.
func forkBossPrompt(upstreamPath string) string {
	return forkAddendumPrompt(upstreamPath, forkBossUpstream, forkBossFile, forkBossAddendum)
}

func forkAddendumPrompt(upstreamPath, upstreamName, outName string, addendum []byte) string {
	if filepath.Base(upstreamPath) != upstreamName {
		return upstreamPath
	}
	b, err := readRoleFile(upstreamPath)
	if err != nil {
		return upstreamPath
	}
	path := filepath.Join(filepath.Dir(upstreamPath), outName)
	if os.MkdirAll(filepath.Dir(path), 0o755) != nil || os.WriteFile(path, append(b, addendum...), 0o644) != nil {
		return upstreamPath
	}
	return path
}
