// gcp-bootstrap is the one-time bootstrap program, run by hand by an organization admin in
// Cloud Shell (docs/bootstrap.md; openspec/specs/bootstrap-program, logic in
// internal/bootstrap). It leaves tackler-bootstrap-ro and the plan environment with exactly
// stage 0's minimal access; PLAN=1 only reads and prints what a run would change.
//
//	PROJECT=… ORG=… BILLING=… [REPO=owner/name] [PLAN=1] go run ./cmd/gcp-bootstrap
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

func main() {
	os.Exit(bootstrap.Main(os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
