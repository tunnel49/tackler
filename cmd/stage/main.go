// stage plans one OpenTofu stage against its state only, as the stage's read-only identity
// (openspec/specs/stage-plan, logic in internal/stage).
//
//	stage plan <stage>   (from the repository root)
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/stage"
)

func main() {
	os.Exit(stage.Main(os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
