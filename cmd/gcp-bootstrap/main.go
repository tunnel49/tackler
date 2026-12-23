// gcp-bootstrap is the one-time bootstrap program, run by hand by an organization admin in
// Cloud Shell (docs/bootstrap.md; openspec/specs/bootstrap-program, logic in
// internal/bootstrap). It sets up a new organization: it applies the whole of stage 0's own code
// with the pinned OpenTofu and a passphrase-encrypted local state, then moves that state into the
// new state bucket under stage 0's key and prints the settings to commit on the
// branch environment (bootstrap.env). It takes no argument. PLAN=1 previews the run and changes nothing in Google Cloud.
//
//	PROJECT=… ORG=… BILLING=… REPO_ID=… OWNER_ID=… ALERT_EMAIL=… [REPO=owner/name] [PLAN=1] go run ./cmd/gcp-bootstrap
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/bootstrap"
	"github.com/tunnel49/tackler/internal/run"
)

func main() {
	os.Exit(bootstrap.Main(run.Exec{}, "", os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
