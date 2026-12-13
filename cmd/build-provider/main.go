// build-provider builds Tackler's GitHub provider from the checked-out code (GITHUB_WORKSPACE)
// into a packed filesystem mirror under RUNNER_TEMP and hands TF_CLI_CONFIG_FILE, the CLI
// configuration that installs it from there, on to the job's later steps through GITHUB_ENV.
// Logic in internal/providerbuild.
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/providerbuild"
	"github.com/tunnel49/tackler/internal/run"
)

func main() {
	os.Exit(providerbuild.Main(run.Exec{}, "", os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
