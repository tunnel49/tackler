// plan-id checks a plan ID for Apply (openspec/specs/plan-id, logic in internal/planid).
//
//	plan-id check-run    the plan ID's run is an acceptable Plan run, before anything is fetched
//	plan-id open <dir>   the files fetched into <dir> are exactly what the plan ID names
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/run"
)

func main() {
	os.Exit(planid.Main(run.Exec{}, "", os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
