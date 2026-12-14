// Behaviour tests for the Plan side of change sealed-untaint
// (openspec/changes/sealed-untaint/specs/stage-untaint/spec.md): `stage plan-run` given a stage
// to untaint in (UNTAINT_STAGE) and the objects' addresses (UNTAINT), as design.md (Decision 3)
// names them. They call stage.Main in-process with the in-process fakes, as planrun_test.go does.
package behaviour_test

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// The untaint inputs' settings (design.md, Decision 3).
const (
	untaintStage = "UNTAINT_STAGE"
	untaintList  = "UNTAINT"
)

// comparableCalls are a run's calls as text that doesn't depend on where the run was made: the
// program, its arguments, the directory and the sorted environment, with the run's temporary
// directory replaced and the untaint inputs themselves left out.
func comparableCalls(res inproc.Result) []string {
	root := filepath.Dir(res.Dir)
	var out []string
	for _, c := range res.Calls {
		var env []string
		for _, kv := range c.Env {
			name, _, _ := strings.Cut(kv, "=")
			if name == untaintStage || name == untaintList {
				continue
			}
			env = append(env, strings.ReplaceAll(kv, root, "<run>"))
		}
		sort.Strings(env)
		out = append(out, strings.ReplaceAll(res.Rel(c.Dir)+" "+c.Line()+" "+strings.Join(env, " "), root, "<run>"))
	}
	return out
}

// --- Requirement: Plan takes objects to untaint as optional inputs ---

// Scenario: A run without untaint inputs is as before (the three runs agree)
func TestARunWithoutUntaintInputsIsAsBefore(t *testing.T) {
	base := sealRun(t, planRun{changes: resman.name})
	succeeded(t, base)
	variants := map[string]planRun{
		"both empty":              {env: map[string]string{untaintStage: "", untaintList: ""}},
		"stage none, no address": {env: map[string]string{untaintStage: "none", untaintList: ""}},
	}
	for name, r := range variants {
		t.Run(name, func(t *testing.T) {
			r.changes = resman.name
			res := sealRun(t, r)
			succeeded(t, res)
			if a, b := strings.Join(comparableCalls(base), "\n"), strings.Join(comparableCalls(res), "\n"); a != b {
				t.Errorf("the calls differ from the run without untaint inputs\nwithout:\n%s\nwith:\n%s", a, b)
			}
			if res.Output != base.Output {
				t.Errorf("GITHUB_OUTPUT = %q, want %q (the run without untaint inputs)", res.Output, base.Output)
			}
			if res.Summary != base.Summary {
				t.Errorf("GITHUB_STEP_SUMMARY differs from the run without untaint inputs\nwithout:\n%s\nwith:\n%s", base.Summary, res.Summary)
			}
			want, got := readFiles(t, base.Path(sealed)), readFiles(t, res.Path(sealed))
			if len(want) == 0 || len(got) != len(want) {
				t.Errorf("%s/ holds %d files, want %d (the run without untaint inputs)", sealed, len(got), len(want))
			}
			for f, content := range want {
				if got[f] != content {
					t.Errorf("%s/%s = %q, want %q (the run without untaint inputs)", sealed, f, got[f], content)
				}
			}
		})
	}
}
