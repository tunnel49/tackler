package signin

// The sign-in App's setup page, on the service's own origin (openspec change signin-setup-page).

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
)

// readManifest is the sign-in App's manifest in value, SIGNIN_MANIFEST, with its redirect_url
// set to address/setup, indented; or an error when value isn't a JSON object or isn't the App of
// the service at address: its callback_urls must be exactly [address/callback].
func readManifest(value, address string) (string, error) {
	var manifest map[string]any
	if json.Unmarshal([]byte(value), &manifest) != nil || manifest == nil {
		return "", errors.New("SIGNIN_MANIFEST isn't a JSON object")
	}
	callback := address + "/callback"
	if urls, ok := manifest["callback_urls"].([]any); !ok || len(urls) != 1 || urls[0] != callback {
		return "", fmt.Errorf("SIGNIN_MANIFEST isn't this service's sign-in App: its callback_urls must be exactly [%q]", callback)
	}
	manifest["redirect_url"] = address + "/setup"
	b, err := json.MarshalIndent(manifest, "", "  ")
	return string(b), err
}

// setupCookie binds a browser to its setup's state, for an hour: GitHub's life for the code.
const setupCookie = "__Host-setup"

// setup is GET /setup: the sign-in App's manifest and a form that creates the App on GitHub.
func (s *Service) setup(w http.ResponseWriter, r *http.Request) {
	state, err := s.randomID()
	var sealed string
	if err == nil {
		sealed, err = s.seal(signInStart{state: state, at: s.cfg.Now()})
	}
	if err != nil {
		s.unavailable(w, http.StatusInternalServerError, "The setup page isn't available right now.", "No random value could be made: "+err.Error())
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: setupCookie, Value: sealed, Path: "/", MaxAge: 3600,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	createPage.Execute(w, createForm{
		Action:   s.cfg.GitHubURL + "/organizations/" + url.PathEscape(s.org) + "/settings/apps/new?state=" + url.QueryEscape(state),
		Manifest: s.manifest,
	})
}

// createForm is what the setup page shows: the form's action and the manifest it posts.
type createForm struct{ Action, Manifest string }

var createPage = template.Must(template.New("create").Parse(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>Tackler: set up the sign-in App</title></head>
<body>
<p>Create the sign-in App on GitHub from this manifest. GitHub asks an owner of the organization to confirm, then sends you back here with a code to import.</p>
<pre>{{.Manifest}}</pre>
<form method="post" action="{{.Action}}">
<input type="hidden" name="manifest" value="{{.Manifest}}">
<button type="submit">Create the App on GitHub</button>
</form>
</body>
</html>
`))
