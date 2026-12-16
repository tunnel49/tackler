// Package plancompare is ci's comparison of what each stage plans at a pull request's merge
// base and at its head (spec plan-compare; openspec/changes/ci-plan-compare/design.md).
package plancompare

import (
	"io"

	"github.com/tunnel49/tackler/internal/run"
)

// Main compares, for a pull request (GITHUB_EVENT_NAME), what each stage plans at its merge
// base and at its head, in dir (ci's checkout), with settings from env. It returns the exit
// code.
func Main(r run.Runner, dir string, env []string, stdout, stderr io.Writer) int {
	return 0
}
