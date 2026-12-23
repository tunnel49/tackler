package stage

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/appmodules"
	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/run"
)

// LeftOut is a stage 2 module left out of the plan because an App it needs isn't ready, and why,
// with what to do, as the run page says it.
type LeftOut struct {
	Module string `json:"module"`
	Reason string `json:"reason"`
}

// signinPage is the sign-in page's address, where each App is created: the callback URL of the
// sign-in App's manifest in the working directory root, without its path.
func signinPage(root string) (string, error) {
	path := appsDir + "/signin.json"
	cant := errors.New("can't tell the sign-in page's address from " + path + ": it needs a callback URL (https://<address>/callback)")
	data, err := os.ReadFile(planid.In(root, filepath.FromSlash(path)))
	if err != nil {
		return "", fmt.Errorf("can't tell the sign-in page's address: %s can't be read", path)
	}
	var m struct {
		CallbackURLs []string `json:"callback_urls"`
	}
	if json.Unmarshal(data, &m) != nil || len(m.CallbackURLs) == 0 {
		return "", cant
	}
	u, err := url.Parse(m.CallbackURLs[0])
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", cant
	}
	return "https://" + u.Host, nil
}

// appReadiness tells, for each App of stage 2, why it isn't ready and what to do ("" when it
// is), from its manifest and client ID in the working directory root and its key's versions,
// listed with gcloud (the job's own sign-in). keys are the short names of the ring's keys by
// their tackler-role label. A listing that fails is an error, and so is a sign-in page address
// that can't be read when an App isn't ready.
func appReadiness(root, keyring string, keys map[string][]string, gcloud func(...string) (run.Result, error)) (map[string]string, error) {
	why := map[string]string{}
	for _, role := range appRoles {
		app, problem := appFilesProblem(root, role)
		keyMissing := false
		if problem == "" {
			var err error
			if problem, err = appKeyProblem(keyring, role, keys["app-"+role], gcloud); err != nil {
				return nil, err
			}
			keyMissing = problem != ""
		}
		if problem == "" {
			continue
		}
		page, err := signinPage(root)
		if err != nil {
			return nil, err
		}
		name := "for " + role
		setup := page + "/setup"
		fix := "Restore its manifest, then create the App on the sign-in page, " + setup + ", and commit its client ID."
		if app != "" {
			name = "`" + app + "`"
			setup += "?app=" + app
			fix = "Create the App on the sign-in page, " + setup + ", and commit its client ID."
		}
		if keyMissing {
			fix = "Import the App's private key with Setup · Import an App key, using the string the sign-in page, " +
				setup + ", shows when it creates the App."
		}
		if role == "readonly" {
			name += " (read access for every module)"
		}
		why[role] = "App " + name + " isn't ready: " + problem + ". " + fix
	}
	return why, nil
}

// appFilesProblem gives role's App's name, from its manifest ("" when it can't be read), and
// what is wrong with its manifest or client ID ("" when nothing is).
func appFilesProblem(root, role string) (string, string) {
	path := appsDir + "/" + role + ".json"
	data, err := os.ReadFile(planid.In(root, filepath.FromSlash(path)))
	if err != nil {
		return "", path + " can't be read"
	}
	app, _, ok := manifestApp(data)
	if !ok {
		return "", path + " is not an App manifest"
	}
	path = appsDir + "/" + role + ".client-id"
	if data, err := os.ReadFile(planid.In(root, filepath.FromSlash(path))); err != nil {
		return app, path + " can't be read"
	} else if !clientIDForm.MatchString(strings.TrimSpace(string(data))) {
		return app, path + " does not hold a client ID"
	}
	return app, ""
}

// appKeyProblem says what is wrong with role's key (found holds the names of the keys
// labelled for it): "" when it is the one key with the label and has an enabled version.
func appKeyProblem(keyring, role string, found []string, gcloud func(...string) (run.Result, error)) (string, error) {
	label := "tackler-role=app-" + role
	if len(found) != 1 {
		return fmt.Sprintf("%d keys labelled %s on key ring %s", len(found), label, keyring), nil
	}
	res, err := gcloud(VersionsArgs(keyring, found[0])...)
	if f := res.Failed(err); f != nil {
		return "", fmt.Errorf("can't list the versions of the key labelled %s on %s; check that stage 0 lets this job's environment list them: %s", label, keyring, f.Error())
	}
	if !slices.Contains(strings.Fields(res.Stdout), "ENABLED") {
		return "the key labelled " + label + " has no enabled version", nil
	}
	return "", nil
}

// leftOut are the modules with a credential whose own App or the readonly App isn't ready, in
// the order of appmodules.Credentialed, each with why.
func leftOut(why map[string]string) []LeftOut {
	var out []LeftOut
	for _, m := range appmodules.Credentialed {
		var reasons []string
		for _, role := range []string{m.App, "readonly"} {
			if why[role] != "" {
				reasons = append(reasons, why[role])
			}
		}
		if len(reasons) > 0 {
			out = append(out, LeftOut{Module: m.Module, Reason: strings.Join(reasons, " ")})
		}
	}
	return out
}

// readLeftOut reads a sealed plan's record of the modules it left out, at path: none when there
// is no record (a seal made before records were).
func readLeftOut(path string) ([]LeftOut, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var left []LeftOut
	if err := json.Unmarshal(data, &left); err != nil {
		return nil, fmt.Errorf("its record of the modules left out is malformed: %w", err)
	}
	return left, nil
}

// isLeftOut reports whether module is one of left.
func isLeftOut(left []LeftOut, module string) bool {
	return slices.ContainsFunc(left, func(l LeftOut) bool { return l.Module == module })
}

// excludeArgs are OpenTofu's arguments that leave the modules out of a plan.
func excludeArgs(modules []LeftOut) []string {
	var out []string
	for _, m := range modules {
		out = append(out, "-exclude=module."+m.Module)
	}
	return out
}

// leftOutSection is the run page section naming the modules left out, or "" when there are
// none.
func leftOutSection(modules []LeftOut) string {
	if len(modules) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## Stage %s: modules left out\n\n", githubStage)
	b.WriteString("Nothing in these modules is planned, changed or removed until their Apps are ready and a new Plan run includes them.\n\n")
	for _, m := range modules {
		fmt.Fprintf(&b, "- `%s`: %s\n", m.Module, m.Reason)
	}
	b.WriteString("\n")
	return b.String()
}

// VersionsArgs are gcloud's arguments that list the states of the versions of key (its short
// name) on keyring.
func VersionsArgs(keyring, key string) []string {
	parts := strings.Split(keyring, "/")
	return []string{"kms", "keys", "versions", "list", "--key=" + key, "--keyring=" + parts[5], "--location=" + parts[3],
		"--project=" + parts[1], "--format=value(state)"}
}
