package stage

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/apptoken"
	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/signinimage"
)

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

// ReadHalf is permissions with every level read, without contents: a repository's files are read
// only when a repository is created from a template (spec app-permissions).
func ReadHalf(permissions map[string]string) map[string]string {
	out := make(map[string]string, len(permissions))
	for name := range permissions {
		if name != "contents" {
			out[name] = "read"
		}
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

// githubStage is the stage whose modules get GitHub credentials.
const githubStage = "2-github"

// appsDir holds each App's manifest (<role>.json, naming the App) and client ID (<role>.client-id).
const appsDir = "config/github/apps"

// appRoles are the Apps stage 2 needs: the readonly App, then each GitHub module's own.
var appRoles = []string{"readonly", "repos", "labels", "planning"}

// keyringMessage is the stop for a malformed KEYRING.
const keyringMessage = "KEYRING must be projects/<project>/locations/<location>/keyRings/<ring>"

var (
	keyringForm  = regexp.MustCompile(`^projects/[^/]+/locations/[^/]+/keyRings/[^/]+$`)
	loginForm    = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)
	clientIDForm = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	appNameForm  = regexp.MustCompile(`^t49-tackler-[a-z][a-z0-9-]*$`)
)

// checkStage2 checks stage 2's settings and reads each App's manifest and client ID, listing
// every problem. The files are read in the working directory root.
func (c *applyConfig) checkStage2(root string) []string {
	var problems []string
	if u, err := url.Parse(c.api); c.api != "" && (err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "") {
		problems = append(problems, fmt.Sprintf("GITHUB_API_URL is not an http or https URL: %q", c.api))
	}
	if c.owner != "" && !loginForm.MatchString(c.owner) {
		problems = append(problems, fmt.Sprintf("GITHUB_REPOSITORY_OWNER is not a GitHub login: %q", c.owner))
	}
	if c.image.Dir != "" {
		image, err := signinimage.OpenLayout(planid.In(root, c.image.Dir), c.image.Digest)
		if err != nil {
			problems = append(problems, fmt.Sprintf("SIGNIN_IMAGE_LAYOUT doesn't hold the built image %s (SIGNIN_IMAGE): %v", c.image.Digest, err))
		}
		c.image = image
	}
	c.apps, c.permissions = map[string]apptoken.App{}, map[string]map[string]string{}
	for _, role := range appRoles {
		app := apptoken.App{Role: role}
		path := appsDir + "/" + role + ".json"
		if data, err := os.ReadFile(planid.In(root, filepath.FromSlash(path))); err != nil {
			problems = append(problems, path+" can't be read")
		} else if name, perms, ok := manifestApp(data); !ok {
			problems = append(problems, path+" is not an App manifest (a name t49-tackler-<name> and permissions read or write)")
		} else {
			app.Name, c.permissions[role] = name, perms
		}
		path = appsDir + "/" + role + ".client-id"
		if data, err := os.ReadFile(planid.In(root, filepath.FromSlash(path))); err != nil {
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

// manifestApp is the App's name and default permissions, if data is one of Tackler's App
// manifests: named t49-tackler-<name>, with permissions read or write only.
func manifestApp(data []byte) (string, map[string]string, bool) {
	var m struct {
		Name        string            `json:"name"`
		Permissions map[string]string `json:"default_permissions"`
	}
	if json.Unmarshal(data, &m) != nil || !appNameForm.MatchString(m.Name) || len(m.Permissions) == 0 {
		return "", nil, false
	}
	for _, level := range m.Permissions {
		if level != "read" && level != "write" {
			return "", nil, false
		}
	}
	return m.Name, m.Permissions, true
}

// credentials gets, masks and revokes stage 2's module credentials (design.md of
// apply-credentials-for-stage-2, Decisions 5 to 9).
type credentials struct {
	job       job
	cfg       applyConfig
	gcloudEnv []string
	stdout    io.Writer
	stderr    io.Writer
	github    apptoken.GitHub
	kms       apptoken.KMS
	made      []madeToken
}

// madeToken is a GitHub token the run made, to revoke before it ends.
type madeToken struct {
	module, kind, value string
}

func newCredentials(j job, cfg applyConfig, gcloudEnv []string, stdout, stderr io.Writer) *credentials {
	c := &credentials{job: j, cfg: cfg, gcloudEnv: gcloudEnv, stdout: stdout, stderr: stderr}
	c.github = apptoken.GitHub{API: cfg.api, Owner: cfg.owner, Mask: c.mask}
	c.kms = apptoken.KMS{Keyring: cfg.keyring, Env: gcloudEnv, Runner: j.r, Dir: j.root}
	return c
}

// mask asks the runner to hide value wherever it would show.
func (c *credentials) mask(value string) { fmt.Fprintln(c.stdout, "::add-mask::"+value) }

// read gets the read credential of every module but those left out: a readonly App token
// narrowed to the read half of the module's App. It gives token input -> credential, or why not.
func (c *credentials) read(left []LeftOut) (map[string]string, error) {
	out := map[string]string{}
	var login *appLogin
	for _, m := range Credentialed {
		if isLeftOut(left, m.Module) {
			continue
		}
		var value string
		var err error
		if login == nil {
			login, err = c.login("readonly")
		}
		if err == nil {
			value, err = c.token(login, m.Module, "read", ReadHalf(c.cfg.permissions[m.App]))
		}
		if err != nil {
			return nil, fmt.Errorf("can't get read access for module %s: %s", m.Module, err.Error())
		}
		out[m.Input] = value
	}
	return out, nil
}

// write gets the write credential of each module in w, in place of its read credential: a
// token of the module's own App with its manifest's permissions.
func (c *credentials) write(w []string, read map[string]string) (map[string]string, error) {
	out := maps.Clone(read)
	for _, m := range Credentialed {
		if !slices.Contains(w, m.Module) {
			continue
		}
		var value string
		login, err := c.login(m.App)
		if err == nil {
			value, err = c.token(login, m.Module, "write", c.cfg.permissions[m.App])
		}
		if err != nil {
			return nil, fmt.Errorf("can't get write access for module %s: %s; nothing was applied to stage %s", m.Module, err.Error(), githubStage)
		}
		out[m.Input] = value
	}
	return out, nil
}

// appLogin is an App's signed login and its installation.
type appLogin struct {
	app          apptoken.App
	jwt          string
	installation int64
}

// login has Cloud KMS sign role's App login and finds the App's installation.
func (c *credentials) login(role string) (*appLogin, error) {
	app := c.cfg.apps[role]
	key, err := c.kms.Key(app)
	if err != nil {
		return nil, err
	}
	jwt, err := apptoken.NewJWT(app.ClientID, time.Now(), key.Sign)
	if err != nil {
		return nil, err
	}
	c.mask(jwt)
	id, err := c.github.Installation(app, jwt)
	if err != nil {
		return nil, err
	}
	return &appLogin{app: app, jwt: jwt, installation: id}, nil
}

// token gets a token with permissions for module and records it for revocation.
func (c *credentials) token(l *appLogin, module, kind string, permissions map[string]string) (string, error) {
	value, err := c.github.Token(l.app, l.jwt, l.installation, permissions)
	if pe, ok := err.(*apptoken.PermissionsError); ok && pe.Revoke != nil {
		c.warnNotRevoked(module, kind)
	}
	if err != nil {
		return "", err
	}
	c.made = append(c.made, madeToken{module, kind, value})
	return value, nil
}

// revoke asks GitHub to revoke every token the run made, once each; one that can't be is a
// warning.
func (c *credentials) revoke() {
	for _, t := range c.made {
		if err := c.github.Revoke(t.value); err != nil {
			c.warnNotRevoked(t.module, t.kind)
		}
	}
	c.made = nil
}

func (c *credentials) warnNotRevoked(module, kind string) {
	fmt.Fprintf(c.stderr, "::warning::a GitHub token (module %s, %s) could not be revoked; it expires within the hour\n", module, kind)
}

// writeAccess is the run page section naming the modules given write access, and those given
// read access only: every other module with a credential but those left out.
func writeAccess(w []string, left []LeftOut) string {
	var readOnly []string
	for _, m := range Credentialed {
		if !slices.Contains(w, m.Module) && !isLeftOut(left, m.Module) {
			readOnly = append(readOnly, m.Module)
		}
	}
	slices.Sort(readOnly)
	return fmt.Sprintf("## Stage %s: write access\n\nWrite access: %s\nRead access only: %s\n\n", githubStage, listOrNone(w), listOrNone(readOnly))
}

func listOrNone(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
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
