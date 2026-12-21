package forkui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Ported from tests/test_web_flow_bundle.py on the Python line (main).

const (
	staleHint = "the fork UI bundle is stale: run `npm run build` in web/app and commit the result"
	devOnly   = "agentation" // the feedback toolbar is a development tool; the served bundle must not carry it
	markFile  = "main.tsx"
)

var forbiddenJS = []string{"eval(", "new Function("}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := RepoRoot(".")
	if err != nil {
		t.Skip("no repo checkout around this package")
	}
	return root
}

func dirs(t *testing.T) (app, out string) {
	root := repoRoot(t)
	return filepath.Join(root, filepath.FromSlash(AppDir)), filepath.Join(root, filepath.FromSlash(OutDir))
}

// copyApp copies the project without node_modules, as the Python test does with copytree(ignore=node_modules).
func copyApp(t *testing.T, app string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "app")
	for _, rel := range append(mustSources(t, app), "src/"+TestDir+"/setup.ts") {
		b, err := os.ReadFile(filepath.Join(app, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dst, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

func mustSources(t *testing.T, app string) []string {
	t.Helper()
	rels, err := SourceFiles(app)
	if err != nil {
		t.Fatal(err)
	}
	return rels
}

func mustHash(t *testing.T, app string) string {
	t.Helper()
	h, err := SourceHash(app)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestForkBundleFresh(t *testing.T) {
	app, out := dirs(t)
	m, err := ReadManifest(out)
	if err != nil {
		t.Fatalf("%v: %s", err, staleHint)
	}
	if got := mustHash(t, app); m.SourceSHA256 != got {
		t.Fatalf("manifest %s, source %s: %s", m.SourceSHA256, got, staleHint)
	}
	if !slices.Equal(m.Files, BundleFiles) {
		t.Fatalf("manifest files %v, want %v", m.Files, BundleFiles)
	}
}

func TestForkBundleHasNoInlineRequirements(t *testing.T) {
	_, out := dirs(t)
	js, err := os.ReadFile(filepath.Join(out, ScriptName))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range forbiddenJS {
		if strings.Contains(string(js), bad) {
			t.Errorf("%s contains %q, which the console's policy refuses", ScriptName, bad)
		}
	}
}

func TestForkBundleHasNoDevTools(t *testing.T) {
	_, out := dirs(t)
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.Contains(strings.ToLower(e.Name()), devOnly) {
			t.Errorf("bundle folder holds %s", e.Name())
		}
	}
	js, err := os.ReadFile(filepath.Join(out, ScriptName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(js)), devOnly) {
		t.Errorf("%s carries %s", ScriptName, devOnly)
	}
}

func TestOneCharacterChangeInSrcChangesTheHash(t *testing.T) {
	app, _ := dirs(t)
	cp := copyApp(t, app)
	before := mustHash(t, cp)
	f := filepath.Join(cp, SourceDir, markFile)
	b, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, append(b, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	if mustHash(t, cp) == before {
		t.Fatal("a source change left the hash unchanged")
	}
}

func TestTestsDoNotChangeTheHash(t *testing.T) {
	app, _ := dirs(t)
	cp := copyApp(t, app)
	before := mustHash(t, cp)
	if err := os.WriteFile(filepath.Join(cp, SourceDir, TestDir, "extra.test.ts"), []byte("// x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cp, SourceDir, "side"+TestMark+"ts"), []byte("// x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if mustHash(t, cp) != before {
		t.Fatal("a test file changed the hash")
	}
}

func TestSourceHashFraming(t *testing.T) {
	// Same bytes split differently over two files must hash differently (path and NUL framing).
	a, b := t.TempDir(), t.TempDir()
	write := func(root, rel, body string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(a, SourceDir+"/x.ts", "ab")
	write(a, SourceDir+"/y.ts", "c")
	write(b, SourceDir+"/x.ts", "a")
	write(b, SourceDir+"/y.ts", "bc")
	if mustHash(t, a) == mustHash(t, b) {
		t.Fatal("framing does not separate files")
	}
	if got := mustSources(t, a); !slices.Equal(got, []string{SourceDir + "/x.ts", SourceDir + "/y.ts"}) {
		t.Fatalf("source files %v", got)
	}
}

func TestWriteManifest(t *testing.T) {
	app, out := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(app, SourceDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, SourceDir, markFile), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(app, out); err == nil || !strings.Contains(err.Error(), ScriptName) {
		t.Fatalf("missing output: err %v", err)
	}
	for _, name := range BundleFiles {
		if err := os.WriteFile(filepath.Join(out, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := WriteManifest(app, out); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(out, ManifestName))
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		t.Fatal(err)
	}
	if _, ok := keys[HashKey]; !ok {
		t.Fatalf("manifest lacks %s: %s", HashKey, raw)
	}
	if _, ok := keys[FilesKey]; !ok {
		t.Fatalf("manifest lacks %s: %s", FilesKey, raw)
	}
	if m, err := ReadManifest(out); err != nil || m.SourceSHA256 != mustHash(t, app) {
		t.Fatalf("read back %+v, %v", m, err)
	}
}
