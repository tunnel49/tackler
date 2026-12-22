// Package planrequeue is the logic of the requeue-plans command (openspec/specs/requeue-plans):
// it re-runs the Setup · Plan runs of main that arrived after the Apply run started and have finished
// (cancelled by the Apply, or run before it took the group), so that they run after the Apply.
package planrequeue

import (
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"

	"github.com/tunnel49/tackler/internal/annotate"
)

const usage = "usage: requeue-plans"

var (
	repoForm  = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	runIDForm = regexp.MustCompile(`^[1-9][0-9]*$`)
)

// Main runs the command requeue-plans with its arguments and environment and returns the exit
// code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	get := lookup(env)
	repo, api, token, runID := get("GITHUB_REPOSITORY"), get("GITHUB_API_URL"), get("GITHUB_TOKEN"), get("GITHUB_RUN_ID")
	if problems := settings(repo, api, token, runID); len(problems) > 0 {
		return stop(stderr, strings.Join(problems, "; "))
	}
	c := newClient(api, repo, token)
	start, err := c.started(runID)
	if err != nil {
		return stop(stderr, err.Error())
	}
	runs, err := c.finishedPlans()
	if err != nil {
		return stop(stderr, err.Error())
	}
	found := false
	for _, r := range runs {
		if r.CreatedAt.Before(start) {
			continue
		}
		found = true
		if err := c.rerun(r.ID); err != nil {
			return stop(stderr, err.Error())
		}
		fmt.Fprintf(stdout, "Re-ran Setup · Plan run %d, which arrived after this Apply started; it runs after this Apply\n", r.ID)
	}
	if !found {
		fmt.Fprintln(stdout, "No Setup · Plan run to re-run")
	}
	return 0
}

// settings names every setting that is missing or malformed.
func settings(repo, api, token, runID string) []string {
	var missing, problems []string
	for _, s := range []struct{ name, value string }{
		{"GITHUB_REPOSITORY", repo}, {"GITHUB_API_URL", api}, {"GITHUB_TOKEN", token}, {"GITHUB_RUN_ID", runID},
	} {
		if s.value == "" {
			missing = append(missing, s.name)
		}
	}
	if len(missing) > 0 {
		problems = append(problems, "missing settings: "+strings.Join(missing, ", "))
	}
	if repo != "" && !repoForm.MatchString(repo) {
		problems = append(problems, fmt.Sprintf("GITHUB_REPOSITORY is not <owner>/<name>: %q", repo))
	}
	if u, err := url.Parse(api); api != "" && (err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "") {
		problems = append(problems, fmt.Sprintf("GITHUB_API_URL is not an http or https URL: %q", api))
	}
	if runID != "" && !runIDForm.MatchString(runID) {
		problems = append(problems, fmt.Sprintf("GITHUB_RUN_ID is not a run ID: %q", runID))
	}
	return problems
}

// lookup returns the value of a variable in env, the last one winning as in exec.
func lookup(env []string) func(string) string {
	m := map[string]string{}
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		m[k] = v
	}
	return func(k string) string { return m[k] }
}

// stop reports why the run stops and returns exit code 1.
func stop(stderr io.Writer, msg string) int {
	annotate.Error(stderr, msg)
	return 1
}
