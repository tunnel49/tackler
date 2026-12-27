// Package codeownerscheck is the logic of the check-code-owners command
// (openspec/specs/code-owners-check): it compares the code owners file of every branch the
// organization's ruleset covers with the default branch's, and keeps one issue with what it finds.
package codeownerscheck

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/tunnel49/tackler/internal/annotate"
	"github.com/tunnel49/tackler/internal/runpage"
)

const usage = "usage: check-code-owners"

// Title is the issue's title; author who opens it (the job's own token).
const (
	title  = "Code owners: copies to check"
	author = "github-actions[bot]"
)

// rulesetID is the organization's ruleset protected-branches.
const rulesetID = 30116132

// reposFile is the list of repositories, in the working directory.
const reposFile = "config/github/repos.yaml"

// owners are where GitHub looks for the code owners file, in its order.
var owners = []string{".github/CODEOWNERS", "CODEOWNERS", "docs/CODEOWNERS"}

// settings are the settings the command needs, in the order a stop names them.
var settings = []string{"GITHUB_REPOSITORY", "GITHUB_API_URL", "GITHUB_TOKEN", "GITHUB_SERVER_URL", "GITHUB_RUN_ID", "GITHUB_REF", "GITHUB_STEP_SUMMARY"}

// Main runs the command check-code-owners in dir with its arguments and environment and returns
// the exit code.
func Main(dir string, args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	get := lookup(env)
	var missing []string
	for _, s := range settings {
		if get(s) == "" {
			missing = append(missing, s)
		}
	}
	if len(missing) > 0 {
		return stop(stderr, "missing settings: "+strings.Join(missing, ", "))
	}
	if get("GITHUB_REF") != "refs/heads/main" {
		fmt.Fprintln(stdout, "The run is of another branch, which may list other repositories: the code owners issue is left as it is.")
		return 0
	}
	names, err := readRepos(filepath.Join(dir, reposFile))
	if err != nil {
		return stop(stderr, err.Error())
	}
	self := get("GITHUB_REPOSITORY")
	owner, _, _ := strings.Cut(self, "/")
	server := strings.TrimSuffix(get("GITHUB_SERVER_URL"), "/")
	c := newClient(get("GITHUB_API_URL"), get("GITHUB_TOKEN"))
	if err := c.get("/repos/"+self+"/rulesets/"+strconv.Itoa(rulesetID), nil); err != nil {
		return stop(stderr, "can't read the ruleset "+strconv.Itoa(rulesetID)+": "+err.Error())
	}
	ch := checker{c: c, server: server}
	for _, name := range names {
		ch.repo(owner, name)
	}
	if ch.unread == 0 && ch.covered == 0 {
		return stop(stderr, "the ruleset "+strconv.Itoa(rulesetID)+" holds for no branch of any repository listed in "+reposFile+", so the check would find nothing")
	}
	found, err := c.find(self)
	if err != nil {
		return stop(stderr, err.Error())
	}
	summary := get("GITHUB_STEP_SUMMARY")
	if len(ch.lines) == 0 {
		if found == nil {
			return 0
		}
		if err := c.call(http.MethodPatch, "/repos/"+self+"/issues/"+strconv.Itoa(found.Number),
			map[string]any{"state": "closed", "state_reason": "completed"}, http.StatusOK, nil); err != nil {
			return stop(stderr, "can't close the code owners issue "+found.HTMLURL+": "+err.Error())
		}
		return report(summary, stdout, stderr, "Every code owners copy is in order: closed the issue "+found.HTMLURL)
	}
	run := server + "/" + self + "/actions/runs/" + get("GITHUB_RUN_ID")
	text := body(ch.lines, run)
	if found != nil {
		if err := c.call(http.MethodPatch, "/repos/"+self+"/issues/"+strconv.Itoa(found.Number),
			map[string]any{"body": text}, http.StatusOK, nil); err != nil {
			return stop(stderr, "can't update the code owners issue "+found.HTMLURL+": "+err.Error())
		}
		return report(summary, stdout, stderr, "Updated the code owners issue: "+found.HTMLURL)
	}
	var opened issue
	if err := c.call(http.MethodPost, "/repos/"+self+"/issues", map[string]any{"title": title, "body": text}, http.StatusCreated, &opened); err != nil {
		return stop(stderr, "can't open the code owners issue: "+err.Error())
	}
	return report(summary, stdout, stderr, "Opened the code owners issue: "+opened.HTMLURL)
}

// body is the issue's text: a line per copy to look at, and the run it comes from.
func body(lines []string, run string) string {
	var b strings.Builder
	b.WriteString("GitHub reads the code owners file of the branch a pull request goes to. These branches, covered by the ruleset `protected-branches`, have a copy that is missing or differs from the default branch's, or couldn't be checked:\n\n")
	for _, l := range lines {
		b.WriteString("- " + l + "\n")
	}
	fmt.Fprintf(&b, "\nFrom run %s. Each run replaces this text, and the issue is closed when everything is in order.\n", run)
	return b.String()
}

// report says what was done on stdout and in the run page's section (and its log copy, on stderr).
func report(summary string, stdout, stderr io.Writer, what string) int {
	fmt.Fprintln(stdout, what)
	if err := runpage.Append(summary, stderr, "## Code owners\n\n"+what+"\n"); err != nil {
		return stop(stderr, "can't write GITHUB_STEP_SUMMARY: "+err.Error())
	}
	return 0
}

var repoKey = regexp.MustCompile(`^([A-Za-z0-9._-]+):(\s.*)?$`)

// readRepos is the names of the repositories config/github/repos.yaml lists: its keys without
// indentation. Any other line without indentation, unless blank or a comment, is an error.
func readRepos(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("can't read " + reposFile + ": it is missing")
		}
		return nil, errors.New("can't read " + reposFile + ": " + err.Error())
	}
	var names []string
	seen := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") || line[0] == ' ' || line[0] == '\t' {
			continue
		}
		m := repoKey.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("%s has a line without indentation that is not a repository's key, a comment or blank, so a repository might be left out: %q", reposFile, line)
		}
		if !seen[m[1]] {
			seen[m[1]] = true
			names = append(names, m[1])
		}
	}
	if len(names) == 0 {
		return nil, errors.New(reposFile + " lists no repository")
	}
	return names, nil
}

// checker holds what a run found.
type checker struct {
	c       client
	server  string
	lines   []string
	covered int // branches the ruleset holds for
	unread  int // branches and repositories that couldn't be read
}

type branchInfo struct {
	Name   string `json:"name"`
	Commit struct {
		SHA string `json:"sha"`
	} `json:"commit"`
}

// repo checks one repository.
func (ch *checker) repo(owner, name string) {
	full := owner + "/" + name
	link := ch.server + "/" + full
	whole := func(err error) {
		ch.unread++
		ch.lines = append(ch.lines, fmt.Sprintf("`%s` not checked: %s (%s)", name, span(err), link))
	}
	var info struct {
		DefaultBranch string `json:"default_branch"`
	}
	if err := ch.c.get("/repos/"+full, &info); err != nil {
		whole(err)
		return
	}
	branches, err := pages[branchInfo](ch.c, "/repos/"+full+"/branches?protected=true")
	if err != nil {
		whole(err)
		return
	}
	defSHA := info.DefaultBranch
	var covered []branchInfo
	for _, b := range branches {
		if b.Name == info.DefaultBranch {
			defSHA = b.Commit.SHA
		}
		rules, err := pages[struct {
			RulesetID int64 `json:"ruleset_id"`
		}](ch.c, "/repos/"+full+"/rules/branches/"+url.PathEscape(b.Name))
		if err != nil {
			ch.unread++
			ch.lines = append(ch.lines, fmt.Sprintf("`%s` `%s` not checked: %s (%s)", name, b.Name, span(err), tree(link, b.Name)))
			continue
		}
		for _, r := range rules {
			if r.RulesetID == rulesetID {
				covered = append(covered, b)
				ch.covered++
				break
			}
		}
	}
	if len(covered) == 0 {
		return
	}
	def, _, err := ch.file(full, defSHA)
	if err != nil {
		whole(err)
		return
	}
	for _, b := range covered {
		sha, path, err := ch.file(full, b.Commit.SHA)
		switch {
		case err != nil:
			ch.unread++
			ch.lines = append(ch.lines, fmt.Sprintf("`%s` `%s` not checked: %s (%s)", name, b.Name, span(err), tree(link, b.Name)))
		case path == "":
			ch.lines = append(ch.lines, fmt.Sprintf("`%s` `%s` missing (%s)", name, b.Name, tree(link, b.Name)))
		case def != "" && sha != def:
			ch.lines = append(ch.lines, fmt.Sprintf("`%s` `%s` differs (%s)", name, b.Name, link+"/blob/"+escape(b.Name)+"/"+path))
		}
	}
}

// file is the sha of the code owners file at ref, the first that exists, and its path; an empty
// path when none exists.
func (ch *checker) file(full, ref string) (string, string, error) {
	for _, p := range owners {
		var f struct {
			SHA string `json:"sha"`
		}
		err := ch.c.get("/repos/"+full+"/contents/"+p+"?ref="+url.QueryEscape(ref), &f)
		var ae answerError
		if errors.As(err, &ae) && ae.status == http.StatusNotFound {
			continue
		}
		if err != nil {
			return "", "", err
		}
		return f.SHA, p, nil
	}
	return "", "", nil
}

// tree is the link to a branch of the repository at link.
func tree(link, branch string) string { return link + "/tree/" + escape(branch) }

// escape escapes a branch name for a path, keeping its slashes.
func escape(name string) string {
	parts := strings.Split(name, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

// span is err's message as a Markdown code span on one line.
func span(err error) string {
	m := strings.NewReplacer("`", "'", "\r", " ", "\n", " ").Replace(err.Error())
	return "`" + m + "`"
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

// stop reports why the command stops and returns exit code 1.
func stop(stderr io.Writer, msg string) int {
	annotate.Error(stderr, msg)
	return 1
}
