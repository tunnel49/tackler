// Package grafanasignin is the sign-in of a program that sets something up in a stack's own Grafana
// (grafanarepository): a service account made for the run, whose token lasts ten minutes, deleted before
// the program ends (spec grafana-cloud).
package grafanasignin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/keymaker"
)

// Run makes a service account at Grafana Cloud for stack, named prefix and the time in UTC, and a token of
// 600 seconds for it, calls use with the token and deletes the account again, also when use fails. Errors
// are written to stderr, led by what; the return value is the exit code.
func Run(env []string, what, prefix, stack string, now func() time.Time, stderr io.Writer, use func(token string) error) (code int) {
	stop := func(msg string) int {
		fmt.Fprintln(stderr, msg)
		return 1
	}
	cloud, err := keymaker.GrafanaCloud(env, what, "https://www.grafana.com/api")
	if err != nil {
		return stop(err.Error())
	}
	account := "instances/" + stack + "/api/serviceaccounts"

	var made struct{ ID json.RawMessage }
	err = cloud.Call("POST", account, "make a service account", map[string]any{
		"name": prefix + now().UTC().Format("20060102-150405"), "role": "Admin",
	}, &made)
	if err != nil {
		return stop(what + ": " + err.Error())
	}
	id := strings.Trim(string(made.ID), `"`)
	if id == "" || id == "null" {
		return stop(what + ": Grafana's answer holds no service account")
	}
	defer func() {
		err := cloud.Call("DELETE", account+"/"+url.PathEscape(id), "delete service account "+id, nil, nil)
		if err != nil {
			fmt.Fprintln(stderr, "the service account "+id+" at Grafana isn't deleted, delete it by hand: "+err.Error())
			code = 1
		}
	}()

	var token struct{ Key string }
	err = cloud.Call("POST", account+"/"+url.PathEscape(id)+"/tokens", "make a token for service account "+id,
		map[string]any{"name": strings.TrimSuffix(prefix, "-"), "secondsToLive": 600}, &token)
	if err == nil && token.Key == "" {
		err = errors.New("Grafana's answer holds no token")
	}
	if err != nil {
		return stop(what + ": " + err.Error())
	}
	if err := use(token.Key); err != nil {
		return stop(what + ": " + err.Error())
	}
	return 0
}
