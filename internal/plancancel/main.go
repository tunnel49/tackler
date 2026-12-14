// Package plancancel is the logic of the cancel-plans command (openspec/specs/cancel-plans): it
// cancels the repository's Setup · Plan runs that haven't finished, so that Apply doesn't wait
// for them.
package plancancel

import (
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"

	"github.com/tunnel49/tackler/internal/annotate"
)

const usage = "usage: cancel-plans"

var repoForm = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// Main runs the command cancel-plans with its arguments and environment and returns the exit
// code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	get := lookup(env)
	repo, api, token := get("GITHUB_REPOSITORY"), get("GITHUB_API_URL"), get("GITHUB_TOKEN")
	if problems := settings(repo, api, token); len(problems) > 0 {
		return stop(stderr, strings.Join(problems, "; "))
	}
	c := newClient(api, repo, token)
	any := false
	for _, status := range unfinished {
		runs, err := c.planRuns(status)
		if err != nil {
			return stop(stderr, err.Error())
		}
		for _, r := range runs {
			if err := c.cancel(r.ID); err != nil {
				return stop(stderr, err.Error())
			}
			fmt.Fprintf(stdout, "Cancelled Setup · Plan run %d (%s)\n", r.ID, r.Status)
			any = true
		}
	}
	if !any {
		fmt.Fprintln(stdout, "No Setup · Plan run to cancel")
	}
	return 0
}

// settings lists every setting that is missing or malformed.
func settings(repo, api, token string) []string {
	var missing, problems []string
	for _, s := range []struct{ name, value string }{
		{"GITHUB_REPOSITORY", repo}, {"GITHUB_API_URL", api}, {"GITHUB_TOKEN", token},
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
