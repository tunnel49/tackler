// Package stage is the logic of the stage command (openspec/specs/stage-plan).
package stage

import (
	"fmt"
	"io"
	"strings"
)

const usage = "usage: stage plan <stage>"

// Main runs the command with its arguments and environment and returns the exit code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 2 || args[0] != "plan" || strings.HasPrefix(args[1], "-") {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	return 0
}
