package stage

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/planid"
)

// LeftOut is a stage 2 module left out of the plan because an App it needs isn't ready, and why.
type LeftOut struct {
	Module string `json:"module"`
	Reason string `json:"reason"`
}

// appReadiness tells, for each App of stage 2, why it isn't ready ("" when it is), from its
// manifest and client ID in the working directory root.
func appReadiness(root string) map[string]string {
	why := map[string]string{}
	for _, role := range appRoles {
		why[role] = appFilesProblem(root, role)
	}
	return why
}

// appFilesProblem says what is wrong with role's manifest or client ID, or "" when nothing is.
func appFilesProblem(root, role string) string {
	path := appsDir + "/" + role + ".json"
	if data, err := os.ReadFile(planid.In(root, filepath.FromSlash(path))); err != nil {
		return path + " can't be read"
	} else if _, _, ok := manifestApp(data); !ok {
		return path + " is not an App manifest"
	}
	path = appsDir + "/" + role + ".client-id"
	if data, err := os.ReadFile(planid.In(root, filepath.FromSlash(path))); err != nil {
		return path + " can't be read"
	} else if !clientIDForm.MatchString(strings.TrimSpace(string(data))) {
		return path + " does not hold a client ID"
	}
	return ""
}

// leftOut are the modules with a credential whose own App or the readonly App isn't ready, in
// the order of Credentialed, each with why.
func leftOut(why map[string]string) []LeftOut {
	var out []LeftOut
	for _, m := range Credentialed {
		var reasons []string
		for _, role := range []string{m.App, "readonly"} {
			if why[role] != "" {
				reasons = append(reasons, why[role])
			}
		}
		if len(reasons) > 0 {
			out = append(out, LeftOut{Module: m.Module, Reason: strings.Join(reasons, "; ")})
		}
	}
	return out
}

// excludeArgs are OpenTofu's arguments that leave the modules out of a plan.
func excludeArgs(modules []LeftOut) []string {
	var out []string
	for _, m := range modules {
		out = append(out, "-exclude=module."+m.Module)
	}
	return out
}
