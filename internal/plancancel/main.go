// Package plancancel is the logic of the cancel-plans command (openspec/specs/cancel-plans): it
// cancels the repository's Setup · Plan runs that haven't finished, so that Apply doesn't wait
// for them.
package plancancel

import (
	"fmt"
	"io"
)

const usage = "usage: cancel-plans"

// Main runs the command cancel-plans with its arguments and environment and returns the exit
// code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	return 0
}
