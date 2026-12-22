// Stage 2's Plan and Apply scenarios with the real tofu/2-workloads/ laid over the run's stage
// directory: the command gives each token the stage declares, none at Plan and a credential at
// Apply.
package behaviour_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// realStage is every file of tofu/<stage>/ in this repository (.terraform/ left out), keyed by
// its path from the repository, to lay over a run's stage directory. What it imports is left out,
// the import blocks and imports/: they adopt the live organization's objects, which a run's
// scripted state and schema don't hold (the stage tests' withoutLiveImports does the same). Its
// state-place.json is left out too: a run's scripted state is where a stage that names no place
// keeps it (a named place and a move have their own tests, move_test.go).
func realStage(t *testing.T, stage string) map[string]string {
	t.Helper()
	root, err := fakecli.ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	dir := filepath.Join(root, "tofu", stage)
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".terraform" || d.Name() == "imports" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "state-place.json" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		files[filepath.ToSlash(rel)] = liveImport.ReplaceAllString(string(data), "")
		return nil
	})
	if err != nil {
		t.Fatalf("read tofu/%s/: %v", stage, err)
	}
	return files
}

// liveImport is one import block of a stage's maintenance.tf.
var liveImport = regexp.MustCompile(`(?ms)^import \{$.*?^\}\n?`)

var tokenVariable = regexp.MustCompile(`(?m)^variable\s+"(token_[a-z0-9_]+)"`)

// declaredTokens are the TF_VAR_ inputs of the tokens the stage's own .tf files declare.
func declaredTokens(t *testing.T, files map[string]string, stage string) []string {
	t.Helper()
	var inputs []string
	for path, text := range files {
		if filepath.ToSlash(filepath.Dir(path)) != "tofu/"+stage || !strings.HasSuffix(path, ".tf") {
			continue
		}
		for _, m := range tokenVariable.FindAllStringSubmatch(text, -1) {
			inputs = append(inputs, "TF_VAR_"+m[1])
		}
	}
	if len(inputs) == 0 {
		t.Fatalf("tofu/%s/ declares no token", stage)
	}
	return inputs
}

// Scenario: The token placeholders are set
// (with the real tofu/2-workloads/: every token it declares gets none.)
func TestTheTokenPlaceholdersAreSetForTheRealStage2(t *testing.T) {
	files := realStage(t, wlStage)
	res := startRO(t, run{
		args:  []string{"plan", wlStage},
		dirs:  []string{wlDir},
		env:   map[string]string{"GITHUB_REPOSITORY_OWNER": owner, "BILLING_ACCOUNT": "0A0A0A-1B1B1B-2C2C2C", "SEED_PROJECT_NUMBER": "123456789012", "SIGNIN_IMAGE": digestA},
		files: files,
	})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	tokens := declaredTokens(t, files, wlStage)
	for _, c := range tofuCalls(t, res) {
		placeholdersSet(t, c)
		for _, in := range tokens {
			if got := c.Lookup(in); len(got) != 1 || got[0] != "none" {
				t.Errorf("%s: %s, declared by tofu/%s/, = %q, want only \"none\"", c.Line(), in, wlStage, got)
			}
		}
	}
}

// Scenario: Changed modules are applied with write access
// (with the real tofu/2-workloads/: every token it declares reaches its input, for the new plan
// and the apply.)
func TestStage2sCredentialsReachTheRealStage2(t *testing.T) {
	files := realStage(t, wlStage)
	tokens := declaredTokens(t, files, wlStage)
	p := planOf(labelsBug())
	res := startStage2(t, stage2{
		approved: p, fresh: p, files: files,
		env: map[string]string{"BILLING_ACCOUNT": "0A0A0A-1B1B1B-2C2C2C", "SEED_PROJECT_NUMBER": "123456789012", "SIGNIN_IMAGE": digestA},
	})
	wantStage2Applied(t, res)
	plan := onlyCall(t, res, "tofu", "plan")
	apply := onlyCall(t, res, "tofu", "apply")
	for _, call := range []fakecli.Call{plan, apply} {
		for _, in := range tokens {
			if got := call.Lookup(in); len(got) != 1 || got[0] == "" || got[0] == "none" {
				t.Errorf("%s: %s, declared by tofu/%s/, = %q, want one credential", call.Line(), in, wlStage, got)
			}
		}
	}
}
