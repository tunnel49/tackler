// Package planrequeue is the logic of the requeue-plans command (openspec/specs/requeue-plans):
// it re-runs the Setup · Plan runs cancelled since the Apply run started, so that they run after
// the Apply.
package planrequeue

import (
	"fmt"
	"io"
)

const usage = "usage: requeue-plans"

// Main runs the command requeue-plans with its arguments and environment and returns the exit
// code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	return 0
}
