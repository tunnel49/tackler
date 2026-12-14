// ci-track decides ci's track for a run (spec state-maintenance, logic in internal/citrack):
// maintenance for a pull request that only adds blocks to maintenance.tf files under tofu/,
// once they pass the maintenance rules; normal for anything else. It hands the track on as
// track=<maintenance|normal> in GITHUB_OUTPUT.
//
//	ci-track   (settings from the environment: GITHUB_EVENT_NAME, BASE_SHA, HEAD_SHA)
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/citrack"
	"github.com/tunnel49/tackler/internal/run"
)

func main() {
	os.Exit(citrack.Main(run.Exec{}, "", os.Environ(), os.Stdout, os.Stderr))
}
