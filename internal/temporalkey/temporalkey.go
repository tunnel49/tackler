// Package temporalkey makes an API key for a service account at Temporal Cloud and adds it to a secret
// in Secret Manager (spec temporal-cloud), so that the key is in no plan, state or log. A key that can't
// be stored is deleted again. An older key is left to expire: what uses it goes on until it reads the
// secret's newest version.
package temporalkey

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// apiVersion is the version of Temporal's Cloud Ops API asked for, the one its provider in
// tofu/3-weave uses.
const apiVersion = "v0.26.0"

// Wait is how long to wait between looks at whether Temporal has made the key, and looks how many to
// take. Tests set Wait to 0.
var Wait, looks = 2 * time.Second, 60

var secretForm = regexp.MustCompile(`^projects/[^/]+/secrets/[^/]+$`)

// Main makes the key args describe, with the environment OpenTofu runs it in: Tackler's key for Temporal
// Cloud in TF_VAR_token_temporal and the stage's access token in GOOGLE_OAUTH_ACCESS_TOKEN. It returns
// the exit code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	stop := func(msg string) int {
		fmt.Fprintln(stderr, msg) // OpenTofu puts it in its own error, which Apply shows
		return 1
	}
	flags := flag.NewFlagSet("temporal-key", flag.ContinueOnError)
	flags.SetOutput(stderr)
	account := flags.String("account", "", "the service account's ID at Temporal")
	name := flags.String("name", "", "the key's display name")
	secret := flags.String("secret", "", "projects/<project>/secrets/<name>")
	days := flags.Int("days", 0, "how many days the key lasts")
	if flags.Parse(args) != nil {
		return 1
	}
	if *account == "" || *name == "" || *days <= 0 || !secretForm.MatchString(*secret) {
		return stop("temporal-key needs -account, -name, -days and -secret projects/<project>/secrets/<name>")
	}
	get := func(name string) string {
		for _, kv := range env {
			if n, v, _ := strings.Cut(kv, "="); n == name {
				return v
			}
		}
		return ""
	}
	tackler, google := get("TF_VAR_token_temporal"), get("GOOGLE_OAUTH_ACCESS_TOKEN")
	if tackler == "" || tackler == "none" || google == "" {
		return stop("no key was made for " + *name + ": TF_VAR_token_temporal and GOOGLE_OAUTH_ACCESS_TOKEN must be set, as Apply does")
	}
	temporal := api{name: "Temporal", url: orDefault(get("TEMPORAL_API_URL"), "https://saas-api.tmprl.cloud") + "/cloud/", token: tackler}
	secrets := api{name: "Google", url: orDefault(get("SECRETMANAGER_API_URL"), "https://secretmanager.googleapis.com") + "/v1/", token: google}

	// The key is shown once, so whether it can be stored is checked before it is made.
	if err := secrets.mayAdd(*secret); err != nil {
		return stop("no key was made for " + *name + ": " + err.Error())
	}
	id, key, err := temporal.makeKey(*account, *name, time.Now().UTC().AddDate(0, 0, *days))
	if err == nil {
		err = secrets.addVersion(*secret, key)
	}
	if err != nil && id == "" {
		return stop("no key was made for " + *name + ": " + err.Error())
	}
	if err != nil {
		msg := "the key made for " + *name + " isn't in " + *secret + ": " + err.Error()
		if err := temporal.deleteKey(id); err != nil {
			return stop(msg + ". Deleting it failed too, so delete key " + id + " at https://cloud.temporal.io/keys: " + err.Error())
		}
		return stop(msg + ". It was deleted again")
	}
	fmt.Fprintf(stdout, "A new key for %s (key %s, lasts %d days) is the newest version of %s.\n", *name, id, *days, *secret)
	return 0
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return strings.TrimSuffix(s, "/")
}

// api is a JSON API called with a bearer token.
type api struct{ name, url, token string }

// call sends in (nil for none) and decodes the answer into out (nil to drop it). A refusal is an
// error with the service's own answer; what names what was asked.
func (a api) call(method, path, what string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, a.url+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	req.Header.Set("Content-Type", "application/json")
	if a.name == "Temporal" {
		req.Header.Set("temporal-cloud-api-version", apiVersion)
	}
	res, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("%s can't be reached to %s: %w", a.name, what, err)
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		answer, _ := io.ReadAll(io.LimitReader(res.Body, 4<<10))
		return fmt.Errorf("%s refused to %s: %s: %s", a.name, what, res.Status, strings.Join(strings.Fields(string(answer)), " "))
	}
	if out == nil {
		return nil
	}
	// The answer can hold a key: a failure to read it never shows it.
	var answer any
	if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&answer) != nil {
		return fmt.Errorf("%s's answer when asked to %s isn't JSON", a.name, what)
	}
	data, err := json.Marshal(plainNames(answer))
	if err != nil || json.Unmarshal(data, out) != nil {
		return fmt.Errorf("%s's answer when asked to %s has another form than expected", a.name, what)
	}
	return nil
}

// plainNames is v with every name without its underscores: Temporal doesn't document whether its JSON
// has key_id or keyId, and a key is shown only once. encoding/json then ignores the case.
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

// mayAdd is an error when the caller can't add a version to secret.
func (a api) mayAdd(secret string) error {
	const add = "secretmanager.versions.add"
	var held struct {
		Permissions []string `json:"permissions"`
	}
	if err := a.call("POST", secret+":testIamPermissions", "check the secret "+secret, map[string]any{"permissions": []string{add}}, &held); err != nil {
		return err
	}
	if len(held.Permissions) == 0 {
		return fmt.Errorf("the stage's account may not add a version to %s (%s)", secret, add)
	}
	return nil
}

// addVersion makes key the newest version of secret.
func (a api) addVersion(secret, key string) error {
	return a.call("POST", secret+":addVersion", "add a version to "+secret,
		map[string]any{"payload": map[string][]byte{"data": []byte(key)}}, nil)
}

// operation is Temporal's work on a request.
type operation struct {
	ID, State string
	Reason    string `json:"failureReason"`
}

// makeKey makes a key for the service account and waits until it is there. The ID is "" when
// Temporal made none.
func (a api) makeKey(account, name string, expires time.Time) (id, key string, err error) {
	var made struct {
		KeyID     string
		Token     string
		Operation operation `json:"asyncOperation"`
	}
	err = a.call("POST", "api-keys", "make a key for "+name, map[string]any{"spec": map[string]any{
		"ownerId": account, "ownerType": "OWNER_TYPE_SERVICE_ACCOUNT", "displayName": name,
		"description": "Made by Tackler (tofu/3-weave).", "expiryTime": expires.Format(time.RFC3339),
	}}, &made)
	if err != nil {
		return "", "", err
	}
	id, op := made.KeyID, made.Operation
	if id == "" || made.Token == "" {
		return id, "", errors.New("Temporal's answer holds no key")
	}
	for i := 0; op.ID != ""; i++ {
		switch strings.TrimPrefix(strings.ToUpper(op.State), "STATE_") {
		case "FULFILLED":
			return id, made.Token, nil
		case "FAILED", "CANCELLED", "REJECTED":
			return id, "", fmt.Errorf("Temporal didn't make the key: %s %s", op.State, op.Reason)
		}
		if i == looks {
			return id, "", fmt.Errorf("Temporal hasn't made the key after %s: its state is %q", time.Duration(looks)*Wait, op.State)
		}
		time.Sleep(Wait)
		var now struct {
			Operation operation `json:"asyncOperation"`
		}
		if err := a.call("GET", "operations/"+url.PathEscape(op.ID), "say whether the key is made", nil, &now); err != nil {
			return id, "", err
		}
		op.State, op.Reason = now.Operation.State, now.Operation.Reason
	}
	return id, made.Token, nil
}

// deleteKey deletes the key.
func (a api) deleteKey(id string) error {
	var k struct {
		APIKey struct{ ResourceVersion string }
	}
	path := "api-keys/" + url.PathEscape(id)
	if err := a.call("GET", path, "read key "+id, nil, &k); err != nil {
		return err
	}
	return a.call("DELETE", path+"?resourceVersion="+url.QueryEscape(k.APIKey.ResourceVersion), "delete key "+id, nil, nil)
}
