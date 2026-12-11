// build-provider — build provider/ into a filesystem mirror and point OpenTofu at it
// (tools/internal/provider). Writes TF_CLI_CONFIG_FILE to $GITHUB_ENV in Actions; otherwise
// prints the export line.
//
//	go run ./cmd/build-provider   (from tools/)
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tunnel49/tackler/tools/internal/provider"
	"github.com/tunnel49/tackler/tools/internal/run"
)

func main() {
	repo := os.Getenv("GITHUB_WORKSPACE")
	if repo == "" {
		wd, _ := os.Getwd()
		repo = filepath.Dir(wd)
	}
	tmp := os.Getenv("RUNNER_TEMP")
	if tmp == "" {
		tmp = os.TempDir()
	}
	rc, err := provider.Build(context.Background(), run.Exec{}, repo, filepath.Join(tmp, "tackler-provider"))
	if err != nil {
		fmt.Println("::error title=build-provider::" + err.Error())
		os.Exit(1)
	}
	fmt.Println("Built the tackler provider into", filepath.Dir(rc))
	if env := os.Getenv("GITHUB_ENV"); env != "" {
		f, err := os.OpenFile(env, os.O_APPEND|os.O_WRONLY, 0o644)
		if err == nil {
			_, err = fmt.Fprintf(f, "TF_CLI_CONFIG_FILE=%s\n", rc)
			f.Close()
		}
		if err != nil {
			fmt.Println("::error title=build-provider::" + err.Error())
			os.Exit(1)
		}
		return
	}
	fmt.Println("export TF_CLI_CONFIG_FILE=" + rc)
}
