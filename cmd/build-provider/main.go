// build-provider — build the GitHub provider (cmd/terraform-provider-github) into a filesystem mirror and point OpenTofu at it
// (internal/providerbuild). Writes TF_CLI_CONFIG_FILE to $GITHUB_ENV in Actions; otherwise
// prints the export line.
//
//	go run ./cmd/build-provider   (from the repository root)
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tunnel49/tackler/internal/providerbuild"
	"github.com/tunnel49/tackler/internal/run"
)

func main() {
	os.Exit(cli(context.Background(), os.Getenv, run.Exec{}, os.Stdout))
}

// cli is the whole command, with its environment and commands passed in so tests can run it.
func cli(ctx context.Context, getenv func(string) string, r run.Runner, out io.Writer) int {
	repo := getenv("GITHUB_WORKSPACE")
	if repo == "" {
		repo, _ = os.Getwd()
	}
	tmp := getenv("RUNNER_TEMP")
	if tmp == "" {
		tmp = os.TempDir()
	}
	rc, err := providerbuild.Build(ctx, r, repo, filepath.Join(tmp, "tackler-provider"))
	if err != nil {
		fmt.Fprintln(out, "::error title=build-provider::"+err.Error())
		return 1
	}
	fmt.Fprintln(out, "Built the tackler provider into", filepath.Dir(rc))
	if env := getenv("GITHUB_ENV"); env != "" {
		f, err := os.OpenFile(env, os.O_APPEND|os.O_WRONLY, 0o644)
		if err == nil {
			_, err = fmt.Fprintf(f, "TF_CLI_CONFIG_FILE=%s\n", rc)
			f.Close()
		}
		if err != nil {
			fmt.Fprintln(out, "::error title=build-provider::"+err.Error())
			return 1
		}
		return 0
	}
	fmt.Fprintln(out, "export TF_CLI_CONFIG_FILE="+rc)
	return 0
}
