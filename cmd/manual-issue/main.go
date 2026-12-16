// manual-issue keeps the one issue that lists the stage 2 modules left out and the steps only
// the owner can take (openspec/specs/manual-steps-issue, logic in internal/manualissue).
//
//	manual-issue   (settings from the environment, manual-steps.json in the working directory)
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/manualissue"
)

func main() {
	os.Exit(manualissue.Main(".", os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
