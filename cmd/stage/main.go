// stage plans OpenTofu stages against their state only, as each stage's read-only identity,
// and applies one stage from its opened sealed plan, as its read-write identity
// (openspec/specs/stage-plan, plan-run and stage-apply; logic in internal/stage).
//
//	stage plan <stage>    (from the repository root)
//	stage plan-run        the whole Plan run
//	stage apply <stage>   after plan-id open placed the sealed plan in tofu/<stage>/
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/stage"
)

func main() {
	os.Exit(stage.Main(run.Exec{}, "", "", os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
