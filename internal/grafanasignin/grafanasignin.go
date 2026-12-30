// Package grafanasignin is the sign-in the programs that set something up in a stack's own Grafana have in
// common (grafanarepository, grafanaalerts): a service account made for the run, whose token lasts ten
// minutes, deleted before the program ends (spec grafana-cloud).
package grafanasignin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"sync"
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

// Redactor is a writer that replaces secrets, also as JSON writes them, by [hidden] before it passes
// text on.
type Redactor struct {
	W io.Writer

	mu      sync.Mutex
	secrets []string
}

// Add makes the writer hide s from now on.
func (r *Redactor) Add(s string) {
	if s == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	forms := []string{s}
	if b, err := json.Marshal(s); err == nil {
		forms = append(forms, string(b[1:len(b)-1]))
	}
	var plain strings.Builder
	enc := json.NewEncoder(&plain)
	enc.SetEscapeHTML(false)
	if enc.Encode(s) == nil {
		p := strings.TrimSpace(plain.String())
		forms = append(forms, p[1:len(p)-1])
	}
	r.secrets = append(r.secrets, forms...)
}

func (r *Redactor) Write(p []byte) (int, error) {
	r.mu.Lock()
	text := string(p)
	for _, s := range r.secrets {
		text = strings.ReplaceAll(text, s, "[hidden]")
	}
	r.mu.Unlock()
	if _, err := r.W.Write([]byte(text)); err != nil {
		return 0, err
	}
	return len(p), nil
}
