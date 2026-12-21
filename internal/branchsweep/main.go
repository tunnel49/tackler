// Package branchsweep is the logic of the sweep-branches command (openspec/specs/branch-sweep):
// it deletes the branches of merged pull requests and lists every other branch with why it was
// kept.
package branchsweep

import (
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"

	"github.com/tunnel49/tackler/internal/annotate"
	"github.com/tunnel49/tackler/internal/runpage"
)

const usage = "usage: sweep-branches"

var repoForm = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// Main runs the command sweep-branches with its arguments and environment and returns the exit
// code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	get := lookup(env)
	repo, api, token, summary := get("GITHUB_REPOSITORY"), get("GITHUB_API_URL"), get("GITHUB_TOKEN"), get("GITHUB_STEP_SUMMARY")
	if problems := settings(repo, api, token, summary); len(problems) > 0 {
		return stop(stderr, strings.Join(problems, "; "))
	}
	c := newClient(api, repo, token)
	branches, err := c.branches()
	if err != nil {
		return stop(stderr, err.Error())
	}
	pulls, err := c.pulls()
	if err != nil {
		return stop(stderr, err.Error())
	}
	remove, keep := decide(repo, branches, pulls)
	// A delete GitHub refuses doesn't stop the others (design.md Decision 4).
	var removed, failed []verdict
	var refusals []error
	for _, v := range remove {
		if err := c.remove(v.branch); err != nil {
			v.why = "GitHub refused to delete it"
			failed, refusals = append(failed, v), append(refusals, err)
			continue
		}
		removed = append(removed, v)
	}
	for _, err := range refusals {
		annotate.Error(stderr, err.Error())
	}
	if err := runpage.Append(summary, stdout, page(removed, append(failed, keep...))); err != nil {
		return stop(stderr, "can't write the run page: "+err.Error())
	}
	if len(refusals) > 0 {
		return 1
	}
	return 0
}

// page is the run page's section: each branch deleted, with its pull request, and each kept,
// with why.
func page(removed, kept []verdict) string {
	var b strings.Builder
	b.WriteString("## Branches swept\n\n")
	if len(removed) == 0 {
		b.WriteString("No branch was deleted.\n\n")
	}
	if len(removed)+len(kept) == 0 {
		return b.String()
	}
	b.WriteString("| Branch | Result |\n|---|---|\n")
	for _, v := range removed {
		fmt.Fprintf(&b, "| %s | deleted (merged in #%d) |\n", cell(v.branch), v.pull)
	}
	for _, v := range kept {
		if v.pull != 0 {
			fmt.Fprintf(&b, "| %s | not deleted (merged in #%d): %s |\n", cell(v.branch), v.pull, v.why)
			continue
		}
		fmt.Fprintf(&b, "| %s | kept: %s |\n", cell(v.branch), v.why)
	}
	return b.String() + "\n"
}

// cell is a branch name as a table cell: a code span, its pipes escaped for the table.
func cell(name string) string {
	return strings.ReplaceAll(annotate.Span(name), "|", `\|`)
}

// settings lists every setting that is missing or malformed.
func settings(repo, api, token, summary string) []string {
	var missing, problems []string
	for _, s := range []struct{ name, value string }{
		{"GITHUB_REPOSITORY", repo}, {"GITHUB_API_URL", api}, {"GITHUB_TOKEN", token},
		{"GITHUB_STEP_SUMMARY", summary},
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
