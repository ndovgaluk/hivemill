// Command hivemill-workflow is the fork's story-run engine on the Go runner (docs/workflow-engine.md). The logic lives
// in internal/workflow; the timer runs `hivemill-workflow tick` every minute.
package main

import (
	"os"
	"time"

	"factory/go/internal/hm"
	"factory/go/internal/workflow"
)

func main() {
	os.Exit(workflow.Main(os.Args[1:], hm.LoadEnv(), time.Now, os.Stdout, os.Stderr))
}
