// cancel-plans cancels the repository's Setup · Plan runs that haven't finished, so that Apply
// doesn't wait for them (openspec/specs/cancel-plans, logic in internal/plancancel).
//
//	cancel-plans   (settings from the environment)
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/plancancel"
)

func main() {
	os.Exit(plancancel.Main(os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
