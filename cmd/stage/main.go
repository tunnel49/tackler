// stage — plan one OpenTofu stage against its state only, as the stage's read-only identity
// (internal/stage, openspec/specs/stage-plan).
//
//	go run ./cmd/stage plan 2-workloads   (from the repository root; workflows run a built binary)
//
// Environment: STATE_BUCKET, STATE_KEY (the stage's state key, full name), SEED_PROJECT; GITHUB_WORKSPACE, GITHUB_OUTPUT,
// GITHUB_STEP_SUMMARY and GITHUB_ACTIONS in a workflow.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/stage"
)

func main() {
	os.Exit(cli(context.Background(), os.Args[1:], os.Getenv, run.Exec{}, os.Stdout))
}

func cli(ctx context.Context, args []string, getenv func(string) string, r run.Runner, out io.Writer) int {
	if len(args) != 2 || args[0] != "plan" {
		fmt.Fprintln(out, "usage: stage plan <stage>")
		return 2
	}
	repo := getenv("GITHUB_WORKSPACE")
	if repo == "" {
		repo, _ = os.Getwd()
	}
	c := stage.Config{
		Stage:  args[1],
		Bucket: getenv("STATE_BUCKET"), StateKey: getenv("STATE_KEY"), SeedProject: getenv("SEED_PROJECT"),
		RepoDir:     repo,
		OutputFile:  getenv("GITHUB_OUTPUT"),
		SummaryFile: getenv("GITHUB_STEP_SUMMARY"),
		Mask: func(s string) {
			if getenv("GITHUB_ACTIONS") != "" {
				fmt.Fprintln(out, "::add-mask::"+s)
			}
		},
	}
	if err := stage.Plan(ctx, r, c); err != nil {
		var e *stage.Error
		if errors.As(err, &e) {
			fmt.Fprintf(out, "::error title=%s::%s\n", e.Title, e.Msg)
		} else {
			fmt.Fprintf(out, "::error title=%s::%s\n", c.Stage, err)
		}
		return 1
	}
	return 0
}
