// drift-issue — open, update or close the tackler:drift issue after the scheduled drift check
// (tools/internal/drift).
//
//	drift-issue 0-bootstrap=success 1-resman=failure 2-workloads=skipped
//
// Each argument is a root and its check step's outcome. Environment: GITHUB_REPOSITORY,
// GITHUB_SERVER_URL, GITHUB_RUN_ID, GITHUB_WORKSPACE, and GH_TOKEN for gh.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/tunnel49/tackler/tools/internal/drift"
	"github.com/tunnel49/tackler/tools/internal/run"
)

func main() {
	var roots []string
	outcomes := map[string]string{}
	for _, a := range os.Args[1:] {
		name, outcome, ok := strings.Cut(a, "=")
		if !ok {
			fmt.Fprintln(os.Stderr, "usage: drift-issue <root>=<outcome>...")
			os.Exit(2)
		}
		roots = append(roots, name)
		outcomes[name] = outcome
	}
	repo := os.Getenv("GITHUB_REPOSITORY")
	runURL := fmt.Sprintf("%s/%s/actions/runs/%s", os.Getenv("GITHUB_SERVER_URL"), repo, os.Getenv("GITHUB_RUN_ID"))
	results := drift.Collect(os.Getenv("GITHUB_WORKSPACE"), roots, outcomes)
	msg, err := drift.Sync(context.Background(), run.Exec{}, repo, results, runURL)
	if err != nil {
		fmt.Printf("::error title=drift issue::%s\n", err)
		os.Exit(1)
	}
	fmt.Println("Drift issue:", msg)
	// The run shows red while anything needs attention; the issue says what.
	attention := false
	for _, r := range results {
		if r.Status != drift.Clean {
			fmt.Printf("::error title=%s: %s::see the tackler:drift issue\n", r.Name, r.Status)
			attention = true
		}
	}
	if attention {
		os.Exit(1)
	}
}
