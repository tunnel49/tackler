// requeue-plans re-runs the Setup · Plan runs cancelled since the Apply run started, so that they
// run after the Apply (openspec/specs/requeue-plans, logic in internal/planrequeue).
//
//	requeue-plans   (settings from the environment)
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/planrequeue"
)

func main() {
	os.Exit(planrequeue.Main(os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
