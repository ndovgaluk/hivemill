package install

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
)

// The fork's story-run engine units (docs/workflow-engine.md, HM-143), installed after upstream's (seam S99). The
// service is started by its timer, so only the timer is enabled. A clone without them (upstream's own) installs none.
var forkUnits = []string{"hivemill-workflow.service", forkEnabledUnit}

const forkEnabledUnit = "hivemill-workflow.timer"

// forkInstallUnits copies the fork's units like installUnits does and returns the ones to enable. A unit that cannot
// be read or written is noted and the engine is left out: it is optional, upstream's install goes on.
func forkInstallUnits(c *Ctx) []string {
	config := c.host.Environ()["XDG_CONFIG_HOME"]
	if config == "" {
		config = filepath.Join(c.home, ".config")
	}
	dir := filepath.Join(config, "systemd", "user")
	for _, u := range forkUnits {
		src, dst := filepath.Join(c.fh, "systemd", u), filepath.Join(dir, u)
		if c.plan {
			c.emit(fmt.Sprintf("    copy %s -> %s", src, dst))
			continue
		}
		b, err := c.host.ReadFile(src)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err == nil {
			err = c.host.WriteText(dst, string(b))
		}
		if err != nil {
			c.note("the story-run engine's units are not installed: " + u + ": " + err.Error())
			return nil
		}
	}
	return []string{forkEnabledUnit}
}
