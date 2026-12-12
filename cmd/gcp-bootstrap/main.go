// gcp-bootstrap is the one-time bootstrap program, run by hand by an organization admin in
// Cloud Shell (docs/bootstrap.md; openspec/specs/bootstrap-program, logic in
// internal/bootstrap). It has two jobs:
//
//   - with no argument, the new-organization run: it runs stage 0's own code, limited to
//     tofu/0-bootstrap/bootstrap.targets, with the pinned OpenTofu and a passphrase-encrypted
//     local state, then moves that state into the new state bucket under stage 0's key and
//     prints the repository variables to set;
//   - with the argument access, the access sweep (at the cut-over, for an organization set up
//     from main): it leaves the three read-only identities and the plan environment with
//     exactly stage 0's minimal access.
//
// PLAN=1 previews either job and changes nothing in Google Cloud.
//
//	PROJECT=… ORG=… BILLING=… REPO_ID=… OWNER_ID=… [REPO=owner/name] [PLAN=1] go run ./cmd/gcp-bootstrap
//	PROJECT=… ORG=… BILLING=… [REPO=owner/name] [PLAN=1] go run ./cmd/gcp-bootstrap access
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/bootstrap"
	"github.com/tunnel49/tackler/internal/run"
)

func main() {
	os.Exit(bootstrap.Main(run.Exec{}, "", os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
