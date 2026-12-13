package operator

import (
	"fmt"
	"github.com/tunnel49/tackler/internal/annotate"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const usage = "usage: require-operator"

var (
	// loginForm is a GitHub user's login; a bot's name ("github-actions[bot]") isn't one.
	loginForm = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)
	repoForm  = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
)

// Main runs the command require-operator with its arguments and environment and returns the
// exit code: 0 only when the person who started the run is an Admin or Maintainer of the
// repository.
func Main(args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	get := lookup(env)
	login, repo, api, token := get("GITHUB_TRIGGERING_ACTOR"), get("GITHUB_REPOSITORY"), get("GITHUB_API_URL"), get("GITHUB_TOKEN")
	if problems := settings(login, repo, api, token); len(problems) > 0 {
		return stop(stderr, strings.Join(problems, "; "))
	}
	role, who := "none", strconv.Quote(login)
	if loginForm.MatchString(login) {
		who = login
		var err error
		if role, err = (Client{APIURL: api, Token: token}).Role(repo, login); err != nil {
			return stop(stderr, err.Error())
		}
	}
	if role != "admin" && role != "maintain" {
		return stop(stderr, fmt.Sprintf("%s is not an operator of %s (role: %s; needs admin or maintain). Stopping before anything else runs.", who, repo, role))
	}
	fmt.Fprintf(stdout, "%s is an operator of %s (role %s)\n", login, repo, role)
	return 0
}

// settings lists every setting that is missing or malformed.
func settings(login, repo, api, token string) []string {
	var missing, problems []string
	for _, s := range []struct{ name, value string }{
		{"GITHUB_TRIGGERING_ACTOR", login}, {"GITHUB_REPOSITORY", repo}, {"GITHUB_API_URL", api}, {"GITHUB_TOKEN", token},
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
