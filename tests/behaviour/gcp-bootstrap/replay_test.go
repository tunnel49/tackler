package gcpbootstrap_test

// How tests see the outcome of a run (bootstrap-minimal-access's design.md, Decision 7):
// "afterwards X holds Y" is read by replaying the recorded add- and remove-iam-policy-binding
// calls on the fixture's policies; "changes nothing" means no recorded call adds, removes, sets,
// creates or deletes anything.

import (
	"fmt"
	"path"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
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
func changingCalls(res clitest.Result) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range res.Calls {
		if isChanging(c) {
			out = append(out, c)
		}
	}
	return out
}

// changesNothing checks that the run made no changing call.
func changesNothing(t *testing.T, res clitest.Result) {
	t.Helper()
	for _, c := range changingCalls(res) {
		t.Errorf("the program made a changing call: %s", c.Line())
	}
}

// noUnscripted checks that every call the program made was one the test scripted.
func noUnscripted(t *testing.T, res clitest.Result) {
	t.Helper()
	for _, c := range res.Calls {
		if c.Unscripted {
			t.Errorf("unscripted call (no answer for it in the fixture): %s", c.Line())
		}
	}
}

// groupKinds are the gcloud groups the program reads and changes (bootstrap-minimal-access's
// design.md Decision 3, and the folder of bootstrap-cleans-all-read-only's Decision 2), with
// the kind their objects have in the fixture and the output.
var groupKinds = []struct {
	group []string
	kind  string
}{
	{[]string{"projects"}, "project"},
	{[]string{"organizations"}, "organization"},
	{[]string{"billing", "accounts"}, "billing account"},
	{[]string{"resource-manager", "folders"}, "folder"},
	{[]string{"kms", "keyrings"}, "key ring"},
	{[]string{"kms", "keys"}, "key"},
	{[]string{"storage", "buckets"}, "bucket"},
	{[]string{"secrets"}, "secret"},
	{[]string{"iam", "service-accounts"}, "service account"},
}

// change is one recorded add or remove of a binding.
type change struct {
	add bool
	obj string
	g   grant
}

// flag is the value of --name in args (--name=value or --name value); ok is false without one.
func flag(args []string, name string) (string, bool) {
	for i, a := range args {
		if v, ok := strings.CutPrefix(a, "--"+name+"="); ok {
			return v, true
		}
		if a == "--"+name && i+1 < len(args) {
			return args[i+1], true
		}
	}
	return "", false
}

// parseChange reads a recorded add- or remove-iam-policy-binding call.
func parseChange(c fakecli.Call) (change, error) {
	verb := -1
	for i, a := range c.Args {
		if a == "add-iam-policy-binding" || a == "remove-iam-policy-binding" {
			verb = i
			break
		}
	}
	if verb < 0 || verb+1 >= len(c.Args) {
		return change{}, fmt.Errorf("not a binding change the tests can replay: %s", c.Line())
	}
	kind := ""
	for _, gk := range groupKinds {
		if strings.Join(gk.group, " ") == strings.Join(c.Args[:verb], " ") {
			kind = gk.kind
		}
	}
	if kind == "" {
		return change{}, fmt.Errorf("a binding change of a kind of object the program doesn't manage: %s", c.Line())
	}
	id := c.Args[verb+1]
	switch kind {
	case "key", "key ring", "secret":
		id = path.Base(id)
	case "bucket":
		id = "gs://" + strings.TrimPrefix(id, "gs://")
	}
	ch := change{add: c.Args[verb] == "add-iam-policy-binding", obj: kind + " " + id}
	member, ok := flag(c.Args, "member")
	if !ok {
		return change{}, fmt.Errorf("no --member: %s", c.Line())
	}
	role, ok := flag(c.Args, "role")
	if !ok {
		return change{}, fmt.Errorf("no --role: %s", c.Line())
	}
	ch.g = grant{role: role, member: member}
	if _, ok := flag(c.Args, "condition-from-file"); ok {
		// The program removes the file after the run; no fixture holds a condition with a
		// comma, so no call should need it.
		return change{}, fmt.Errorf("can't replay --condition-from-file (no fixture condition holds a comma): %s", c.Line())
	}
	if cond, ok := flag(c.Args, "condition"); ok && cond != "None" {
		for _, part := range strings.Split(cond, ",") {
			k, v, _ := strings.Cut(part, "=")
			switch k {
			case "title":
				ch.g.title = v
			case "expression":
				ch.g.expr = v
			default:
				return change{}, fmt.Errorf("condition part %q not understood: %s", part, c.Line())
			}
		}
	}
	return ch, nil
}

// after replays res's recorded binding changes on before and gives the organization a run
// leaves. A change of an object the fixture doesn't hold, or a removal of a grant that isn't
// there, is an error.
func after(t *testing.T, before org, res clitest.Result) org {
	t.Helper()
	o := before.clone()
	for _, c := range changingCalls(res) {
		if c.Unscripted {
			continue
		}
		ch, err := parseChange(c)
		if err != nil {
			t.Error(err)
			continue
		}
		if _, ok := o[ch.obj]; !ok {
			t.Errorf("changed %s, which the fixture doesn't hold: %s", ch.obj, c.Line())
			continue
		}
		if ch.add {
			if !o.holds(ch.obj, ch.g) {
				o[ch.obj] = append(o[ch.obj], ch.g)
			}
			continue
		}
		if !o.holds(ch.obj, ch.g) {
			t.Errorf("removed a grant that isn't there (%s on %s): %s", ch.g, ch.obj, c.Line())
			continue
		}
		o = o.without(ch.obj, ch.g)
	}
	return o
}

// output is everything the program printed.
func output(res clitest.Result) string { return res.Stdout + "\n" + res.Stderr }

// changeLines are the lines the program printed for changes ("  + …" and "  - …"), in order.
func changeLines(res clitest.Result) []string {
	var out []string
	for _, l := range strings.Split(output(res), "\n") {
		if strings.HasPrefix(l, "  + ") || strings.HasPrefix(l, "  - ") {
			out = append(out, l)
		}
	}
	return out
}

// lineFor reports whether line is the change line of g on obj (design.md, Decision 6):
// "  ± <role> on <kind> <id>: <member>", with " (<title>)" for a conditional binding. The id is
// matched loosely (short name or full resource name).
func lineFor(line string, add bool, obj string, g grant) bool {
	sign := "  - "
	if add {
		sign = "  + "
	}
	kind, id := splitObj(obj)
	rest, ok := strings.CutPrefix(line, sign+g.role+" on "+kind+" ")
	if !ok || (kind == "key" && strings.HasPrefix(rest, "ring ")) {
		return false
	}
	head, tail, ok := strings.Cut(rest, ": ")
	if !ok || !strings.Contains(head, id) {
		return false
	}
	want := g.member
	if g.title != "" {
		want += " (" + g.title + ")"
	}
	return tail == want
}

// splitObj splits "<kind> <id>" at the last space (kinds have spaces, ids don't).
func splitObj(obj string) (kind, id string) {
	i := strings.LastIndex(obj, " ")
	return obj[:i], obj[i+1:]
}

// wantChangeLines checks that the printed change lines are exactly one per wanted change.
func wantChangeLines(t *testing.T, res clitest.Result, want []change) {
	t.Helper()
	lines := changeLines(res)
	used := make([]bool, len(lines))
	for _, w := range want {
		found := false
		for i, l := range lines {
			if !used[i] && lineFor(l, w.add, w.obj, w.g) {
				used[i], found = true, true
				break
			}
		}
		if !found {
			sign := "-"
			if w.add {
				sign = "+"
			}
			t.Errorf("no change line for %s %s on %s", sign, w.g, w.obj)
		}
	}
	for i, l := range lines {
		if !used[i] {
			t.Errorf("unexpected change line: %q", l)
		}
	}
	if t.Failed() {
		t.Logf("output:\n%s", output(res))
	}
}

// removalsOf are the changes that take away every grant in extras.
func removalsOf(extras ...map[string][]grant) []change {
	var out []change
	for _, e := range extras {
		for obj, gs := range e {
			for _, g := range gs {
				out = append(out, change{obj: obj, g: g})
			}
		}
	}
	return out
}

// exitZero checks a successful run.
func exitZero(t *testing.T, res clitest.Result) {
	t.Helper()
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
}

// exitNonZero checks a stopped run.
func exitNonZero(t *testing.T, res clitest.Result) {
	t.Helper()
	if res.Code == 0 {
		t.Errorf("exit code = 0, want non-zero\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// mentions checks that the program's output names each part.
func mentions(t *testing.T, res clitest.Result, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(output(res), p) {
			t.Errorf("output doesn't name %q\nstdout:\n%s\nstderr:\n%s", p, res.Stdout, res.Stderr)
		}
	}
}

// lastLine is the last non-empty line of stdout (or of stderr when stdout has none).
func lastLine(res clitest.Result) string {
	for _, s := range []string{res.Stdout, res.Stderr} {
		lines := strings.Split(strings.TrimSpace(s), "\n")
		if l := strings.TrimSpace(lines[len(lines)-1]); l != "" {
			return l
		}
	}
	return ""
}

// sameExcept checks that every grant of a member other than the managed ones is as it was.
func sameExcept(t *testing.T, before, afterwards org, managed ...string) {
	t.Helper()
	skip := map[string]bool{}
	for _, m := range managed {
		skip[m] = true
	}
	for obj := range before {
		for _, g := range before[obj] {
			if !skip[g.member] && !afterwards.holds(obj, g) {
				t.Errorf("%s lost %s", obj, g)
			}
		}
		for _, g := range afterwards[obj] {
			if !skip[g.member] && !before.holds(obj, g) {
				t.Errorf("%s gained %s", obj, g)
			}
		}
	}
}
