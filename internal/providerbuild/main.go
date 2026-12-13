package providerbuild

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// Main is build-provider's entry point: it builds the provider of the checked-out code
// (GITHUB_WORKSPACE) into a packed mirror under RUNNER_TEMP and hands TF_CLI_CONFIG_FILE on to
// the job's later steps through GITHUB_ENV. r runs the Go toolchain; dir is the working
// directory relative settings are read against ("" for the process's own); env is the whole
// environment, also the toolchain's.
func Main(r run.Runner, dir string, args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: build-provider   (settings from the environment)")
		return 2
	}
	if err := buildProvider(r, dir, env, stdout); err != nil {
		fmt.Fprintln(stderr, "::error title=build-provider::"+err.Error())
		return 1
	}
	return 0
}

func buildProvider(r run.Runner, dir string, env []string, stdout io.Writer) error {
	var missing []string
	get := func(name string) string {
		v := ""
		for _, kv := range env {
			if k, val, ok := strings.Cut(kv, "="); ok && k == name {
				v = val
			}
		}
		if v == "" {
			missing = append(missing, name)
		} else if !filepath.IsAbs(v) && dir != "" {
			v = filepath.Join(dir, v)
		}
		return v
	}
	repo, temp, githubEnv := get("GITHUB_WORKSPACE"), get("RUNNER_TEMP"), get("GITHUB_ENV")
	if len(missing) > 0 {
		return fmt.Errorf("missing settings: %s", strings.Join(missing, ", "))
	}
	rc, err := Build(r, repo, filepath.Join(temp, "tackler-provider"), env)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(githubEnv, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(f, "TF_CLI_CONFIG_FILE=%s\n", rc); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "Built Tackler's provider into", filepath.Dir(rc))
	return nil
}
