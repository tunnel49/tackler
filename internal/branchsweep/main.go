// Package branchsweep is the logic of the sweep-branches command (openspec/specs/branch-sweep):
// it deletes the branches of merged pull requests and lists every other branch with why it was
// kept.
package branchsweep

import (
	"fmt"
	"io"
)

const usage = "usage: sweep-branches"

// Main runs the command sweep-branches with its arguments and environment and returns the exit
// code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	return 0
}
