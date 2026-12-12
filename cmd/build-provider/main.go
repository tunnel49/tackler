// build-provider builds Tackler's GitHub provider from the checked-out code (GITHUB_WORKSPACE)
// into a packed filesystem mirror under RUNNER_TEMP and hands TF_CLI_CONFIG_FILE, the CLI
// configuration that installs it from there, on to the job's later steps through GITHUB_ENV.
// Logic in internal/providerbuild.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/providerbuild"
)

func main() {
	if err := buildProvider(); err != nil {
		fmt.Fprintln(os.Stderr, "::error title=build-provider::"+err.Error())
		os.Exit(1)
	}
}

func buildProvider() error {
	var missing []string
	get := func(name string) string {
		v := os.Getenv(name)
		if v == "" {
			missing = append(missing, name)
		}
		return v
	}
	repo, temp, githubEnv := get("GITHUB_WORKSPACE"), get("RUNNER_TEMP"), get("GITHUB_ENV")
	if len(missing) > 0 {
		return fmt.Errorf("missing settings: %s", strings.Join(missing, ", "))
	}
	rc, err := providerbuild.Build(repo, filepath.Join(temp, "tackler-provider"), os.Environ())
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
	fmt.Println("Built Tackler's provider into", filepath.Dir(rc))
	return nil
}
