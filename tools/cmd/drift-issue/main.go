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
	"io"
	"os"
	"strings"

	"github.com/tunnel49/tackler/tools/internal/drift"
	"github.com/tunnel49/tackler/tools/internal/run"
)

func main() {
	os.Exit(cli(context.Background(), os.Args[1:], os.Getenv, run.Exec{}, os.Stdout))
}

// cli is the whole command, with its environment and commands passed in so tests can run it.
// It exits 1 while anything needs attention, so the run shows red; the issue says what.
func cli(ctx context.Context, args []string, getenv func(string) string, r run.Runner, out io.Writer) int {
	var roots []string
	outcomes := map[string]string{}
	for _, a := range args {
		name, outcome, ok := strings.Cut(a, "=")
		if !ok {
			fmt.Fprintln(out, "usage: drift-issue <root>=<outcome>...")
			return 2
		}
		roots = append(roots, name)
		outcomes[name] = outcome
	}
	repo := getenv("GITHUB_REPOSITORY")
	runURL := fmt.Sprintf("%s/%s/actions/runs/%s", getenv("GITHUB_SERVER_URL"), repo, getenv("GITHUB_RUN_ID"))
	results := drift.Collect(getenv("GITHUB_WORKSPACE"), roots, outcomes)
	msg, err := drift.Sync(ctx, r, repo, results, runURL)
	if err != nil {
		fmt.Fprintf(out, "::error title=drift issue::%s\n", err)
		return 1
	}
	fmt.Fprintln(out, "Drift issue:", msg)
	code := 0
	for _, res := range results {
		if res.Status != drift.Clean {
			fmt.Fprintf(out, "::error title=%s: %s::see the tackler:drift issue\n", res.Name, res.Status)
			code = 1
		}
	}
	return code
}
