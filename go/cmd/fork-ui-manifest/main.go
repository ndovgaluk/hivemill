// Command fork-ui-manifest writes the manifest of the fork's console bundle; `npm run build` in web/app runs it.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"factory/go/internal/forkui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := forkui.RepoRoot(wd)
	if err != nil {
		return err
	}
	out := filepath.Join(root, filepath.FromSlash(forkui.OutDir))
	if err := forkui.WriteManifest(filepath.Join(root, filepath.FromSlash(forkui.AppDir)), out); err != nil {
		return err
	}
	fmt.Println("fork-ui-manifest: wrote", filepath.Join(forkui.OutDir, forkui.ManifestName))
	return nil
}
