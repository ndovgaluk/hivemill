package workflow

import (
	"embed"
	"fmt"
	"path"
)

// assets holds every text an engine session reads: the workflow descriptions, the prompts and the story-builder rules
// (once the goal plugin's skill, now part of the builder's prompt). They are embedded: nothing is read from a checkout.
//
//go:embed assets
var assets embed.FS

const assetsDir = "assets"

// Asset names.
const (
	assetStoryBuilder = "story-builder.md"
	assetPromptsDir   = "prompts"
)

// template reads one embedded text by its path under assets/.
func template(rel string) (string, error) {
	b, err := assets.ReadFile(path.Join(assetsDir, rel))
	if err != nil {
		return "", fmt.Errorf("template %s: %w", rel, err)
	}
	return string(b), nil
}
