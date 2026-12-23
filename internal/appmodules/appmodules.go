// Package appmodules is the table of stage 2's modules with a GitHub credential. It stands apart
// from internal/stage because the sign-in service uses it too: what that service imports is part
// of its image, and every change to it redeploys the service (spec signin-image).
package appmodules

// Module is a stage 2 module with a GitHub credential (design.md of
// apply-credentials-for-stage-2, Decision 4): the OpenTofu input it gets the credential
// through, and its GitHub App's role (read through the readonly App, narrowed to the read half
// of the App's permissions; written through its own App).
type Module struct {
	Module, Input string
	App           string // the App's role
}

// Credentialed are the modules with a credential, in the order their credentials are got.
// Any other module gets none.
var Credentialed = []Module{
	{Module: "labels", Input: "TF_VAR_token_labels", App: "labels"},
	{Module: "planning", Input: "TF_VAR_token_planning", App: "planning"},
	{Module: "repos", Input: "TF_VAR_token_repos", App: "repos"},
}

// BlockedBy are the modules of Credentialed that Plan leaves out while role's App isn't ready:
// every one for the read-only App, which every module reads through, else those whose own App
// it is (change app-blocked-modules).
func BlockedBy(role string) []string {
	var out []string
	for _, m := range Credentialed {
		if role == "readonly" || m.App == role {
			out = append(out, m.Module)
		}
	}
	return out
}
