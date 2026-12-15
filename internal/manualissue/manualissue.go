// Package manualissue is the logic of the manual-issue command
// (openspec/specs/manual-steps-issue): it keeps the one issue that lists the stage 2 modules
// left out and the steps only the owner can take, from what the Plan run handed on.
package manualissue

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const usage = "usage: manual-issue"

// StepsFile is what the Plan run hands on in the working directory (spec plan-run).
const StepsFile = "manual-steps.json"

// Main runs the command manual-issue in dir with its arguments and environment and returns
// the exit code.
func Main(dir string, args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if _, err := os.Stat(filepath.Join(dir, StepsFile)); errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stdout, "The Plan run didn't plan stage 2-workloads: the steps issue is left as it is.")
		return 0
	}
	return 0
}
