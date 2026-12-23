// Package forkui ties the fork's committed console bundle (go/internal/hm/assets/obs/fork) to its source in web/app.
//
// `npm run build` in web/app runs cmd/fork-ui-manifest after Vite, which writes manifest.json with SourceHash;
// TestForkBundleFresh recomputes the hash and fails when the bundle is stale. One definition, so the build and the
// check cannot disagree, and CI needs no Node. The hash is the one web/flowbundle.py on the Python line uses.
package forkui

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	AppDir       = "web/app"                        // the React project, from the repo root
	OutDir       = "go/internal/hm/assets/obs/fork" // the build output, from the repo root
	ManifestName = "manifest.json"
	HashKey      = "source_sha256"
	FilesKey     = "files"
	ScriptName   = "app.js"
	StyleName    = "app.css"
	FlowName     = "flow.js" // HM-119: the flow debugger, loaded only on the flow page
	SourceDir    = "src"
	TestDir      = "__tests__" // tests do not change the bundle
	TestMark     = ".test."
)

// BundleFiles are the build outputs the manifest vouches for.
var BundleFiles = []string{ScriptName, StyleName, FlowName}

// ConfigFiles are the project files outside src that shape the bundle.
var ConfigFiles = []string{"package.json", "package-lock.json", "vite.config.ts", "tsconfig.json"}

// Manifest is the content of manifest.json.
type Manifest struct {
	SourceSHA256 string   `json:"source_sha256"`
	Files        []string `json:"files"`
}

// SourceFiles lists every file that shapes the bundle, as sorted slash paths relative to appDir.
func SourceFiles(appDir string) ([]string, error) {
	var rels []string
	err := filepath.WalkDir(filepath.Join(appDir, SourceDir), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() && !d.IsDir() {
			info, err := os.Stat(p) // follow a symlink as rglob + is_file does
			if err != nil || !info.Mode().IsRegular() {
				return nil
			}
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(appDir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if slices.Contains(strings.Split(rel, "/"), TestDir) || strings.Contains(d.Name(), TestMark) {
			return nil
		}
		rels = append(rels, rel)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, name := range ConfigFiles {
		if info, err := os.Stat(filepath.Join(appDir, name)); err == nil && info.Mode().IsRegular() {
			rels = append(rels, name)
		}
	}
	slices.Sort(rels)
	return rels, nil
}

// SourceHash is SHA-256 over every source file, each fed as path, NUL, bytes, NUL, in sorted path order.
func SourceHash(appDir string) (string, error) {
	rels, err := SourceFiles(appDir)
	if err != nil {
		return "", err
	}
	if len(rels) == 0 {
		return "", fmt.Errorf("forkui: no source files in %s", appDir)
	}
	h := sha256.New()
	for _, rel := range rels {
		b, err := os.ReadFile(filepath.Join(appDir, filepath.FromSlash(rel)))
		if err != nil {
			return "", err
		}
		h.Write([]byte(rel))
		h.Write([]byte{0})
		h.Write(b)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// WriteManifest writes outDir/manifest.json for the source in appDir; it fails when a bundle file is missing.
func WriteManifest(appDir, outDir string) error {
	var missing []string
	for _, name := range BundleFiles {
		if info, err := os.Stat(filepath.Join(outDir, name)); err != nil || !info.Mode().IsRegular() {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("forkui: build output missing: %s", strings.Join(missing, ", "))
	}
	sum, err := SourceHash(appDir)
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(Manifest{SourceSHA256: sum, Files: BundleFiles}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outDir, ManifestName), append(b, '\n'), 0o666) // umask decides; the repo folder is group-shared
}

// ReadManifest reads outDir/manifest.json.
func ReadManifest(outDir string) (Manifest, error) {
	var m Manifest
	b, err := os.ReadFile(filepath.Join(outDir, ManifestName))
	if err != nil {
		return m, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return m, dec.Decode(&m)
}

// RepoRoot walks up from dir to the folder that holds both AppDir and go/go.mod.
func RepoRoot(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		_, errApp := os.Stat(filepath.Join(dir, filepath.FromSlash(AppDir)))
		_, errMod := os.Stat(filepath.Join(dir, "go", "go.mod"))
		if errApp == nil && errMod == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("forkui: no repo root (with %s and go/go.mod) above the working directory", AppDir)
		}
		dir = parent
	}
}
