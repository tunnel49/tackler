// Package grafanaalerts sets up one receiver and alerts in a stack's own Grafana (spec grafana-cloud). It
// signs in as grafanarepository does, with a service account made for the run.
package grafanaalerts

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/tunnel49/tackler/internal/grafanasignin"
	"github.com/tunnel49/tackler/internal/keymaker"
)

// Now is the time the service account's name is made from. Tests set it.
var Now = time.Now

var (
	nameForm = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)
	idForm   = regexp.MustCompile(`^[0-9]+$`)
)

const folderName = "tackler-alerts"

type alert struct {
	Name     string `json:"name"`
	Title    string `json:"title"`
	Query    string `json:"query"`
	Interval string `json:"interval"`
}

// Main sets up what args describe. Tackler's key for Grafana Cloud is TF_VAR_token_grafana in env and the
// receiver's key RECEIVER_KEY. It returns the exit code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	key := keymaker.Getenv(env, "RECEIVER_KEY")
	hide := &grafanasignin.Redactor{W: stderr}
	out := &grafanasignin.Redactor{W: stdout}
	for _, s := range []string{key, keymaker.Getenv(env, "TF_VAR_token_grafana")} {
		hide.Add(s)
		out.Add(s)
	}
	stop := func(msg string) int {
		fmt.Fprintln(hide, msg)
		return 1
	}

	flags := flag.NewFlagSet("grafana-alerts", flag.ContinueOnError)
	flags.SetOutput(hide)
	stack := flags.String("stack", "", "the stack's name, such as tunnel49")
	stackID := flags.String("stack-id", "", "the stack's ID, such as 1978734")
	receiver := flags.String("receiver", "", "the receiver's name")
	address := flags.String("url", "", "the address the receiver calls")
	headersJSON := flags.String("headers", "", "the extra headers, a JSON object of names and values")
	payload := flags.String("payload", "", "a template, in Grafana's template language, for the body of the receiver's call (may be left out)")
	alertsJSON := flags.String("alerts", "", "a JSON list of alerts with name, title, query and interval")
	if flags.Parse(args) != nil {
		return 1
	}

	var problems []string
	if !nameForm.MatchString(*stack) {
		problems = append(problems, "-stack (a name)")
	}
	if !idForm.MatchString(*stackID) {
		problems = append(problems, "-stack-id (digits)")
	}
	if *receiver == "" {
		problems = append(problems, "-receiver")
	}
	if *address == "" {
		problems = append(problems, "-url")
	}
	if key == "" {
		problems = append(problems, "RECEIVER_KEY in the environment")
	}
	headers := map[string]string{}
	if *headersJSON != "" {
		if err := json.Unmarshal([]byte(*headersJSON), &headers); err != nil || headers == nil {
			problems = append(problems, "-headers (a JSON object of names and values)")
			headers = map[string]string{}
		}
	}
	var alerts []alert
	if err := json.Unmarshal([]byte(*alertsJSON), &alerts); err != nil || len(alerts) == 0 {
		problems = append(problems, "-alerts (a JSON list of one alert or more)")
	}
	seen := map[string]bool{}
	var twice []string
	for i, a := range alerts {
		for field, v := range map[string]string{"name": a.Name, "title": a.Title, "query": a.Query, "interval": a.Interval} {
			if v == "" {
				problems = append(problems, fmt.Sprintf("alert %d has no %s", i+1, field))
			}
		}
		if seen[a.Name] && a.Name != "" {
			twice = append(twice, a.Name)
		}
		seen[a.Name] = true
	}
	if len(problems) > 0 {
		return stop("grafana-alerts needs " + join(problems))
	}
	if len(twice) > 0 {
		return stop("grafana-alerts is given two alerts of the same name: " + join(twice))
	}

	what := "no receiver " + *receiver + " or alerts were set up"
	return grafanasignin.Run(env, what, "tackler-alerts-", *stack, Now, hide, func(token string) error {
		hide.Add(token)
		out.Add(token)
		base := keymaker.OrDefault(keymaker.Getenv(env, "GRAFANA_URL"), "https://"+*stack+".grafana.net") + "/apis/"
		ns := "/namespaces/stacks-" + *stackID
		api := func(group, plural string) keymaker.API {
			return keymaker.API{Name: "Grafana", Token: token, URL: base + group + "/v1beta1" + ns + "/" + plural}
		}

		folder := api("folder.grafana.app", "folders")
		if err := set(folder, "Folder", folderName, false, map[string]any{
			"apiVersion": "folder.grafana.app/v1beta1", "kind": "Folder",
			"metadata": map[string]any{"name": folderName},
			"spec":     map[string]any{"title": "Alerts"},
		}); err != nil {
			return err
		}
		recvSettings := map[string]any{
			"url": *address, "httpMethod": "POST", "authorization_scheme": "Bearer",
			"authorization_credentials": key, "headers": headers,
		}
		if *payload != "" {
			recvSettings["payload"] = map[string]any{"template": *payload}
		}
		if err := set(api("notifications.alerting.grafana.app", "receivers"), "receiver", *receiver, true, map[string]any{
			"apiVersion": "notifications.alerting.grafana.app/v1beta1", "kind": "Receiver",
			"metadata": map[string]any{"name": *receiver},
			"spec": map[string]any{
				"title": *receiver,
				"integrations": []any{map[string]any{
					"type": "webhook", "version": "v1", "disableResolveMessage": true,
					"settings": recvSettings,
				}},
			},
		}); err != nil {
			return err
		}
		rules := api("rules.alerting.grafana.app", "alertrules")
		for _, a := range alerts {
			if err := set(rules, "alert", a.Name, true, alertBody(a, *receiver)); err != nil {
				return err
			}
		}
		fmt.Fprintf(out, "Grafana of %s has receiver %s and %d alert(s).\n", *stack, *receiver, len(alerts))
		return nil
	})
}

func join(s []string) string {
	out := ""
	for i, v := range s {
		if i > 0 {
			out += ", "
		}
		out += v
	}
	return out
}

func alertBody(a alert, receiver string) map[string]any {
	return map[string]any{
		"apiVersion": "rules.alerting.grafana.app/v1beta1", "kind": "AlertRule",
		"metadata": map[string]any{"name": a.Name, "annotations": map[string]any{"grafana.app/folder": folderName}},
		"spec": map[string]any{
			"title":        a.Title,
			"trigger":      map[string]any{"interval": a.Interval},
			"noDataState":  "Ok",
			"execErrState": "Error",
			"expressions": map[string]any{
				"A": map[string]any{
					"datasourceUID": "grafanacloud-logs", "queryType": "instant",
					"relativeTimeRange": map[string]any{"from": "10m", "to": "0s"},
					"model":             map[string]any{"refId": "A", "expr": a.Query, "queryType": "instant"},
				},
				"B": map[string]any{
					"source": true,
					"model": map[string]any{
						"refId": "B", "type": "threshold", "expression": "A",
						"conditions": []any{map[string]any{"evaluator": map[string]any{"type": "gt", "params": []any{0}}}},
					},
				},
			},
			"notificationSettings": map[string]any{
				"type": "SimplifiedRouting", "receiver": receiver, "groupBy": []any{"alertname"},
				"groupWait": "5m", "groupInterval": "5m", "repeatInterval": "5d",
			},
		},
	}
}

// set makes the object, or changes it when it is there (never a PUT); with change false it leaves one that
// is there. A 409 to a POST isn't relied on.
func set(a keymaker.API, kind, name string, change bool, body map[string]any) error {
	path := "/" + url.PathEscape(name)
	err := a.Call("GET", path, "look for "+kind+" "+name, nil, nil)
	var refused *keymaker.RefusedError
	switch {
	case err == nil:
		if !change {
			return nil
		}
		a.Header = map[string]string{"Content-Type": "application/merge-patch+json"}
		err = a.Call("PATCH", path, "change "+kind+" "+name, body, nil)
	case errors.As(err, &refused) && refused.Code == http.StatusNotFound:
		err = a.Call("POST", "", "make "+kind+" "+name, body, nil)
	}
	return err
}
