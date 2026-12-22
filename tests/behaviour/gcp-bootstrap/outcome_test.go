package gcpbootstrap_test

// How tests see the outcome of a run: "changes nothing" means no recorded call adds, removes,
// sets, creates or deletes anything.

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// changingVerbs are argv words of a call that changes something in Google Cloud.
var changingVerbs = []string{"add-iam-policy-binding", "remove-iam-policy-binding", "set-iam-policy"}

// isChanging reports whether c would change anything in Google Cloud.
func isChanging(c fakecli.Call) bool {
	for _, a := range c.Args {
		if strings.HasPrefix(a, "-") {
			continue
		}
		for _, v := range changingVerbs {
			if a == v {
				return true
			}
		}
		for _, p := range []string{"create", "delete", "undelete"} {
			if strings.HasPrefix(a, p) {
				return true
			}
		}
	}
	return false
}

// changingCalls are the calls of res that change something, in order.
func changingCalls(res inproc.Result) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range res.Calls {
		if isChanging(c) {
			out = append(out, c)
		}
	}
	return out
}

// changesNothing checks that the run made no changing call.
func changesNothing(t *testing.T, res inproc.Result) {
	t.Helper()
	for _, c := range changingCalls(res) {
		t.Errorf("the program made a changing call: %s", c.Line())
	}
}

// output is everything the program printed.
func output(res inproc.Result) string { return res.Stdout + "\n" + res.Stderr }

// exitZero checks a successful run.
func exitZero(t *testing.T, res inproc.Result) {
	t.Helper()
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
}

// exitNonZero checks a stopped run.
func exitNonZero(t *testing.T, res inproc.Result) {
	t.Helper()
	if res.Code == 0 {
		t.Errorf("exit code = 0, want non-zero\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// mentions checks that the program's output names each part.
func mentions(t *testing.T, res inproc.Result, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(output(res), p) {
			t.Errorf("output doesn't name %q\nstdout:\n%s\nstderr:\n%s", p, res.Stdout, res.Stderr)
		}
	}
}
