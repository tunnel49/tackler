// sweep-branches deletes the branches of merged pull requests and lists every other branch with
// why it was kept (openspec/specs/branch-sweep, logic in internal/branchsweep).
//
//	sweep-branches   (settings from the environment)
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/branchsweep"
)

func main() {
	os.Exit(branchsweep.Main(os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
