// Package temporalkey makes an API key for a service account at Temporal Cloud and adds it to a secret
// in Secret Manager (spec temporal-cloud), so that the key is in no plan, state or log. A key that can't
// be stored is deleted again. An older key is left to expire: what uses it goes on until it reads the
// secret's newest version.
package temporalkey

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/keymaker"
)

// apiVersion is the version of Temporal's Cloud Ops API asked for, the one its provider in
// tofu/3-weave uses.
const apiVersion = "v0.26.0"

// Wait is how long to wait between looks at whether Temporal has made the key, and looks how many to
// take. Tests set Wait to 0.
var Wait, looks = 2 * time.Second, 60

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
	if *account == "" || *name == "" || *days <= 0 || !keymaker.SecretForm.MatchString(*secret) {
		return stop("temporal-key needs -account, -name, -days and -secret projects/<project>/secrets/<name>")
	}
	get := func(name string) string { return keymaker.Getenv(env, name) }
	tackler, google := get("TF_VAR_token_temporal"), get("GOOGLE_OAUTH_ACCESS_TOKEN")
	if tackler == "" || tackler == "none" || google == "" {
		return stop("no key was made for " + *name + ": TF_VAR_token_temporal and GOOGLE_OAUTH_ACCESS_TOKEN must be set, as Apply does")
	}
	temporal := keymaker.API{Name: "Temporal", URL: keymaker.OrDefault(get("TEMPORAL_API_URL"), "https://saas-api.tmprl.cloud") + "/cloud/", Token: tackler,
		Header: map[string]string{"temporal-cloud-api-version": apiVersion}}
	secrets := keymaker.API{Name: "Google", URL: keymaker.OrDefault(get("SECRETMANAGER_API_URL"), "https://secretmanager.googleapis.com") + "/v1/", Token: google}

	// The key is shown once, so whether it can be stored is checked before it is made.
	if err := secrets.MayAdd(*secret); err != nil {
		return stop("no key was made for " + *name + ": " + err.Error())
	}
	id, key, err := makeKey(temporal, *account, *name, time.Now().UTC().AddDate(0, 0, *days))
	if err == nil {
		err = secrets.AddVersion(*secret, key)
	}
	if err != nil && id == "" {
		return stop("no key was made for " + *name + ": " + err.Error())
	}
	if err != nil {
		msg := "the key made for " + *name + " isn't in " + *secret + ": " + err.Error()
		if err := deleteKey(temporal, id); err != nil {
			return stop(msg + ". Deleting it failed too, so delete key " + id + " at https://cloud.temporal.io/keys: " + err.Error())
		}
		return stop(msg + ". It was deleted again")
	}
	fmt.Fprintf(stdout, "A new key for %s (key %s, lasts %d days) is the newest version of %s.\n", *name, id, *days, *secret)
	return 0
}

// operation is Temporal's work on a request.
type operation struct {
	ID, State string
	Reason    string `json:"failureReason"`
}

// makeKey makes a key for the service account and waits until it is there. The ID is "" when
// Temporal made none.
func makeKey(a keymaker.API, account, name string, expires time.Time) (id, key string, err error) {
	var made struct {
		KeyID     string
		Token     string
		Operation operation `json:"asyncOperation"`
	}
	err = a.Call("POST", "api-keys", "make a key for "+name, map[string]any{"spec": map[string]any{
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
		if err := a.Call("GET", "operations/"+url.PathEscape(op.ID), "say whether the key is made", nil, &now); err != nil {
			return id, "", err
		}
		op.State, op.Reason = now.Operation.State, now.Operation.Reason
	}
	return id, made.Token, nil
}

// deleteKey deletes the key.
func deleteKey(a keymaker.API, id string) error {
	var k struct {
		APIKey struct{ ResourceVersion string }
	}
	path := "api-keys/" + url.PathEscape(id)
	if err := a.Call("GET", path, "read key "+id, nil, &k); err != nil {
		return err
	}
	return a.Call("DELETE", path+"?resourceVersion="+url.QueryEscape(k.APIKey.ResourceVersion), "delete key "+id, nil, nil)
}
