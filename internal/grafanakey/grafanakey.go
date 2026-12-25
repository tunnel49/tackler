// Package grafanakey makes a key for an access policy at Grafana Cloud and adds it to a secret in
// Secret Manager (spec grafana-cloud), so that the key is in no plan, state or log. A key that can't be
// stored is deleted again. An older key is left to expire: what uses it goes on until it reads the
// secret's newest version.
package grafanakey

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/keymaker"
)

// Now is the time the key's name and expiry are made from. Tests set it.
var Now = time.Now

// Main makes the key args describe, with the environment it is run in: Tackler's key for Grafana Cloud
// in TF_VAR_token_grafana and the stage's access token in GOOGLE_OAUTH_ACCESS_TOKEN. It returns the
// exit code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	stop := func(msg string) int {
		fmt.Fprintln(stderr, msg)
		return 1
	}
	flags := flag.NewFlagSet("grafana-key", flag.ContinueOnError)
	flags.SetOutput(stderr)
	policy := flags.String("policy", "", "the access policy's ID")
	region := flags.String("region", "", "the policy's region, such as prod-eu-west-2")
	name := flags.String("name", "", "the key's name, to which the time is added")
	secret := flags.String("secret", "", "projects/<project>/secrets/<name>")
	days := flags.Int("days", 0, "how many days the key lasts")
	if flags.Parse(args) != nil {
		return 1
	}
	if *policy == "" || *region == "" || *name == "" || *days <= 0 || !keymaker.SecretForm.MatchString(*secret) {
		return stop("grafana-key needs -policy, -region, -name, -days and -secret projects/<project>/secrets/<name>")
	}
	get := func(name string) string { return keymaker.Getenv(env, name) }
	tackler, google := get("TF_VAR_token_grafana"), get("GOOGLE_OAUTH_ACCESS_TOKEN")
	if tackler == "" || tackler == "none" {
		return stop("no key was made for " + *name + ": Tackler's key for Grafana Cloud is missing (TF_VAR_token_grafana), as at Plan; Apply gives it")
	}
	if google == "" {
		return stop("no key was made for " + *name + ": GOOGLE_OAUTH_ACCESS_TOKEN must be set, as Apply does")
	}
	grafana := keymaker.API{Name: "Grafana", URL: keymaker.OrDefault(get("GRAFANA_CLOUD_API_URL"), "https://www.grafana.com/api/v1") + "/", Token: tackler}
	secrets := keymaker.API{Name: "Google", URL: keymaker.OrDefault(get("SECRETMANAGER_API_URL"), "https://secretmanager.googleapis.com") + "/v1/", Token: google}

	// The key is shown once, so whether it can be stored is checked before it is made.
	if err := secrets.MayAdd(*secret); err != nil {
		return stop("no key was made for " + *name + ": " + err.Error())
	}
	now := Now().UTC()
	// Names are unique in the organization and region, so a later key can't be refused for an old one.
	keyName := *name + "-" + now.Format("20060102-150405")
	id, key, err := makeKey(grafana, *policy, *region, keyName, now.AddDate(0, 0, *days))
	if err == nil {
		err = secrets.AddVersion(*secret, key)
	}
	if err != nil && id == "" {
		return stop("no key was made for " + *name + ": " + err.Error())
	}
	if err != nil {
		msg := "the key made for " + *name + " isn't in " + *secret + ": " + err.Error()
		if err := deleteKey(grafana, id, *region); err != nil {
			return stop(msg + ". Deleting it failed too, so delete key " + id + " (" + keyName + ") at Grafana by hand: " + err.Error())
		}
		return stop(msg + ". It was deleted again")
	}
	fmt.Fprintf(stdout, "A new key for %s (key %s, named %s, lasts %d days) is the newest version of %s.\n", *name, id, keyName, *days, *secret)
	return 0
}

// makeKey makes a key for the access policy. The ID is "" when Grafana made none.
func makeKey(a keymaker.API, policy, region, name string, expires time.Time) (id, key string, err error) {
	var made struct {
		ID    json.RawMessage
		Token string
	}
	err = a.Call("POST", "tokens?region="+url.QueryEscape(region), "make a key for "+name, map[string]any{
		"accessPolicyId": policy, "name": name, "expiresAt": expires.Format(time.RFC3339),
	}, &made)
	if err != nil {
		return "", "", err
	}
	id = strings.Trim(string(made.ID), `"`)
	if id == "null" {
		id = ""
	}
	if id == "" || made.Token == "" {
		return id, "", errors.New("Grafana's answer holds no key")
	}
	return id, made.Token, nil
}

// deleteKey deletes the key.
func deleteKey(a keymaker.API, id, region string) error {
	return a.Call("DELETE", "tokens/"+url.PathEscape(id)+"?region="+url.QueryEscape(region), "delete key "+id, nil, nil)
}
