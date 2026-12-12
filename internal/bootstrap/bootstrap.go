// Package bootstrap is the logic of the gcp-bootstrap command
// (openspec/specs/bootstrap-program): the one-time bootstrap program, run by hand by an
// organization admin, that leaves tackler-bootstrap-ro and the plan environment with exactly
// stage 0's minimal access. PLAN=1 previews the changes and makes none.
package bootstrap

import (
	"fmt"
	"io"
	"strings"
)

// Settings are the program's settings, read from the environment (design.md Decision 2).
type Settings struct {
	Project, Org, Billing, Repo string
	Plan                        bool
}

// SettingsFrom reads the settings from environ (KEY=value entries). A missing required setting
// is an error naming each one, in main's form.
func SettingsFrom(environ []string) (Settings, error) {
	get := func(name string) string {
		for _, kv := range environ {
			if k, v, ok := strings.Cut(kv, "="); ok && k == name {
				return v
			}
		}
		return ""
	}
	s := Settings{Project: get("PROJECT"), Org: get("ORG"), Billing: get("BILLING"), Repo: get("REPO"), Plan: get("PLAN") == "1"}
	var missing []string
	if s.Project == "" {
		missing = append(missing, "PROJECT (the seed project ID)")
	}
	if s.Org == "" {
		missing = append(missing, "ORG (the organization ID)")
	}
	if s.Billing == "" {
		missing = append(missing, "BILLING (the billing account ID)")
	}
	if len(missing) > 0 {
		return s, fmt.Errorf("set first: %s; docs/bootstrap.md reads them with gcloud", strings.Join(missing, ", "))
	}
	if s.Repo == "" {
		s.Repo = "tunnel49/tackler"
	}
	return s, nil
}

// Main runs the program with environ as its environment and returns its exit code.
func Main(args, environ []string, stdout, stderr io.Writer) int {
	_, err := SettingsFrom(environ)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}
