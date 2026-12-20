// Behaviour tests for `ci-track`, ci's track decision (spec state-maintenance, change
// maintenance-blocks), one per scenario. They call the command's API in-process,
// citrack.Main, in a fresh working directory that stands for ci's checkout, with git and tofu
// faked in-process (fakecli.InProcess): the fake git answers the comparison of the pull
// request's commits with a diff the test writes out, and the fake tofu reads every file
// without an error unless the test says otherwise.
package citrack_test

import (
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/citrack"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// The pull request's commits, as the workflow hands them on.
const (
	base = "1111111111111111111111111111111111111111"
	head = "2222222222222222222222222222222222222222"
)

// compare is git's comparison of the pull request's head with where it left its base branch.
var compare = []string{"diff", "--no-color", "--no-ext-diff", "--find-renames", "--unified=0", base + "..." + head}

// list is git's listing of the files the pull request changes, NUL-separated and never quoted.
var list = []string{"diff", "--raw", "-z", "--no-color", "--find-renames", base + "..." + head}

// Entries of git's raw listing (list): each file the pull request changes, and how.
func modified(p string) string { return ":100644 100644 3b18e51 8d1f2a4 M\x00" + p + "\x00" }
func added(p string) string    { return ":000000 100644 0000000 8d1f2a4 A\x00" + p + "\x00" }
func deleted(p string) string  { return ":100644 000000 6a7b8c9 0000000 D\x00" + p + "\x00" }
func renamed(from, to string) string {
	return ":100644 100644 3b18e51 3b18e51 R100\x00" + from + "\x00" + to + "\x00"
}

// decision describes one run of the track decision.
type decision struct {
	event string // GITHUB_EVENT_NAME; "" is pull_request
	// listing is git's answer to list.
	listing string
	// diff is git's answer to compare.
	diff string
	// files are the checkout's files (slash path -> content).
	files map[string]string
	// rules are more answers of the fake programs, tried before the default ones.
	rules []fakecli.Rule
}

// decide runs the track decision and returns what it left.
func decide(t *testing.T, d decision) inproc.Result {
	t.Helper()
	fake := fakecli.InProcess(t)
	fake.Answer(t, append(d.rules,
		fakecli.Exact(fakecli.Answer{Stdout: d.listing}, "git", list...),
		fakecli.Exact(fakecli.Answer{Stdout: d.diff}, "git", compare...),
		fakecli.Prefix(fakecli.Answer{}, "tofu", "fmt"),
	)...)
	event := d.event
	if event == "" {
		event = "pull_request"
	}
	env := map[string]string{"GITHUB_EVENT_NAME": event, "BASE_SHA": base, "HEAD_SHA": head}
	return inproc.Invoke(t, inproc.Invocation{Env: env, Files: d.files, Fake: fake},
		func(dir string, env []string, stdout, stderr io.Writer) int {
			return citrack.Main(fake.Runner(), dir, env, stdout, stderr)
		})
}

// Scenario: A push takes the normal track
func TestAPushTakesTheNormalTrack(t *testing.T) {
	res := decide(t, decision{event: "push"})
	if res.Code != 0 {
		t.Fatalf("exit %d, want 0; stderr:\n%s", res.Code, res.Stderr)
	}
	if res.Output != "track=normal\n" {
		t.Errorf("GITHUB_OUTPUT holds %q, want track=normal", res.Output)
	}
	if len(res.Calls) != 0 {
		t.Errorf("the decision called %d programs, want none: %v", len(res.Calls), res.Calls)
	}
}

// wantTrack fails the test unless the decision succeeded and handed on track.
func wantTrack(t *testing.T, scenario string, res inproc.Result, track string) {
	t.Helper()
	if res.Code != 0 {
		t.Fatalf("Scenario %q: exit %d, want 0; stderr:\n%s", scenario, res.Code, res.Stderr)
	}
	if res.Output != "track="+track+"\n" {
		t.Errorf("Scenario %q: GITHUB_OUTPUT holds %q, want track=%s", scenario, res.Output, track)
	}
}

// stage2Maintenance is tofu/2-workloads/maintenance.tf before the pull request: comments only.
const stage2Maintenance = `# State maintenance of stage 2.
# Blocks are dated.

`

// renameBlock is a dated moved block a pull request adds.
const renameBlock = `# 2026-12-14: rename tackler:smoke
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
`

// addsRename is git's diff of a pull request that adds renameBlock to stage 2's maintenance.tf
// (lines 4 to 8).
const addsRename = `diff --git a/tofu/2-workloads/maintenance.tf b/tofu/2-workloads/maintenance.tf
index 3b18e51..8d1f2a4 100644
--- a/tofu/2-workloads/maintenance.tf
+++ b/tofu/2-workloads/maintenance.tf
@@ -3,0 +4,5 @@
+# 2026-12-14: rename tackler:smoke
+moved {
+  from = module.labels.github_label.this["tackler/tackler:smoke"]
+  to   = module.labels.github_label.this["tackler/tackler:proof"]
+}
`

// Scenario: A pull request that adds a block to a maintenance.tf
func TestAPullRequestThatAddsABlockToAMaintenanceTf(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf"),
		diff:    addsRename,
		files:   map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + renameBlock},
	})
	wantTrack(t, "A pull request that adds a block to a maintenance.tf", res, "maintenance")
}

// changesGoMod is git's diff of a change to go.mod.
const changesGoMod = `diff --git a/go.mod b/go.mod
index 5e1c2a0..7a9d3b1 100644
--- a/go.mod
+++ b/go.mod
@@ -3 +3 @@
-go 1.27
+go 1.27.5
`

// Scenario: The normal track is handed on
func TestTheNormalTrackIsHandedOn(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf") + modified("go.mod"),
		diff:    addsRename + changesGoMod,
		files:   map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + renameBlock, "go.mod": "module x\n\ngo 1.27.5\n"},
	})
	wantTrack(t, "The normal track is handed on", res, "normal")
}

// changesLabels is git's diff of a change to config/github/labels.yaml.
const changesLabels = `diff --git a/config/github/labels.yaml b/config/github/labels.yaml
index 0c1d2e3..4f5a6b7 100644
--- a/config/github/labels.yaml
+++ b/config/github/labels.yaml
@@ -8 +8 @@
-  "tackler:smoke":
+  "tackler:proof":
`

// Scenario: A pull request that also changes another file
func TestAPullRequestThatAlsoChangesAnotherFile(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf") + modified("config/github/labels.yaml"),
		diff:    addsRename + changesLabels,
		files:   map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + renameBlock},
	})
	wantTrack(t, "A pull request that also changes another file", res, "normal")
}

// Scenario: A maintenance.tf outside tofu/ is another file
func TestAMaintenanceTfOutsideTofuIsAnotherFile(t *testing.T) {
	res := decide(t, decision{
		listing: added("tests/behaviour/stages/2-workloads/maintenance.tf"),
		diff: `diff --git a/tests/behaviour/stages/2-workloads/maintenance.tf b/tests/behaviour/stages/2-workloads/maintenance.tf
new file mode 100644
index 0000000..8d1f2a4
--- /dev/null
+++ b/tests/behaviour/stages/2-workloads/maintenance.tf
@@ -0,0 +1,5 @@
+# 2026-12-14: rename tackler:smoke
+moved {
+  from = module.labels.github_label.this["tackler/tackler:smoke"]
+  to   = module.labels.github_label.this["tackler/tackler:proof"]
+}
`,
		files: map[string]string{"tests/behaviour/stages/2-workloads/maintenance.tf": renameBlock},
	})
	wantTrack(t, "A maintenance.tf outside tofu/ is another file", res, "normal")
}

// Scenario: A pull request that adds a new maintenance.tf
func TestAPullRequestThatAddsANewMaintenanceTf(t *testing.T) {
	res := decide(t, decision{
		listing: added("tofu/2-workloads/modules/labels/maintenance.tf"),
		diff: `diff --git a/tofu/2-workloads/modules/labels/maintenance.tf b/tofu/2-workloads/modules/labels/maintenance.tf
new file mode 100644
index 0000000..9a8b7c6
--- /dev/null
+++ b/tofu/2-workloads/modules/labels/maintenance.tf
@@ -0,0 +1,5 @@
+# 2026-12-14: rename tackler:smoke
+moved {
+  from = github_label.this["tackler/tackler:smoke"]
+  to   = github_label.this["tackler/tackler:proof"]
+}
`,
		files: map[string]string{"tofu/2-workloads/modules/labels/maintenance.tf": `# 2026-12-14: rename tackler:smoke
moved {
  from = github_label.this["tackler/tackler:smoke"]
  to   = github_label.this["tackler/tackler:proof"]
}
`},
	})
	wantTrack(t, "A pull request that adds a new maintenance.tf", res, "maintenance")
}

// Scenario: A pull request that changes no file
func TestAPullRequestThatChangesNoFile(t *testing.T) {
	res := decide(t, decision{
		diff:  "",
		files: map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance},
	})
	wantTrack(t, "A pull request that changes no file", res, "normal")
}

// Scenario: Changes on the base branch since the pull request left it don't count
// (the fake git answers a comparison of the two commits themselves, base..head or base head,
// with the base branch's later change to go.mod too; only the comparison from where the pull
// request left its base branch, base...head, leaves it out.)
func TestChangesOnTheBaseBranchSinceThePullRequestLeftItDontCount(t *testing.T) {
	both := fakecli.Answer{Stdout: addsRename + changesGoMod}
	bothListed := fakecli.Answer{Stdout: modified("tofu/2-workloads/maintenance.tf") + modified("go.mod")}
	direct := func(rev ...string) []fakecli.Rule {
		return []fakecli.Rule{
			fakecli.Exact(bothListed, "git", append(append([]string{}, list[:len(list)-1]...), rev...)...),
			fakecli.Exact(both, "git", append(append([]string{}, compare[:len(compare)-1]...), rev...)...),
		}
	}
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf"),
		diff:    addsRename,
		files:   map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + renameBlock},
		rules:   append(direct(base+".."+head), direct(base, head)...),
	})
	wantTrack(t, "Changes on the base branch since the pull request left it don't count", res, "maintenance")
}

// Scenario: git can't read the base commit
func TestGitCantReadTheBaseCommit(t *testing.T) {
	const message = "fatal: bad object 1111111111111111111111111111111111111111"
	res := decide(t, decision{
		files: map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance},
		rules: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: "standard output, never shown\n", Stderr: message + "\n", Exit: 128}, "git", "diff")},
	})
	if res.Code == 0 {
		t.Errorf("exit 0, want a failure")
	}
	if !hasError(res.Stderr, message) {
		t.Errorf("no ::error:: line holds git's message %q; stderr:\n%s", message, res.Stderr)
	}
	if strings.Contains(res.Stdout+res.Stderr, "never shown") {
		t.Errorf("git's standard output reached the log:\n%s%s", res.Stdout, res.Stderr)
	}
	if res.Output != "" {
		t.Errorf("GITHUB_OUTPUT holds %q, want no track handed on", res.Output)
	}
}

// hasError reports whether an ::error:: line of log holds msg.
func hasError(log, msg string) bool {
	for _, l := range strings.Split(log, "\n") {
		if strings.HasPrefix(l, "::error::") && strings.Contains(l, msg) {
			return true
		}
	}
	return false
}

// stage1Maintenance is tofu/2-project-factory/maintenance.tf before the pull request: one comment line.
const stage1Maintenance = "# State maintenance of stage 1.\n"

// Scenario: Added blocks pass
func TestAddedBlocksPass(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-project-factory/maintenance.tf") + added(auditDescribed) + modified("tofu/2-workloads/maintenance.tf"),
		diff:    addsAuditBlock + addsFile(auditDescribed, auditDescription) + addsRename,
		files: map[string]string{
			"tofu/2-project-factory/maintenance.tf": stage1Maintenance + auditBlock,
			auditDescribed:                          auditDescription,
			"tofu/2-workloads/maintenance.tf":       stage2Maintenance + renameBlock,
		},
	})
	wantTrack(t, "Added blocks pass", res, "maintenance")
}

// wantRefused fails the test unless the decision failed, handed on no track, and an ::error::
// line holds every text of want.
func wantRefused(t *testing.T, scenario string, res inproc.Result, want ...string) {
	t.Helper()
	if res.Code == 0 {
		t.Errorf("Scenario %q: exit 0, want a failure", scenario)
	}
	if res.Output != "" {
		t.Errorf("Scenario %q: GITHUB_OUTPUT holds %q, want no track handed on", scenario, res.Output)
	}
	for _, l := range strings.Split(res.Stderr, "\n") {
		all := strings.HasPrefix(l, "::error::")
		for _, w := range want {
			all = all && strings.Contains(l, w)
		}
		if all {
			return
		}
	}
	t.Errorf("Scenario %q: no ::error:: line holds %q; stderr:\n%s", scenario, want, res.Stderr)
}

// Scenario: A removed line is refused
func TestARemovedLineIsRefused(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf"),
		// Before: stage2Maintenance, then "# Renames go here." and "# An old note." (line 5).
		diff: `diff --git a/tofu/2-workloads/maintenance.tf b/tofu/2-workloads/maintenance.tf
index 3b18e51..8d1f2a4 100644
--- a/tofu/2-workloads/maintenance.tf
+++ b/tofu/2-workloads/maintenance.tf
@@ -5 +5,5 @@
-# An old note.
+# 2026-12-14: rename tackler:smoke
+moved {
+  from = module.labels.github_label.this["tackler/tackler:smoke"]
+  to   = module.labels.github_label.this["tackler/tackler:proof"]
+}
`,
		files: map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + "# Renames go here.\n" + renameBlock},
	})
	wantRefused(t, "A removed line is refused", res, "tofu/2-workloads/maintenance.tf:5", "a maintenance pull request only adds")
}

// Scenario: A changed line is refused
func TestAChangedLineIsRefused(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf"),
		// Before: stage2Maintenance, "# Renames go here.", a blank line and renameBlock, whose
		// to line is line 9.
		diff: `diff --git a/tofu/2-workloads/maintenance.tf b/tofu/2-workloads/maintenance.tf
index 3b18e51..8d1f2a4 100644
--- a/tofu/2-workloads/maintenance.tf
+++ b/tofu/2-workloads/maintenance.tf
@@ -9 +9 @@
-  to   = module.labels.github_label.this["tackler/tackler:proof"]
+  to   = module.labels.github_label.this["tackler/tackler:canary"]
`,
		files: map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + "# Renames go here.\n\n" +
			strings.Replace(renameBlock, "tackler:proof", "tackler:canary", 1)},
	})
	wantRefused(t, "A changed line is refused", res, "tofu/2-workloads/maintenance.tf:9", "a maintenance pull request only adds")
}

// Scenario: A deleted maintenance.tf is refused
func TestADeletedMaintenanceTfIsRefused(t *testing.T) {
	res := decide(t, decision{
		listing: deleted("tofu/2-project-factory/maintenance.tf"),
		diff: `diff --git a/tofu/2-project-factory/maintenance.tf b/tofu/2-project-factory/maintenance.tf
deleted file mode 100644
index 6a7b8c9..0000000
--- a/tofu/2-project-factory/maintenance.tf
+++ /dev/null
@@ -1 +0,0 @@
-# State maintenance of stage 1.
`,
	})
	wantRefused(t, "A deleted maintenance.tf is refused", res, "tofu/2-project-factory/maintenance.tf", "a maintenance pull request deletes no file")
}

// Scenario: A renamed maintenance.tf is refused
func TestARenamedMaintenanceTfIsRefused(t *testing.T) {
	res := decide(t, decision{
		listing: renamed("tofu/2-workloads/maintenance.tf", "tofu/2-workloads/modules/labels/maintenance.tf"),
		diff: `diff --git a/tofu/2-workloads/maintenance.tf b/tofu/2-workloads/modules/labels/maintenance.tf
similarity index 100%
rename from tofu/2-workloads/maintenance.tf
rename to tofu/2-workloads/modules/labels/maintenance.tf
`,
		files: map[string]string{"tofu/2-workloads/modules/labels/maintenance.tf": stage2Maintenance},
	})
	wantRefused(t, "A renamed maintenance.tf is refused", res,
		"tofu/2-workloads/maintenance.tf", "tofu/2-workloads/modules/labels/maintenance.tf", "a maintenance pull request renames no file")
}

// Scenario: A changed file mode is refused
func TestAChangedFileModeIsRefused(t *testing.T) {
	res := decide(t, decision{
		listing: ":100644 100755 3b18e51 8d1f2a4 M\x00tofu/2-workloads/maintenance.tf\x00",
		diff: strings.Replace(addsRename, "index 3b18e51..8d1f2a4 100644\n",
			"old mode 100644\nnew mode 100755\nindex 3b18e51..8d1f2a4\n", 1),
		files: map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + renameBlock},
	})
	wantRefused(t, "A changed file mode is refused", res, "tofu/2-workloads/maintenance.tf", "a maintenance pull request changes no file mode")
}

// Scenario: A line added inside a block already there is refused
func TestALineAddedInsideABlockAlreadyThereIsRefused(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-project-factory/maintenance.tf"),
		// Before: a dated removed block on lines 3 to 6, from on line 5.
		diff: `diff --git a/tofu/2-project-factory/maintenance.tf b/tofu/2-project-factory/maintenance.tf
index 6a7b8c9..0d1e2f3 100644
--- a/tofu/2-project-factory/maintenance.tf
+++ b/tofu/2-project-factory/maintenance.tf
@@ -5,0 +6 @@
+  lifecycle { destroy = false }
`,
		files: map[string]string{"tofu/2-project-factory/maintenance.tf": stage1Maintenance + `
# 2026-12-14: weave's folder is managed by hand from now on
removed {
  from = google_folder.unit
  lifecycle { destroy = false }
}
`},
	})
	wantRefused(t, "A line added inside a block already there is refused", res, "tofu/2-project-factory/maintenance.tf:6", "a maintenance pull request adds whole blocks")

	// Again with lines that are themselves a whole dated import block, lines 6 to 10.
	res = decide(t, decision{
		listing: modified("tofu/2-project-factory/maintenance.tf"),
		diff: `diff --git a/tofu/2-project-factory/maintenance.tf b/tofu/2-project-factory/maintenance.tf
index 6a7b8c9..0d1e2f3 100644
--- a/tofu/2-project-factory/maintenance.tf
+++ b/tofu/2-project-factory/maintenance.tf
@@ -5,0 +6,5 @@
+# 2026-12-14: adopt the weave folder made by hand
+import {
+  to = google_folder.unit["weave"]
+  id = "folders/123456789012"
+}
`,
		files: map[string]string{"tofu/2-project-factory/maintenance.tf": stage1Maintenance + `
# 2026-12-14: weave's folder is managed by hand from now on
removed {
  from = google_folder.unit
# 2026-12-14: adopt the weave folder made by hand
import {
  to = google_folder.unit["weave"]
  id = "folders/123456789012"
}
  lifecycle { destroy = false }
}
`},
	})
	wantRefused(t, "A line added inside a block already there is refused (a whole block)", res, "tofu/2-project-factory/maintenance.tf:6", "a maintenance pull request adds whole blocks")
}

// Scenario: An added block that breaks a rule is refused
func TestAnAddedBlockThatBreaksARuleIsRefused(t *testing.T) {
	undated := strings.SplitN(renameBlock, "\n", 2)[1]
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf"),
		diff: `diff --git a/tofu/2-workloads/maintenance.tf b/tofu/2-workloads/maintenance.tf
index 3b18e51..8d1f2a4 100644
--- a/tofu/2-workloads/maintenance.tf
+++ b/tofu/2-workloads/maintenance.tf
@@ -2,0 +3,4 @@
+moved {
+  from = module.labels.github_label.this["tackler/tackler:smoke"]
+  to   = module.labels.github_label.this["tackler/tackler:proof"]
+}
`,
		files: map[string]string{"tofu/2-workloads/maintenance.tf": "# State maintenance of stage 2.\n\n" + undated},
	})
	wantRefused(t, "An added block that breaks a rule is refused", res, "tofu/2-workloads/maintenance.tf:3", "# YYYY-MM-DD:")
}

// Scenario: A maintenance.tf the pull request didn't touch is checked too
func TestAMaintenanceTfThePullRequestDidntTouchIsCheckedToo(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf"),
		diff:    addsRename,
		files: map[string]string{
			"tofu/2-workloads/maintenance.tf": stage2Maintenance + renameBlock,
			"tofu/2-project-factory/maintenance.tf": stage1Maintenance + `
import {
  to = google_folder.unit["weave"]
  id = "folders/123456789012"
}
`,
		},
	})
	wantRefused(t, "A maintenance.tf the pull request didn't touch is checked too", res, "tofu/2-project-factory/maintenance.tf:3")
}

// Scenario: OpenTofu can't read a maintenance.tf
func TestOpenTofuCantReadAMaintenanceTf(t *testing.T) {
	const message = "Error: Unclosed configuration block"
	unclosed := strings.TrimSuffix(renameBlock, "}\n")
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf"),
		diff:    strings.TrimSuffix(strings.Replace(addsRename, "@@ -3,0 +4,5 @@", "@@ -3,0 +4,4 @@", 1), "+}\n"),
		files:   map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + unclosed},
		rules: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{
			Stdout: "standard output, never shown\n",
			Stderr: "\n" + message + "\n\n  on tofu/2-workloads/maintenance.tf line 5, in moved:\n   5: moved {\n\nThere is no closing brace for this block before the end of the file.\n",
			Exit:   2,
		}, "tofu", "fmt")},
	})
	wantRefused(t, "OpenTofu can't read a maintenance.tf", res, message, "tofu/2-workloads/maintenance.tf")
	if strings.Contains(res.Stdout+res.Stderr, "never shown") {
		t.Errorf("OpenTofu's standard output reached the log:\n%s%s", res.Stdout, res.Stderr)
	}
	read := map[string]bool{}
	for _, c := range res.Calls {
		if c.Program == "tofu" && len(c.Args) > 0 && c.Args[0] == "fmt" {
			read[c.Args[len(c.Args)-1]] = true
		}
	}
	if !read["tofu/2-workloads/maintenance.tf"] {
		t.Errorf("OpenTofu didn't read tofu/2-workloads/maintenance.tf; calls: %v", res.Calls)
	}
}

// Scenario: A valid maintenance pull request passes without the heavy steps
func TestAValidMaintenancePullRequestPassesWithoutTheHeavySteps(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf"),
		diff:    addsRename,
		files:   map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + renameBlock},
	})
	wantTrack(t, "A valid maintenance pull request passes without the heavy steps", res, "maintenance")
	for _, c := range res.Calls {
		if c.Program != "git" && c.Program != "tofu" {
			t.Errorf("the decision ran %s, want only git and tofu (no go, npx or actionlint)", c.Line())
		}
	}
}

// Scenario: The added blocks are listed
func TestTheAddedBlocksAreListed(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf"),
		diff:    addsRename,
		files:   map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + renameBlock},
	})
	wantTrack(t, "The added blocks are listed", res, "maintenance")
	for _, want := range []string{
		"maintenance pull request",
		"tofu/2-workloads/maintenance.tf",
		"moved",
		`module.labels.github_label.this["tackler/tackler:smoke"]`,
		`module.labels.github_label.this["tackler/tackler:proof"]`,
		"2026-12-14: rename tackler:smoke",
	} {
		if !strings.Contains(res.Summary, want) {
			t.Errorf("the step summary doesn't hold %q:\n%s", want, res.Summary)
		}
	}
}

// Scenario: Blocks already there are not listed
func TestBlocksAlreadyThereAreNotListed(t *testing.T) {
	const kept = `# 2026-12-14: weave's project example renamed to demo
moved {
  from = module.unit["weave"].module.project["example"]
  to   = module.unit["weave"].module.project["demo"]
}

`
	// kept is lines 4 to 9 before and after; the rename is added on lines 10 to 14.
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf"),
		diff:    strings.Replace(addsRename, "@@ -3,0 +4,5 @@", "@@ -9,0 +10,5 @@", 1),
		files:   map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + kept + renameBlock},
	})
	wantTrack(t, "Blocks already there are not listed", res, "maintenance")
	if !strings.Contains(res.Summary, `module.labels.github_label.this["tackler/tackler:proof"]`) {
		t.Errorf("the step summary doesn't list the added block:\n%s", res.Summary)
	}
	for _, unwanted := range []string{`project["example"]`, `project["demo"]`, "renamed to demo"} {
		if strings.Contains(res.Summary, unwanted) {
			t.Errorf("the step summary lists the block already there (%s):\n%s", unwanted, res.Summary)
		}
	}
}

// Scenario: A file whose name git quotes is another file
func TestAFileWhoseNameGitQuotesIsAnotherFile(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf") + added("cmd/é.go"),
		diff: addsRename + `diff --git "a/cmd/\303\251.go" "b/cmd/\303\251.go"
new file mode 100644
index 0000000..5e1c2a0
--- /dev/null
+++ "b/cmd/\303\251.go"
@@ -0,0 +1 @@
+package main
`,
		files: map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + renameBlock, "cmd/é.go": "package main\n"},
	})
	wantTrack(t, "A file whose name git quotes is another file", res, "normal")
}

// Scenario: A comparison ci can't read is refused
func TestAComparisonCiCantReadIsRefused(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-wé/maintenance.tf"),
		diff: `diff --git "a/tofu/2-w\303\251/maintenance.tf" "b/tofu/2-w\303\251/maintenance.tf"
index 3b18e51..8d1f2a4 100644
--- "a/tofu/2-w\303\251/maintenance.tf"
+++ "b/tofu/2-w\303\251/maintenance.tf"
@@ -3,0 +4,5 @@
+# 2026-12-14: rename tackler:smoke
+moved {
+  from = module.labels.github_label.this["tackler/tackler:smoke"]
+  to   = module.labels.github_label.this["tackler/tackler:proof"]
+}
`,
		files: map[string]string{"tofu/2-wé/maintenance.tf": stage2Maintenance + renameBlock},
	})
	wantRefused(t, "A comparison ci can't read is refused", res, "can't read git's comparison")
}

// auditBlock is a dated import block for google_folder.audit that a pull request adds to
// stage 1's maintenance.tf (lines 2 to 7, after stage1Maintenance).
const auditBlock = `
# 2026-12-14: adopt the audit folder made by hand
import {
  to = google_folder.audit
  id = "folders/456"
}
`

// addsAuditBlock is git's diff of a pull request that adds auditBlock to stage 1's
// maintenance.tf.
const addsAuditBlock = `diff --git a/tofu/2-project-factory/maintenance.tf b/tofu/2-project-factory/maintenance.tf
index 6a7b8c9..0d1e2f3 100644
--- a/tofu/2-project-factory/maintenance.tf
+++ b/tofu/2-project-factory/maintenance.tf
@@ -1,0 +2,6 @@
+
+# 2026-12-14: adopt the audit folder made by hand
+import {
+  to = google_folder.audit
+  id = "folders/456"
+}
`

// auditDescription is the description of google_folder.audit with id folders/456; its
// attributes hold described-value-x.
const auditDescription = `{
  "to": "google_folder.audit",
  "id": "folders/456",
  "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
  "schema_version": 0,
  "attributes": {"display_name": "described-value-x", "parent": "organizations/1"}
}
`

// auditDescribed is the place of auditDescription.
const auditDescribed = "tofu/2-project-factory/imports/2026-12-14-audit-folder.json"

// addsFile is git's diff of a pull request that adds the file p holding content.
func addsFile(p, content string) string {
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	return "diff --git a/" + p + " b/" + p + "\nnew file mode 100644\nindex 0000000..9a8b7c6\n--- /dev/null\n+++ b/" + p +
		"\n@@ -0,0 +1," + strconv.Itoa(len(lines)) + " @@\n+" + strings.Join(lines, "\n+") + "\n"
}

// Scenario: A pull request that adds an import block with its description
func TestAPullRequestThatAddsAnImportBlockWithItsDescription(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-project-factory/maintenance.tf") + added(auditDescribed),
		diff:    addsAuditBlock + addsFile(auditDescribed, auditDescription),
		files: map[string]string{
			"tofu/2-project-factory/maintenance.tf": stage1Maintenance + auditBlock,
			auditDescribed:                          auditDescription,
		},
	})
	wantTrack(t, "A pull request that adds an import block with its description", res, "maintenance")
}

// Scenario: A JSON file elsewhere is another file
func TestAJSONFileElsewhereIsAnotherFile(t *testing.T) {
	const elsewhere = "tofu/2-project-factory/audit-folder.json"
	res := decide(t, decision{
		listing: modified("tofu/2-project-factory/maintenance.tf") + added(elsewhere),
		diff:    addsAuditBlock + addsFile(elsewhere, auditDescription),
		files: map[string]string{
			"tofu/2-project-factory/maintenance.tf": stage1Maintenance + auditBlock,
			elsewhere:                               auditDescription,
		},
	})
	wantTrack(t, "A JSON file elsewhere is another file", res, "normal")
}

// Scenario: An added import block without its description is refused
func TestAnAddedImportBlockWithoutItsDescriptionIsRefused(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-project-factory/maintenance.tf"),
		diff:    addsAuditBlock,
		files:   map[string]string{"tofu/2-project-factory/maintenance.tf": stage1Maintenance + auditBlock},
	})
	wantRefused(t, "An added import block without its description is refused", res,
		"tofu/2-project-factory/maintenance.tf:4", "google_folder.audit", "no description")
}

// Scenario: A changed description is refused
func TestAChangedDescriptionIsRefused(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-project-factory/maintenance.tf") + modified(auditDescribed),
		diff: addsAuditBlock + `diff --git a/` + auditDescribed + ` b/` + auditDescribed + `
index 3b18e51..8d1f2a4 100644
--- a/` + auditDescribed + `
+++ b/` + auditDescribed + `
@@ -6 +6 @@
-  "attributes": {"display_name": "described-value-y", "parent": "organizations/1"}
+  "attributes": {"display_name": "described-value-x", "parent": "organizations/1"}
`,
		files: map[string]string{
			"tofu/2-project-factory/maintenance.tf": stage1Maintenance + auditBlock,
			auditDescribed:                          auditDescription,
		},
	})
	wantRefused(t, "A changed description is refused", res, auditDescribed, "a maintenance pull request only adds new descriptions")
}

// Scenario: An added description that breaks a rule is refused
func TestAnAddedDescriptionThatBreaksARuleIsRefused(t *testing.T) {
	withNotes := strings.Replace(auditDescription, `"schema_version": 0,`, `"schema_version": 0, "notes": "made by hand",`, 1)
	res := decide(t, decision{
		listing: modified("tofu/2-project-factory/maintenance.tf") + added(auditDescribed),
		diff:    addsAuditBlock + addsFile(auditDescribed, withNotes),
		files: map[string]string{
			"tofu/2-project-factory/maintenance.tf": stage1Maintenance + auditBlock,
			auditDescribed:                          withNotes,
		},
	})
	wantRefused(t, "An added description that breaks a rule is refused", res, auditDescribed)
}

// Scenario: The added descriptions are listed
func TestTheAddedDescriptionsAreListed(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-project-factory/maintenance.tf") + added(auditDescribed),
		diff:    addsAuditBlock + addsFile(auditDescribed, auditDescription),
		files: map[string]string{
			"tofu/2-project-factory/maintenance.tf": stage1Maintenance + auditBlock,
			auditDescribed:                          auditDescription,
		},
	})
	wantTrack(t, "The added descriptions are listed", res, "maintenance")
	holds := func(texts ...string) bool {
		for _, l := range strings.Split(res.Summary, "\n") {
			all := true
			for _, w := range texts {
				all = all && strings.Contains(l, w)
			}
			if all {
				return true
			}
		}
		return false
	}
	if !holds("tofu/2-project-factory/maintenance.tf:4", "import", "google_folder.audit") {
		t.Errorf("the step summary doesn't list the import block:\n%s", res.Summary)
	}
	if !holds(auditDescribed, "google_folder.audit", "folders/456") {
		t.Errorf("no line of the step summary lists the description with its to and id:\n%s", res.Summary)
	}
	for name, text := range map[string]string{"step summary": res.Summary, "stdout": res.Stdout, "stderr": res.Stderr} {
		if strings.Contains(text, "described-value-x") {
			t.Errorf("the %s shows an attribute's value:\n%s", name, text)
		}
	}
}

// Scenario: The added descriptions are listed (an ID holding a backtick is listed as one code
// span, so it can't break out of the run page's Markdown)
func TestTheAddedDescriptionsAreListedWithABacktick(t *testing.T) {
	const id = "folders/4`56"
	tick := func(s string) string { return strings.ReplaceAll(s, `"folders/456"`, `"`+id+`"`) }
	res := decide(t, decision{
		listing: modified("tofu/2-project-factory/maintenance.tf") + added(auditDescribed),
		diff:    tick(addsAuditBlock) + addsFile(auditDescribed, tick(auditDescription)),
		files: map[string]string{
			"tofu/2-project-factory/maintenance.tf": stage1Maintenance + tick(auditBlock),
			auditDescribed:                          tick(auditDescription),
		},
	})
	wantTrack(t, "The added descriptions are listed", res, "maintenance")
	want := "id `` " + id + " ``"
	if !strings.Contains(res.Summary, want) {
		t.Errorf("the step summary doesn't list the ID as the code span %q:\n%s", want, res.Summary)
	}
}

// --- Requirement: Everything on a run's summary is also in its log (change summaries-in-the-log) ---

// Scenario: ci's maintenance listing is in the log
func TestCisMaintenanceListingIsInTheLog(t *testing.T) {
	res := decide(t, decision{
		listing: modified("tofu/2-workloads/maintenance.tf"),
		diff:    addsRename,
		files:   map[string]string{"tofu/2-workloads/maintenance.tf": stage2Maintenance + renameBlock},
	})
	wantTrack(t, "ci's maintenance listing is in the log", res, "maintenance")
	var heading, skipped, block bool
	for _, l := range strings.Split(res.Stderr, "\n") {
		l = strings.TrimSpace(l)
		heading = heading || l == "ci: maintenance pull request"
		skipped = skipped || l == "The build and the acceptance tests are skipped. The blocks and descriptions it adds:"
		block = block || strings.HasPrefix(l, "- tofu/2-workloads/maintenance.tf:") && strings.Contains(l,
			`: moved from module.labels.github_label.this["tackler/tackler:smoke"] to module.labels.github_label.this["tackler/tackler:proof"] — 2026-12-14: rename tackler:smoke`)
		if strings.HasPrefix(l, "#") || strings.Contains(l, "`") {
			t.Errorf("the log holds the Markdown line %q, want plain text", l)
		}
	}
	if !heading || !skipped || !block {
		t.Errorf("the log doesn't hold the run page's heading (%t), the skipped steps (%t) and the block (%t):\n%s", heading, skipped, block, res.Stderr)
	}
}
