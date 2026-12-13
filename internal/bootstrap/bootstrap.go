// Package bootstrap is the logic of the gcp-bootstrap command
// (openspec/specs/bootstrap-program): the one-time bootstrap program, run by hand by an
// organization admin, that leaves the three read-only identities and the plan environment with
// exactly stage 0's minimal access. PLAN=1 previews the changes and makes none.
package bootstrap

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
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

// Usage names the program's three jobs (design.md Decision 1 of bootstrap-runs-stage-0 and of
// cutover-takes-over-main).
const Usage = `usage: gcp-bootstrap [access|cutover]
  (no argument)  set up a new organization: run stage 0's own code, limited to its
                 bootstrap set, and move its state into the state bucket
  access         the access sweep, for an organization set up from main, after
                 stage 0's first Apply
  cutover        take over an organization set up from main: rewrite main's states
                 into the rebuild's layout, changing only the states
Settings come from the environment; PLAN=1 previews (docs/bootstrap.md).`

// Main runs the program in dir (the current directory when empty), with environ as its
// environment, every external program (gcloud and the downloaded tofu) through r, and returns
// its exit code: no argument is the new-organization run, access the access sweep, cutover the
// cut-over, anything else usage.
func Main(r run.Runner, dir string, args, environ []string, stdout, stderr io.Writer) int {
	if dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return stopped(stderr, err)
		}
		dir = wd
	}
	switch {
	case len(args) == 0:
		return newOrgMain(r, dir, environ, stdout, stderr)
	case len(args) == 1 && args[0] == "access":
		return accessMain(r, dir, environ, stdout, stderr)
	case len(args) == 1 && args[0] == "cutover":
		return cutoverMain(r, dir, environ, stdout, stderr)
	}
	fmt.Fprintln(stderr, Usage)
	return 2
}

// accessMain is the access sweep (gcp-bootstrap access).
func accessMain(r run.Runner, dir string, environ []string, stdout, stderr io.Writer) int {
	s, err := SettingsFrom(environ)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if s.Plan {
		fmt.Fprintln(stdout, "PLAN=1: reading only; nothing will be changed.")
	}
	g := newGcloud(r, dir, environ, s.Project)
	w, err := read(g, s)
	if err != nil {
		return stopped(stderr, err)
	}
	changes := w.changes()
	heading := ""
	for _, c := range changes {
		if c.Object.Name() != heading {
			heading = c.Object.Name()
			fmt.Fprintln(stdout, "\n== "+heading)
		}
		fmt.Fprintln(stdout, c.Line())
		if s.Plan {
			continue
		}
		if err := g.make(c); err != nil {
			return stopped(stderr, err)
		}
	}
	fmt.Fprintln(stdout, "\n"+Ending(len(changes), s.Plan))
	return 0
}

// IsNotFound reports whether gcloud's error output says the object doesn't exist (main's test).
func IsNotFound(stderr string) bool {
	s := strings.ToLower(stderr)
	return strings.Contains(s, "not_found") || strings.Contains(s, "not found")
}

// stopped reports why the run stopped (main's words) and gives the exit code.
func stopped(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "Stopped:", err)
	fmt.Fprintln(stderr, "Fix the cause and run it again; it picks up from what exists.")
	return 1
}

// Ending is the run's last line (main's words, design.md Decision 6).
func Ending(changes int, preview bool) string {
	switch {
	case changes == 0:
		return "No changes: everything already matches."
	case preview:
		return fmt.Sprintf("%d changes to make. Run it again without PLAN=1 to make them.", changes)
	}
	return fmt.Sprintf("%d changes made.", changes)
}
