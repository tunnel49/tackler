package stage

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/apptoken"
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

// workloads is the stage whose modules get GitHub and Gandi credentials.
const workloads = "2-workloads"

// appsDir holds each App's manifest (<role>.json, main's) and client ID (<role>.client-id).
const appsDir = "config/github/apps"

// appRoles are the Apps stage 2 needs: the readonly App, then each GitHub module's own.
var appRoles = []string{"readonly", "repos", "labels", "planning"}

var (
	keyringForm  = regexp.MustCompile(`^projects/[^/]+/locations/[^/]+/keyRings/[^/]+$`)
	loginForm    = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)
	clientIDForm = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
)

// checkStage2 checks stage 2's settings and reads each App's manifest and client ID, listing
// every problem.
func (c *applyConfig) checkStage2() []string {
	var problems []string
	if c.keyring != "" && !keyringForm.MatchString(c.keyring) {
		problems = append(problems, "KEYRING must be projects/<project>/locations/<location>/keyRings/<ring>")
	}
	if u, err := url.Parse(c.api); c.api != "" && (err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "") {
		problems = append(problems, fmt.Sprintf("GITHUB_API_URL is not an http or https URL: %q", c.api))
	}
	if c.owner != "" && !loginForm.MatchString(c.owner) {
		problems = append(problems, fmt.Sprintf("GITHUB_REPOSITORY_OWNER is not a GitHub login: %q", c.owner))
	}
	c.apps, c.permissions = map[string]apptoken.App{}, map[string]map[string]string{}
	for _, role := range appRoles {
		app := apptoken.App{Role: role, Name: "tunnel49-tackler-" + role}
		path := appsDir + "/" + role + ".json"
		if data, err := os.ReadFile(filepath.FromSlash(path)); err != nil {
			problems = append(problems, path+" can't be read")
		} else if perms, ok := manifestPermissions(data, app.Name); !ok {
			problems = append(problems, path+" is not the App manifest of "+app.Name)
		} else {
			c.permissions[role] = perms
		}
		path = appsDir + "/" + role + ".client-id"
		if data, err := os.ReadFile(filepath.FromSlash(path)); err != nil {
			problems = append(problems, path+" can't be read")
		} else if id := strings.TrimSpace(string(data)); !clientIDForm.MatchString(id) {
			problems = append(problems, path+" does not hold a client ID")
		} else {
			app.ClientID = id
		}
		c.apps[role] = app
	}
	return problems
}

// manifestPermissions are the default permissions of name's App manifest, if data is one.
func manifestPermissions(data []byte, name string) (map[string]string, bool) {
	var m struct {
		Name        string            `json:"name"`
		Permissions map[string]string `json:"default_permissions"`
	}
	if json.Unmarshal(data, &m) != nil || m.Name != name || len(m.Permissions) == 0 {
		return nil, false
	}
	for _, level := range m.Permissions {
		if level != "read" && level != "write" {
			return nil, false
		}
	}
	return m.Permissions, true
}
