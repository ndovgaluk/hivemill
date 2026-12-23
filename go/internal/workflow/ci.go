package workflow

import "fmt"

// eventCIMode is the runner event start writes with the run's CI mode as its detail (HM-67).
const eventCIMode = "ci-mode"

// ciMode is the CI mode of a run being started: the --ci flag when given (checked with checkCI), else the runner
// setting workflow_ci, else github. An unknown setting counts as github: a typo never skips GitHub's checks.
func (e *Engine) ciMode(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}
	if v := e.F.Cfg(cfgCI); contains(CIModes, v) {
		return v
	}
	return defaultCI
}

// checkCI refuses a --ci value that is not a mode.
func checkCI(flagValue string) error {
	if flagValue != "" && !contains(CIModes, flagValue) {
		return usageError{fmt.Sprintf("--ci must be one of %v, not %q", CIModes, flagValue)}
	}
	return nil
}
