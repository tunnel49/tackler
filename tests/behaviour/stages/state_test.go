// Text checks of how every stage keeps its state (tasks.md 1.14 of stage-1-unit-folders): the
// stage command gives OpenTofu the bucket and prefix (-backend-config) and the key and method
// (TF_ENCRYPTION), but only a stage whose code declares a `backend "gcs"` and enforces
// encryption keeps its state in the bucket, encrypted. Without them `tofu init -backend-config=…`
// falls back to a local, unencrypted state.
package stages_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Scenario: Only the stage's own state is read
// (its "with its backend in bucket example-state under prefix 2-project-factory": the stage command's
// tests run a stand-in tofu, so the code's own part is read here, for every stage under tofu/;
// the `encryption` block is what "Encryption uses the stage's key and is enforced" needs from the
// code: state and plan enforced, key and method only from TF_ENCRYPTION.)
func TestOnlyTheStagesOwnStateIsReadEveryStageKeepsItsStateInTheBucket(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir(filepath.Join(root, "tofu"))
	if err != nil {
		t.Fatal(err)
	}
	read := map[string]bool{}
	for _, e := range entries {
		if !e.IsDir() || !stageDirRE.MatchString(e.Name()) {
			continue
		}
		stage := e.Name()
		read[stage] = true
		t.Run(stage, func(t *testing.T) {
			t.Parallel()
			var text strings.Builder
			for _, f := range readStage(t, stage) {
				// The stage's own terraform block, not a module's (a module has no backend).
				if strings.Contains(f.path, "/modules/") {
					continue
				}
				text.WriteString(strings.Join(f.lines, "\n"))
				text.WriteString("\n")
			}
			code := text.String()
			terraform := braced(code, regexp.MustCompile(`(?m)^terraform\s*\{`))
			if terraform == "" {
				t.Fatalf("tofu/%s/ has no terraform block", stage)
			}
			backend := braced(terraform, regexp.MustCompile(`(?m)^\s*backend\s+"gcs"\s*\{`))
			if backend == "" {
				t.Errorf(`tofu/%s/ declares no backend "gcs": its state would be kept locally`, stage)
			} else {
				if !regexp.MustCompile(`(?m)^\s*prefix\s*=\s*"` + regexp.QuoteMeta(stage) + `"\s*$`).MatchString(backend) {
					t.Errorf(`tofu/%s/'s backend "gcs" does not keep its state under prefix %q`, stage, stage)
				}
				if regexp.MustCompile(`(?m)^\s*bucket\s*=`).MatchString(backend) {
					t.Errorf(`tofu/%s/'s backend "gcs" names a bucket: the bucket comes from the stage command`, stage)
				}
			}
			encryption := braced(terraform, regexp.MustCompile(`(?m)^\s*encryption\s*\{`))
			if encryption == "" {
				t.Fatalf("tofu/%s/ declares no encryption block: nothing enforces that its state and plan are encrypted", stage)
			}
			for _, part := range []string{"state", "plan"} {
				body := braced(encryption, regexp.MustCompile(`(?m)^\s*`+part+`\s*\{`))
				if !regexp.MustCompile(`(?m)^\s*enforced\s*=\s*true\s*$`).MatchString(body) {
					t.Errorf("tofu/%s/'s encryption does not enforce encryption of the %s", stage, part)
				}
			}
			if regexp.MustCompile(`(?m)^\s*(key_provider|method)\b|\bfallback\b|\bunencrypted\b`).MatchString(encryption) {
				t.Errorf("tofu/%s/'s encryption names a key, a method or a fallback: they come only from TF_ENCRYPTION", stage)
			}
		})
	}
	for _, stage := range []string{"0-org-setup", "2-project-factory", "2-workloads"} {
		if !read[stage] {
			t.Errorf("tofu/%s/ was not read", stage)
		}
	}
}

// braced is the text of the first block in code whose header matches header, from the header
// to its closing brace (braces counted), or "" when there is none.
func braced(code string, header *regexp.Regexp) string {
	loc := header.FindStringIndex(code)
	if loc == nil {
		return ""
	}
	depth := 0
	for i := loc[1] - 1; i < len(code); i++ {
		switch code[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return code[loc[0] : i+1]
			}
		}
	}
	return code[loc[0]:]
}
