// root — plan, check for drift or apply one OpenTofu root (tools/internal/root).
//
//	go run ./cmd/root plan  0-bootstrap   (from tools/; the workflows run a built binary)
//	go run ./cmd/root drift 0-bootstrap
//	go run ./cmd/root apply 0-bootstrap
//
// Environment: STATE_BUCKET, KEYRING, SEED_PROJECT; REFRESH (state, full or only) for plan;
// IDENTITY=rw for drift in Apply; PLANNED_GENERATION for apply.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tunnel49/tackler/tools/internal/root"
	"github.com/tunnel49/tackler/tools/internal/run"
)

func main() {
	os.Exit(cli(context.Background(), os.Args[1:], os.Getenv, run.Exec{}, os.Stdout))
}

// cli is the whole command, with its environment and commands passed in so tests can run it.
func cli(ctx context.Context, args []string, getenv func(string) string, r run.Runner, out io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintln(out, "usage: root plan|drift|apply <root>")
		return 2
	}
	repo := getenv("GITHUB_WORKSPACE")
	if repo == "" {
		wd, _ := os.Getwd()
		repo = filepath.Dir(wd) // run from tools/
	}
	c := root.Config{
		Mode: args[0], Root: args[1],
		Bucket: getenv("STATE_BUCKET"), KeyRing: getenv("KEYRING"), SeedProject: getenv("SEED_PROJECT"),
		Refresh:           getenv("REFRESH"),
		Writer:            getenv("IDENTITY") == "rw",
		RepoDir:           repo,
		PlannedGeneration: getenv("PLANNED_GENERATION"),
		OutputFile:        getenv("GITHUB_OUTPUT"),
		SummaryFile:       getenv("GITHUB_STEP_SUMMARY"),
		Mask: func(s string) {
			if getenv("GITHUB_ACTIONS") != "" {
				fmt.Fprintln(out, "::add-mask::"+s)
			}
		},
	}
	if err := root.Run(ctx, r, c); err != nil {
		var e *root.Error
		if errors.As(err, &e) {
			fmt.Fprintf(out, "::error title=%s::%s\n", e.Title, e.Msg)
		} else {
			fmt.Fprintf(out, "::error title=%s::%s\n", c.Root, err)
		}
		return 1
	}
	return 0
}
