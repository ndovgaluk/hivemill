package guard

import (
	"os"
	"path/filepath"
	"strings"

	"factory/go/internal/shlex"
)

// HM-136 (DVDG-545 on the Go line): no agent reads the Taskosaur connection files (the bearer token and the server
// address the fork's tsr client loads), and a reviewer of the story-run engine edits nothing. Runs first in dispatch
// (seam S88), for every role and the HQ guard alike. No environment variable carries the token: the client reads only
// these files, so there is no variable to hide.

const (
	forkTsrConfigDir        = ".config/factory" // tsr.Load's directory under the account home (hm.TsrConfigDir)
	forkStoryReviewerPrefix = "claude-story-review-"
	forkAgentEnv            = "FACTORY_AGENT"
	forkReviewerRole        = "reviewer"
	forkGlobChars           = "*?["
	forkWordTrim            = "<>|&;()"
)

// forkTsrFiles are tsr.TokenFile and tsr.URLFile, written out: the guard binary imports no package that brings in a
// dependency (ADR 0001, TestGTGuardBuildWorkerGuardHasNoDependencyOutsideThisModule); TestForkTsrFilesMatchTheClient
// pins them to the client's constants.
var forkTsrFiles = []string{"tsr-token", "tsr-url"}

// forkToolBlock is 2 and the reason when the call is refused, else 0 (upstream's rules then run as before).
func forkToolBlock(tool string, data map[string]any, role string) (int, string) {
	if IsPersistEditTool(tool) && role == forkReviewerRole && strings.HasPrefix(os.Getenv(forkAgentEnv), forkStoryReviewerPrefix) {
		return 2, "worker-guard: blocked (" + tool + "): a story reviewer only reads; name what to change in your verdict\n"
	}
	ti := toolInput(data)
	cwd := payloadCwd(data)
	var hit string
	switch tool {
	case "Bash":
		cmd, _ := ti["command"].(string)
		hit = forkTsrInCommand(cmd, cwd)
	case "Read", "Grep", "Glob":
		for _, k := range []string{"file_path", "path", "notebook_path"} {
			if p, _ := ti[k].(string); p != "" && forkTsrPath(p, cwd, tool != "Read") {
				hit = p
			}
		}
	}
	if hit != "" {
		return 2, "worker-guard: blocked (" + pyRepr(hit) + "): no agent reads the Taskosaur token or address files\n"
	}
	return 0, ""
}

// forkTsrInCommand is the word of cmd that names or reaches a Taskosaur file, "" when none does. The file names
// anywhere in the text are refused (any quoting, variable or relative form); every other word is resolved (~, cwd,
// globs, symlinks) and compared.
// shortcut: a `cd` earlier in the same command is not followed (words resolve against the payload's cwd), and a name
// built at run time ($(printf ...)) is not seen; the settings Read deny and file mode 0600 are the other layers.
func forkTsrInCommand(cmd, cwd string) string {
	for _, f := range forkTsrFiles {
		if strings.Contains(cmd, f) {
			return f
		}
	}
	words, err := shlex.Split(cmd)
	if err != nil {
		return ""
	}
	for _, w := range words {
		if w = strings.Trim(w, forkWordTrim); w != "" && forkTsrPath(w, cwd, false) {
			return w
		}
	}
	return ""
}

// forkTsrPath reports whether p (after ~, cwd, globs and symlinks) is one of the files; with dirs, also whether it is
// a directory that holds them (a Grep or Glob over it would read them).
func forkTsrPath(p, cwd string, dirs bool) bool {
	p = cfgExpand(p)
	if !strings.HasPrefix(p, "/") {
		if cwd == "" {
			return false
		}
		p = filepath.Join(cwd, p)
	}
	cands := []string{p}
	if strings.ContainsAny(p, forkGlobChars) {
		m, _ := filepath.Glob(p)
		cands = append(cands, m...)
	}
	pw := mustHost().pwDir
	for _, c := range cands {
		for _, q := range []string{pyNormpath(c), pyRealpath(c)} {
			for _, base := range []string{pw, pyRealpath(pw)} {
				for _, f := range forkTsrFiles {
					file := filepath.Join(base, forkTsrConfigDir, f)
					if q == file || (dirs && Under(file, q)) {
						return true
					}
				}
			}
		}
	}
	return false
}
