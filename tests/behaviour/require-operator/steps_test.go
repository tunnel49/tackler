package operator_test

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/specrun"
)

// spec is the require-operator spec, run as this command's behaviour test.
const spec = "../../../openspec/changes/run-require-operator-spec/specs/require-operator/spec.md"

// TestSpec runs every scenario of the require-operator spec through the step definitions below.
func TestSpec(t *testing.T) {
	specrun.Test(t, spec, func() specrun.Steps { return operatorSteps(t) })
}

// operatorSteps are the step definitions of spec require-operator. GIVEN steps describe the next
// check; each WHEN step makes one check, a valid one unless the step says otherwise, against a
// fresh fake GitHub API; THEN steps read what the last check left.
func operatorSteps(t *testing.T) specrun.Steps {
	var (
		next check // what GIVEN steps set for the checks that follow
		res  result
		api  *githubapi.Server
	)
	run := func(c check) error {
		res, api = runCheck(t, c)
		return noProgram()
	}
	stoppedWith := func(s specrun.Step) error {
		msg, err := stopped(res)
		if err != nil {
			return err
		}
		return contains("the message", msg, s.Args...)
	}
	return specrun.Steps{
		// GIVEN
		"{}'s role is {}": func(s specrun.Step) error {
			if s.Args[0] != login {
				return fmt.Errorf("only %s's role can be set, not %s's", login, s.Args[0])
			}
			next.role = s.Args[1]
			return nil
		},
		"GitHub answers the role of {} with status {}": func(s specrun.Step) error {
			if s.Args[0] != login || s.Args[1] != "404" {
				return fmt.Errorf("only %s's role can be answered, with 404", login)
			}
			next.role = "-"
			return nil
		},
		"GitHub answers every request with status {} and the body {}": func(s specrun.Step) error {
			status, err := strconv.Atoi(s.Args[0])
			next.failStatus, next.failBody = status, s.Args[1]
			return err
		},

		// WHEN
		"a valid check is made": func(specrun.Step) error { return run(next) },
		"a valid check is made by {}": func(s specrun.Step) error {
			c := next
			c.actor = &s.Args[0]
			return run(c)
		},
		"a valid check is made without the setting {}": func(s specrun.Step) error {
			c := next
			c.unset = []string{s.Args[0]}
			return run(c)
		},
		"the command is run as {}": func(s specrun.Step) error {
			fields := strings.Fields(s.Args[0])
			if len(fields) == 0 || fields[0] != "require-operator" {
				return fmt.Errorf("%q doesn't run require-operator", s.Args[0])
			}
			c := next
			c.args = fields[1:]
			return run(c)
		},

		// THEN
		"the command exits {}": func(s specrun.Step) error {
			if strconv.Itoa(res.Code) != s.Args[0] {
				return fmt.Errorf("exit code %d, want %s\nstderr:\n%s", res.Code, s.Args[0], res.Stderr)
			}
			return nil
		},
		"stdout names {}, {} and {}": func(s specrun.Step) error {
			return contains("stdout", res.Stdout, s.Args...)
		},
		"stderr has the line {}": func(s specrun.Step) error {
			for _, l := range strings.Split(res.Stderr, "\n") {
				if strings.TrimSpace(l) == s.Args[0] {
					return nil
				}
			}
			return fmt.Errorf("stderr has no line %q:\n%s", s.Args[0], res.Stderr)
		},
		"no request is made to GitHub":                             func(specrun.Step) error { return noRequest(api) },
		"it is stopped with a message that contains {}":            stoppedWith,
		"it is stopped with a message that contains {} and {}":     stoppedWith,
		"it is stopped with a message that contains {}, {} and {}": stoppedWith,
		"GitHub got exactly one request, a read of {}'s permission on {} with the token {}": func(s specrun.Step) error {
			reqs := api.Requests()
			if len(reqs) != 1 {
				return fmt.Errorf("GitHub got %d requests, want exactly 1: %+v", len(reqs), reqs)
			}
			r, path := reqs[0], "/repos/"+s.Args[1]+"/collaborators/"+s.Args[0]+"/permission"
			if r.Method != http.MethodGet || r.Path != path {
				return fmt.Errorf("request %s %s, want GET %s", r.Method, r.Path, path)
			}
			if r.Token != s.Args[2] {
				return fmt.Errorf("the request is made with token %q (Authorization %q), want %q", r.Token, r.Authorization, s.Args[2])
			}
			return nil
		},
		"{} appears nowhere in stdout or stderr": func(s specrun.Step) error {
			for where, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr} {
				if strings.Contains(text, s.Args[0]) {
					return fmt.Errorf("%q appears in %s:\n%s", s.Args[0], where, text)
				}
			}
			return nil
		},
	}
}

// contains says which of parts the text named what is missing.
func contains(what, text string, parts ...string) error {
	var missing []string
	for _, p := range parts {
		if !strings.Contains(text, p) {
			missing = append(missing, strconv.Quote(p))
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%s doesn't contain %s:\n%s", what, strings.Join(missing, ", "), text)
	}
	return nil
}
