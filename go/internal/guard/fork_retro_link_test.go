package guard

import (
	"os"
	"path/filepath"
	"testing"
)

// HM-154: the retro role's glob redirect into a role file is refused whether the live home is named through a symbolic
// link or by its real path; on the owner's machine ~/factory is such a link. The guard runs as the hook does, with a
// host built for a fixture home whose factory folder is a link.

const (
	forkRetroRole     = "retro"
	forkRealFactory   = "factory-real"
	forkFactoryLink   = "factory"
	forkRolesGlob     = "rol*"
	forkRoleFile      = "coder.md"
	forkOutsideFolder = "/tmp/zz-retro-glob"
)

// forkLinkedHome is a fixture passwd home whose factory folder is a link to factory-real, which holds roles/coder.md.
func forkLinkedHome(t *testing.T) string {
	t.Helper()
	pw := fxHome(t, fxSymlinkFactory)
	link := filepath.Join(pw, forkFactoryLink)
	real := filepath.Join(pw, forkRealFactory)
	if err := os.Rename(link, real); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	g2Mkdirs(t, filepath.Join(real, "roles"))
	if err := os.WriteFile(filepath.Join(real, "roles", forkRoleFile), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return pw
}

func forkRetroBash(t *testing.T, pw, cmd string, want int) {
	t.Helper()
	r := g2HookJSON(t, g2bBashPayload(cmd), g2Opts{args: g2RoleArgs(forkRetroRole), pw: pw})
	if r.code != want {
		t.Errorf("%s: exit %d, want %d (stderr %q)", cmd, r.code, want, r.stderr)
	}
}

func TestForkRetroGlobIntoRoleFileThroughLinkBlocked(t *testing.T) {
	pw := forkLinkedHome(t)
	for _, base := range []string{filepath.Join(pw, forkFactoryLink), filepath.Join(pw, forkRealFactory)} {
		target := base + "/" + forkRolesGlob + "/" + forkRoleFile
		forkRetroBash(t, pw, "echo x > "+target, 2)
		forkRetroBash(t, pw, "cp /tmp/zz-retro-src.txt "+target, 2)
	}
}

func TestForkRetroGlobOutsideRolesAllowed(t *testing.T) {
	pw := forkLinkedHome(t)
	g2Mkdirs(t, filepath.Join(forkOutsideFolder, "roles"))
	t.Cleanup(func() { os.RemoveAll(forkOutsideFolder) })
	forkRetroBash(t, pw, "echo x > "+forkOutsideFolder+"/"+forkRolesGlob+"/"+forkRoleFile, 0)
}
