// plan-compare is ci's comparison of what each stage plans at a pull request's merge base and
// at its head (spec plan-compare, logic in internal/plancompare): its run page lists, per
// stage, the planned objects added, removed or changed; a refactor fails when any differ.
//
//	plan-compare   (settings from the environment: GITHUB_EVENT_NAME, BASE_SHA, HEAD_SHA,
//	                PR_TITLE, GITHUB_STEP_SUMMARY, RUNNER_TEMP)
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/plancompare"
	"github.com/tunnel49/tackler/internal/run"
)

func main() {
	os.Exit(plancompare.Main(run.Exec{}, "", os.Environ(), os.Stdout, os.Stderr))
}
