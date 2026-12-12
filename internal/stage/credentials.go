package stage

import (
	"slices"
	"strings"
)

// Module is a stage 2 module with a GitHub or Gandi credential (design.md of
// apply-credentials-for-stage-2, Decision 4): the OpenTofu input it gets the credential
// through, and either its GitHub App's role (read through the readonly App, narrowed to the
// read half of the App's permissions; written through its own App) or its Gandi secrets.
type Module struct {
	Module, Input           string
	App                     string // the App's role, for a GitHub module
	ReadSecret, WriteSecret string // the Secret Manager secrets, for dns
}

// Credentialed are the modules with a credential, in the order their credentials are got.
// Any other module gets none.
var Credentialed = []Module{
	{Module: "labels", Input: "TF_VAR_token_labels", App: "labels"},
	{Module: "planning", Input: "TF_VAR_token_planning", App: "planning"},
	{Module: "repos", Input: "TF_VAR_token_repos", App: "repos"},
	{Module: "dns", Input: "TF_VAR_token_gandi", ReadSecret: "gandi-read", WriteSecret: "gandi-write"},
}

// ReadHalf is permissions with every level read.
func ReadHalf(permissions map[string]string) map[string]string {
	out := make(map[string]string, len(permissions))
	for name := range permissions {
		out[name] = "read"
	}
	return out
}

// WriteSet are the modules with a credential that the approved plan (`tofu show -json`)
// changes, sorted: the only modules given write access. Nothing else is read for it.
func WriteSet(approved []byte) ([]string, error) {
	changed, err := Modules(approved)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, m := range Credentialed {
		if slices.Contains(strings.Split(changed, ","), m.Module) {
			out = append(out, m.Module)
		}
	}
	slices.Sort(out)
	return out, nil
}
