package console

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
)

// setupCookie names the browser's App creation under way (Lax, as the sign-in's).
const setupCookie = "__Host-setup"

var codeForm = regexp.MustCompile(`^[A-Za-z0-9]+$`)

// setup creates the sign-in App from its manifest (design.md, Decision 8): it posts the manifest
// to GitHub's "create an App from a manifest" page of the organization, and shows the one-time
// code GitHub sends back, for Setup · Import an App key.
func (c *console) setup(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Has("code") || q.Has("state") {
		c.created(w, r, q.Get("code"), q.Get("state"))
		return
	}
	var manifest map[string]any
	if err := json.Unmarshal(c.s.manifest, &manifest); err != nil {
		c.problem(w, http.StatusInternalServerError, "The sign-in App's manifest in the image is not JSON: "+err.Error())
		return
	}
	manifest["redirect_url"] = c.s.url + "/setup"
	body, _ := json.Marshal(manifest)
	id, fl := random(), flow{state: random(), expires: c.now().Add(flowTTL)}
	c.setups.put(id, fl)
	http.SetCookie(w, &http.Cookie{Name: setupCookie, Value: id, Path: "/", MaxAge: int(flowTTL.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	render(w, http.StatusOK, "setup", map[string]any{
		"Action":   c.s.github + "/organizations/" + url.PathEscape(c.s.org) + "/settings/apps/new?" + url.Values{"state": {fl.state}}.Encode(),
		"Manifest": string(body), "Name": manifest["name"], "Pretty": pretty(manifest),
	})
}

// created shows the code GitHub sent back, when this browser asked for it.
func (c *console) created(w http.ResponseWriter, r *http.Request, code, state string) {
	cookie, err := r.Cookie(setupCookie)
	http.SetCookie(w, &http.Cookie{Name: setupCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	if err != nil {
		c.problem(w, http.StatusBadRequest, "This code wasn't asked for from this browser, or it took too long. Start again at /setup.")
		return
	}
	fl, ok := c.setups.take(cookie.Value, c.now())
	if !ok || state == "" || state != fl.state || !codeForm.MatchString(code) {
		c.problem(w, http.StatusBadRequest, "This code wasn't asked for from this browser, or it took too long. Start again at /setup.")
		return
	}
	var manifest struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(c.s.manifest, &manifest)
	render(w, http.StatusOK, "created", map[string]any{"Code": code, "Name": manifest.Name,
		"Import": c.s.github + "/" + c.s.repository + "/actions/workflows/app-import.yaml"})
}

func pretty(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}
