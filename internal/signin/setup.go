package signin

// The sign-in App's setup page, on the service's own origin (openspec change signin-setup-page).

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"time"
)

// readManifest is the sign-in App's manifest in value, SIGNIN_MANIFEST, with its redirect_url
// set to address/setup, indented, and the App's name; or an error when value isn't a JSON object or isn't the App of
// the service at address: its callback_urls must be exactly [address/callback].
func readManifest(value, address string) (manifest, name string, err error) {
	var m map[string]any
	if json.Unmarshal([]byte(value), &m) != nil || m == nil {
		return "", "", errors.New("SIGNIN_MANIFEST isn't a JSON object")
	}
	callback := address + "/callback"
	if urls, ok := m["callback_urls"].([]any); !ok || len(urls) != 1 || urls[0] != callback {
		return "", "", fmt.Errorf("SIGNIN_MANIFEST isn't this service's sign-in App: its callback_urls must be exactly [%q]", callback)
	}
	m["redirect_url"] = address + "/setup"
	b, err := json.MarshalIndent(m, "", "  ")
	name, _ = m["name"].(string)
	return string(b), name, err
}

// appNameForm is the form of an App's name: it goes into addresses and the string to copy.
var appNameForm = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

// readAppManifests are the other Apps' manifests in value, APP_MANIFESTS, or an error when
// value isn't a JSON array of Apps named once each, none of them signin, the sign-in App.
func readAppManifests(value, signin string) ([]map[string]any, error) {
	var apps []map[string]any
	if json.Unmarshal([]byte(value), &apps) != nil {
		return nil, errors.New("APP_MANIFESTS isn't a JSON array of App manifests")
	}
	seen := map[string]bool{signin: true}
	for i, m := range apps {
		name, _ := m["name"].(string)
		if name == "" {
			return nil, fmt.Errorf("APP_MANIFESTS: manifest %d has no name", i+1)
		}
		if !appNameForm.MatchString(name) {
			return nil, fmt.Errorf("APP_MANIFESTS: manifest %d's name %q isn't letters, digits and hyphens", i+1, name)
		}
		if seen[name] {
			return nil, fmt.Errorf("APP_MANIFESTS: the name %s is the sign-in App's or another manifest's", name)
		}
		seen[name] = true
	}
	return apps, nil
}

// forSetup is manifest m with its redirect_url set to the setup page, indented.
func (s *Service) forSetup(m map[string]any) string {
	offered := map[string]any{"redirect_url": s.address + "/setup"}
	for k, v := range m {
		if k != "redirect_url" {
			offered[k] = v
		}
	}
	b, _ := json.MarshalIndent(offered, "", "  ")
	return string(b)
}

// setupCookie binds a browser to its setup's state, for setupLife.
const setupCookie = "__Host-setup"

// setupLife is how long a setup's state may be used: GitHub's life for the code.
const setupLife = time.Hour

// setup is GET /setup?app=<name>: the App's manifest and a form that creates it on GitHub, or
// GitHub's return with its code. Without either it leads to /, the sign-in and every App's status.
func (s *Service) setup(w http.ResponseWriter, r *http.Request) {
	if code := r.URL.Query().Get("code"); code != "" {
		app, valid := s.setupStateValid(r)
		if !valid {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, refusedSetupPage)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		codePage.Execute(w, codeShown{Code: code, App: app, Workflow: importWorkflow})
		return
	}
	name := r.URL.Query().Get("app")
	if name == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	offered, sealedName := s.manifest, ""
	if name != s.appName {
		sealedName = name
		offered = ""
		for _, m := range s.apps {
			if m["name"] == name {
				offered = s.forSetup(m)
			}
		}
		if offered == "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, unknownAppPage)
			return
		}
	}
	state, err := s.randomID()
	var sealed string
	if err == nil {
		sealed, err = s.seal(setupCookie, signInStart{state: state, verifier: sealedName, at: s.cfg.Now()})
	}
	if err != nil {
		s.unavailable(w, http.StatusInternalServerError, "The setup page isn't available right now.", "No random value could be made: "+err.Error())
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: setupCookie, Value: sealed, Path: "/", MaxAge: int(setupLife.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	form := createForm{
		Action:   s.cfg.GitHubURL + "/organizations/" + url.PathEscape(s.org) + "/settings/apps/new?state=" + url.QueryEscape(state),
		Manifest: offered,
		Name:     name,
	}
	var m struct {
		Description string            `json:"description"`
		Permissions map[string]string `json:"default_permissions"`
		Callbacks   []string          `json:"callback_urls"`
	}
	json.Unmarshal([]byte(offered), &m)
	form.Description, form.Callbacks = m.Description, m.Callbacks
	for _, p := range slices.Sorted(maps.Keys(m.Permissions)) {
		form.Permissions = append(form.Permissions, p+": "+m.Permissions[p])
	}
	createPage.Execute(w, form)
}

// createForm is what the setup page shows: the form's action, the manifest it posts and the
// App's name.
type createForm struct {
	Action, Manifest, Name, Description string
	Permissions, Callbacks              []string
}

var createPage = template.Must(template.New("create").Parse(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/style.css"><title>Tackler: create {{.Name}}</title></head>
<body>
<header><h1>Tackler</h1></header>
<h2>Create {{.Name}}</h2>
<p>GitHub asks an owner of the organization to confirm, then sends you back here with a code to import.</p>
<dl>
<dt>App</dt><dd>{{.Name}}</dd>
{{if .Description}}<dt>For</dt><dd>{{.Description}}</dd>
{{end}}<dt>Permissions</dt><dd>{{range .Permissions}}<code>{{.}}</code><br>{{else}}none{{end}}</dd>
{{if .Callbacks}}<dt>Callback</dt><dd>{{range .Callbacks}}<code>{{.}}</code><br>{{end}}</dd>
{{end}}</dl>
<form method="post" action="{{.Action}}">
<input type="hidden" name="manifest" value="{{.Manifest}}">
<button class="primary" type="submit">Create the App on GitHub</button>
</form>
<details><summary>Full manifest</summary>
<pre>{{.Manifest}}</pre>
</details>
</body>
</html>
`))

// setupStateValid reports whether r's state is the one sealed in its setup cookie, at most an
// hour ago.
// It also gives the name of the App the setup was for.
func (s *Service) setupStateValid(r *http.Request) (string, bool) {
	c, err := r.Cookie(setupCookie)
	if err != nil {
		return "", false
	}
	start, err := s.open(setupCookie, c.Value)
	ok := err == nil && subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("state")), []byte(start.state)) == 1 &&
		s.cfg.Now().Sub(start.at) <= setupLife
	// The sign-in App's setup seals no name (its name may hold anything); the others' are
	// letters, digits and hyphens.
	if start.verifier == "" {
		return s.appName, ok
	}
	return start.verifier, ok
}

// unknownAppPage answers /setup?app= for a name that isn't one of Tackler's Apps.
const unknownAppPage = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/style.css"><title>Tackler</title></head>
<body>
<header><h1>Tackler</h1></header>
<p>That isn't one of Tackler's Apps.</p>
<p><a href="/setup">Set up Tackler's Apps</a></p>
</body>
</html>
`

const refusedSetupPage = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/style.css"><title>Tackler</title></head>
<body>
<header><h1>Tackler</h1></header>
<p>This setup can't be finished here: it didn't come back from GitHub with its own state, so its code isn't shown.</p>
<p><a href="/setup">Set up the sign-in App</a></p>
</body>
</html>
`

// importWorkflow is the workflow that imports an App's key with GitHub's code.
const importWorkflow = "https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml"

// codeShown is what the return from GitHub shows: the string to copy, <App>:<code>, and the
// steps to import it.
type codeShown struct{ Code, App, Workflow string }

var codePage = template.Must(template.New("code").Parse(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/style.css"><title>Tackler: import the sign-in App's key</title></head>
<body>
<header><h1>Tackler</h1></header>
<p>GitHub created the App {{.App}}. Copy this string; its code is valid for an hour and once:</p>
<pre class="copy">{{.App}}:{{.Code}}</pre>
<ol>
<li>Open the repository's Actions and the workflow <a href="{{.Workflow}}">Setup · Import an App key</a>.</li>
<li>Run it with the whole string.</li>
<li>Do it within the hour: the code expires then.</li>
<li>When the import has run, install the App on the organization: <a href="https://github.com/apps/{{.App}}/installations/new">install {{.App}}</a>.</li>
</ol>
</body>
</html>
`))
