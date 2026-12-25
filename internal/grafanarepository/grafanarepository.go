// Package grafanarepository tells a stack's Grafana at Grafana Cloud to read dashboards from a folder of
// a public GitHub repository (spec grafana-cloud). It signs in with a service account that it makes for
// itself, whose token lasts ten minutes, and deletes it before it ends.
package grafanarepository

import (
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

	"github.com/tunnel49/tackler/internal/keymaker"
)

// Now is the time the service account's name is made from. Tests set it.
var Now = time.Now

// Wait is how long Grafana has to read the repository, and Poll how often it is asked. Tests shorten them.
var (
	Wait = 2 * time.Minute
	Poll = 2 * time.Second
)

var (
	nameForm = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)
	idForm   = regexp.MustCompile(`^[0-9]+$`)
)

// Main sets up the repository args describe, with the environment it is run in: Tackler's key for
// Grafana Cloud in TF_VAR_token_grafana. It returns the exit code.
func Main(args, env []string, stdout, stderr io.Writer) (code int) {
	stop := func(msg string) int {
		fmt.Fprintln(stderr, msg)
		return 1
	}
	flags := flag.NewFlagSet("grafana-repository", flag.ContinueOnError)
	flags.SetOutput(stderr)
	stack := flags.String("stack", "", "the stack's name, such as tunnel49")
	stackID := flags.String("stack-id", "", "the stack's ID, such as 1978734")
	name := flags.String("name", "", "the repository's name at Grafana, such as weave")
	title := flags.String("title", "", "the repository's title")
	repoURL := flags.String("url", "", "the GitHub repository's address")
	branch := flags.String("branch", "", "the branch to read")
	path := flags.String("path", "", "the folder to read")
	if flags.Parse(args) != nil {
		return 1
	}
	if !nameForm.MatchString(*stack) || !idForm.MatchString(*stackID) || !nameForm.MatchString(*name) ||
		*title == "" || *repoURL == "" || *branch == "" || *path == "" {
		return stop("grafana-repository needs -stack, -stack-id (digits), -name, -title, -url, -branch and -path")
	}
	what := "no repository " + *name + " was set up"
	cloud, err := keymaker.GrafanaCloud(env, what, "https://www.grafana.com/api")
	if err != nil {
		return stop(err.Error())
	}
	account := "instances/" + *stack + "/api/serviceaccounts"

	// The account is made for this run only and deleted whatever happens.
	var made struct{ ID json.RawMessage }
	err = cloud.Call("POST", account, "make a service account", map[string]any{
		"name": "tackler-repository-" + Now().UTC().Format("20060102-150405"), "role": "Admin",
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
		map[string]any{"name": "tackler-repository", "secondsToLive": 600}, &token)
	if err == nil && token.Key == "" {
		err = errors.New("Grafana's answer holds no token")
	}
	if err != nil {
		return stop(what + ": " + err.Error())
	}

	grafana := keymaker.API{
		Name: "Grafana", Token: token.Key,
		URL: keymaker.OrDefault(keymaker.Getenv(env, "GRAFANA_URL"), "https://"+*stack+".grafana.net") +
			"/apis/provisioning.grafana.app/v0alpha1/namespaces/stacks-" + *stackID + "/repositories",
	}
	if err := set(grafana, *name, map[string]any{
		"apiVersion": "provisioning.grafana.app/v0alpha1",
		"kind":       "Repository",
		"metadata":   map[string]any{"name": *name},
		"spec": map[string]any{
			"title":     *title,
			"type":      "github",
			"workflows": []string{},
			"sync":      map[string]any{"enabled": true, "target": "folder", "intervalSeconds": 60},
			"github":    map[string]any{"url": *repoURL, "branch": *branch, "path": *path},
		},
	}); err != nil {
		return stop(what + ": " + err.Error())
	}
	if err := read(grafana, *name); err != nil {
		return stop(what + ": " + err.Error())
	}
	fmt.Fprintf(stdout, "Grafana of %s reads the dashboards in %s of %s (branch %s) as repository %s.\n", *stack, *path, *repoURL, *branch, *name)
	return 0
}

// set makes the repository, or changes it when it exists. Never a PUT.
func set(a keymaker.API, name string, body map[string]any) error {
	a.URL += "/"
	err := a.Call("POST", "", "make repository "+name, body, nil)
	var refused *keymaker.RefusedError
	if errors.As(err, &refused) && refused.Code == http.StatusConflict {
		a.Header = map[string]string{"Content-Type": "application/merge-patch+json"}
		err = a.Call("PATCH", url.PathEscape(name), "change repository "+name, body, nil)
	}
	return err
}

// messages is a list of messages, or one.
type messages []string

func (m *messages) UnmarshalJSON(data []byte) error {
	var one string
	if json.Unmarshal(data, &one) == nil {
		*m = messages{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return err
	}
	*m = many
	return nil
}

func (m messages) String() string { return strings.Join(m, "; ") }

// read waits until Grafana has read the repository, and is an error with Grafana's message when it can't.
func read(a keymaker.API, name string) error {
	a.URL += "/"
	deadline := time.Now().Add(Wait)
	for {
		var got struct {
			Metadata struct{ Generation int64 }
			Status   struct {
				ObservedGeneration int64
				Health             struct {
					Healthy *bool
					Message messages
				}
				Sync struct {
					State   string
					Message messages
				}
			}
		}
		if err := a.Call("GET", url.PathEscape(name), "get repository "+name, nil, &got); err != nil {
			return err
		}
		st := got.Status
		if st.ObservedGeneration == got.Metadata.Generation {
			if st.Health.Healthy != nil && !*st.Health.Healthy {
				return fmt.Errorf("Grafana can't reach the repository: %s", st.Health.Message)
			}
			switch st.Sync.State {
			case "success":
				return nil
			case "warning", "error":
				return fmt.Errorf("Grafana can't use the repository (%s): %s", st.Sync.State, st.Sync.Message)
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("Grafana hasn't read repository %s within %s", name, Wait)
		}
		time.Sleep(Poll)
	}
}
