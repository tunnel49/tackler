// build-signin-image builds the sign-in service's image from the checked-out code
// (GITHUB_WORKSPACE) into an OCI image layout under RUNNER_TEMP and hands SIGNIN_IMAGE (its
// digest) and SIGNIN_IMAGE_LAYOUT on to the job's later steps through GITHUB_ENV. It reads the
// base image from its public registry, anonymously, and writes to no registry. Logic in
// internal/signinimage.
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/signinimage"
)

func main() {
	os.Exit(signinimage.Main(run.Exec{}, "", "", os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
