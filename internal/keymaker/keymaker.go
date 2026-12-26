// Package keymaker is what the programs that make a key at another service and add it to a secret in
// Secret Manager have in common (temporalkey, grafanakey): reading the environment, calling a JSON API
// with a bearer token, and checking and writing the secret.
package keymaker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// SecretForm is how a secret is given: projects/<project>/secrets/<name>.
var SecretForm = regexp.MustCompile(`^projects/[^/]+/secrets/[^/]+$`)

// Getenv returns the value of name in env (a list of NAME=value), or "".
func Getenv(env []string, name string) string {
	for _, kv := range env {
		if n, v, _ := strings.Cut(kv, "="); n == name {
			return v
		}
	}
	return ""
}

// OrDefault is s without a trailing slash, or def when s is empty.
func OrDefault(s, def string) string {
	if s == "" {
		return def
	}
	return strings.TrimSuffix(s, "/")
}

// API is a JSON API called with a bearer token. Name is how errors call the service, URL its address
// with a trailing slash, Header what else each request carries.
type API struct {
	Name, URL, Token string
	Header           map[string]string
}

// RefusedError is a service's refusal, with its HTTP status.
type RefusedError struct {
	Code int
	Msg  string
}

func (e *RefusedError) Error() string { return e.Msg }

// GrafanaCloud is Tackler's access to Grafana Cloud's API: its key from TF_VAR_token_grafana and its
// address from GRAFANA_CLOUD_API_URL, or def. what is not done when the key is missing
// (none at Plan); the error says so.
func GrafanaCloud(env []string, what, def string) (API, error) {
	key := Getenv(env, "TF_VAR_token_grafana")
	if key == "" || key == "none" {
		return API{}, fmt.Errorf("%s: Tackler's key for Grafana Cloud is missing (TF_VAR_token_grafana), as at Plan; Apply gives it", what)
	}
	return API{Name: "Grafana", URL: OrDefault(Getenv(env, "GRAFANA_CLOUD_API_URL"), def) + "/", Token: key}, nil
}

// Call sends in (nil for none) and decodes the answer into out (nil to drop it). A refusal is an
// error with the service's own answer; what names what was asked.
func (a API) Call(method, path, what string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, a.URL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+a.Token)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range a.Header {
		req.Header.Set(k, v)
	}
	res, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("%s can't be reached to %s: %w", a.Name, what, err)
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		answer, _ := io.ReadAll(io.LimitReader(res.Body, 4<<10))
		return &RefusedError{Code: res.StatusCode, Msg: fmt.Sprintf("%s refused to %s: %s: %s", a.Name, what, res.Status, strings.Join(strings.Fields(string(answer)), " "))}
	}
	if out == nil {
		return nil
	}
	// The answer can hold a key: a failure to read it never shows it.
	var answer any
	if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&answer) != nil {
		return fmt.Errorf("%s's answer when asked to %s isn't JSON", a.Name, what)
	}
	data, err := json.Marshal(plainNames(answer))
	if err != nil || json.Unmarshal(data, out) != nil {
		return fmt.Errorf("%s's answer when asked to %s has another form than expected", a.Name, what)
	}
	return nil
}

// plainNames is v with every name without its underscores, so that key_id and keyId are alike to
// encoding/json, which ignores the case.
func plainNames(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for name, value := range v {
			out[strings.ReplaceAll(name, "_", "")] = plainNames(value)
		}
		return out
	case []any:
		for i := range v {
			v[i] = plainNames(v[i])
		}
	}
	return v
}

// MayAdd is an error when the caller can't add a version to secret.
func (a API) MayAdd(secret string) error {
	const add = "secretmanager.versions.add"
	var held struct {
		Permissions []string `json:"permissions"`
	}
	if err := a.Call("POST", secret+":testIamPermissions", "check the secret "+secret, map[string]any{"permissions": []string{add}}, &held); err != nil {
		return err
	}
	if len(held.Permissions) == 0 {
		return fmt.Errorf("the stage's account may not add a version to %s (%s)", secret, add)
	}
	return nil
}

// AddVersion makes key the newest version of secret.
func (a API) AddVersion(secret, key string) error {
	return a.Call("POST", secret+":addVersion", "add a version to "+secret,
		map[string]any{"payload": map[string][]byte{"data": []byte(key)}}, nil)
}
