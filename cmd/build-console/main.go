// build-console builds the console's OCI image from the checked-out code (GITHUB_WORKSPACE) into
// RUNNER_TEMP and hands its digest (CONSOLE_IMAGE) and place (CONSOLE_IMAGE_DIR) on to the job's
// later steps through GITHUB_ENV. Logic in internal/consoleimage.
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/consoleimage"
	"github.com/tunnel49/tackler/internal/run"
)

func main() {
	os.Exit(consoleimage.Main(run.Exec{}, "", os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
