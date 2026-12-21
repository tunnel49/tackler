// Behaviour tests for stage 2's App readiness at Plan, one per scenario of
// openspec/changes/archive/2026-12-13-missing-app-blocks-only-its-modules/specs/stage-plan/spec.md. They call
// stage.Main in-process, with the in-process fake gcloud and tofu.
//
// In a valid run (plan and plan-run alike) config/github/apps/ holds main's manifests and a
// client ID (Iv-<role>) for each App, and the fake gcloud answers any listing of a key's
// versions with one ENABLED version. A test changes that with remove (files) and answers (a
// key's versions) tried before the defaults.
package behaviour_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

const (
	leftOutSection = "## Stage 2-workloads: modules left out"
	// signinPage is the sign-in page's address: the callback of main's sign-in App manifest
	// without its path; planningSetup its page that creates planning's App.
	signinPage    = "https://tackler-737222645890.europe-north1.run.app"
	planningSetup = signinPage + "/setup?app=t49-tackler-tracking"
	oldPage       = "tunnel49.github.io"
)

// appFiles are the App files of a valid run: main's manifests and a client ID for each App.
func appFiles(t *testing.T) map[string]string {
	t.Helper()
	loadManifests(t)
	files := map[string]string{}
	for _, role := range appRoles {
		files["config/github/apps/"+role+".json"] = manifests[role]
		files["config/github/apps/"+role+".client-id"] = "Iv-" + role + "\n"
	}
	files["config/github/apps/signin.json"] = manifests["signin"]
	return files
}

// versionsEnabled answers any listing of a key's versions with one enabled version.
var versionsEnabled = fakecli.Prefix(fakecli.Answer{Stdout: "ENABLED\n"}, "gcloud", "kms", "keys", "versions", "list")

// versionsOf answers the listing of the versions of the App key app-<role> (the valid ring's
// name for it) with one line per state.
func versionsOf(role string, states ...string) fakecli.Rule {
	out := strings.Join(states, "\n")
	if out != "" {
		out += "\n"
	}
	return fakecli.Prefix(fakecli.Answer{Stdout: out}, "gcloud", "kms", "keys", "versions", "list", "--key=app-"+role)
}

// startWorkloads starts a valid run of `stage plan 2-workloads`, changed by r.
func startWorkloads(t *testing.T, r run) inproc.Result {
	t.Helper()
	r.args = []string{"plan", wlStage}
	r.dirs = []string{wlDir}
	return startRO(t, r)
}

// excluded are the modules a tofu call leaves out (its -exclude=module.<name> arguments).
func excluded(c fakecli.Call) []string {
	var out []string
	for _, a := range c.Args {
		if name, ok := strings.CutPrefix(a, "-exclude="); ok {
			out = append(out, strings.TrimPrefix(name, "module."))
		}
	}
	return out
}

// wantLeftOut checks that the command exited 0 and that stage 2 was planned once, leaving out
// exactly the modules want and nothing else.
func wantLeftOut(t *testing.T, res inproc.Result, want ...string) {
	t.Helper()
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	plans := calls(res, "tofu", "plan")
	if len(plans) != 1 {
		t.Fatalf("tofu plan called %d times, want once; calls:\n%s", len(plans), callList(res))
	}
	if got := excluded(plans[0]); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("%s leaves out %q, want %q", plans[0].Line(), got, want)
	}
	for _, a := range plans[0].Args {
		if strings.HasPrefix(a, "-exclude=") && !strings.HasPrefix(a, "-exclude=module.") {
			t.Errorf("%s leaves out something other than a module: %s", plans[0].Line(), a)
		}
		if strings.HasPrefix(a, "-target") {
			t.Errorf("%s targets: %s", plans[0].Line(), a)
		}
	}
}

// Requirement: Stage 2 leaves out a module whose App isn't ready

// Scenario: Every App is ready
func TestEveryAppIsReady(t *testing.T) {
	res := startWorkloads(t, run{})
	wantLeftOut(t, res)
}

// Scenario: A module's App isn't ready
// (no client ID: config/github/apps/planning.client-id is missing.)
func TestAModulesAppIsntReadyNoClientID(t *testing.T) {
	res := startWorkloads(t, run{remove: []string{"config/github/apps/planning.client-id"}})
	wantLeftOut(t, res, "planning")
}

// Scenario: A module's App isn't ready
// (no enabled version: the key labelled tackler-role=app-planning has only a version pending
// import, disabled or destroyed.)
func TestAModulesAppIsntReadyNoEnabledVersion(t *testing.T) {
	for _, states := range [][]string{{"PENDING_IMPORT"}, {"DISABLED"}, {"DESTROYED"}, {"DESTROYED", "DISABLED", "PENDING_IMPORT"}, nil} {
		t.Run(strings.Join(states, ",")+"/", func(t *testing.T) {
			res := startWorkloads(t, run{answers: []fakecli.Rule{versionsOf("planning", states...)}})
			wantLeftOut(t, res, "planning")
		})
	}
}

// Scenario: A module's App isn't ready
// (no key carries the label tackler-role=app-planning.)
func TestAModulesAppIsntReadyNoKey(t *testing.T) {
	res := startWorkloads(t, run{answers: []fakecli.Rule{listing(ringWithout("app-planning"))}})
	wantLeftOut(t, res, "planning")
}

// Scenario: The read-only App isn't ready
func TestTheReadOnlyAppIsntReady(t *testing.T) {
	res := startWorkloads(t, run{answers: []fakecli.Rule{versionsOf("readonly", "PENDING_IMPORT")}})
	wantLeftOut(t, res, "labels", "planning", "repos")
}

// Scenario: A module left out reports no changes
func TestAModuleLeftOutReportsNoChanges(t *testing.T) {
	res := startWorkloads(t, run{
		remove:  []string{"config/github/apps/planning.client-id"},
		answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: showJSON([]change{{"module.labels", []string{"update"}}}, false)}, "tofu", "show")},
	})
	wantLeftOut(t, res, "planning")
	for _, line := range []string{"changes=true", "modules=labels"} {
		if !hasLine(res.Output, line) {
			t.Errorf("GITHUB_OUTPUT has no line %q:\n%s", line, res.Output)
		}
	}
}

// versionListings are the calls that list a key's versions.
func versionListings(res inproc.Result) []fakecli.Call {
	return calls(res, "gcloud", "kms", "keys", "versions", "list")
}

// Scenario: Other stages check no App
func TestOtherStagesCheckNoApp(t *testing.T) {
	var noApps []string
	for f := range appFiles(t) {
		noApps = append(noApps, f)
	}
	for _, s := range []string{"0-org-setup", "2-project-factory"} {
		t.Run(s, func(t *testing.T) {
			res := startRO(t, run{
				args: []string{"plan", s}, dirs: []string{"tofu/" + s}, remove: noApps,
				answers: []fakecli.Rule{versionsOf("readonly"), versionsOf("repos"), versionsOf("labels"), versionsOf("planning")},
			})
			if res.Code != 0 {
				t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
			}
			for _, c := range tofuCalls(t, res) {
				if got := excluded(c); len(got) != 0 {
					t.Errorf("%s leaves out %q", c.Line(), got)
				}
			}
			for _, c := range versionListings(res) {
				t.Errorf("a key's versions are read: %s", c.Line())
			}
		})
	}
}

// Requirement: The plan reads nothing but its own stage's state and the names of the keys

// Scenario: Stage 2 reads only the App keys' versions
func TestStage2ReadsOnlyTheAppKeysVersions(t *testing.T) {
	res := startWorkloads(t, run{})
	wantLeftOut(t, res)
	onlyListedAsJob(t, res)
	var listed []string
	for _, c := range versionListings(res) {
		listedAsJob(t, c)
		for _, a := range c.Args {
			if key, ok := strings.CutPrefix(a, "--key="); ok {
				listed = append(listed, key)
			}
		}
	}
	if got, want := strings.Join(listed, ","), "app-readonly,app-repos,app-labels,app-planning"; got != want {
		t.Errorf("versions listed of %s, want %s, each once; calls:\n%s", got, want, callList(res))
	}
	for _, c := range calls(res, "gcloud", "kms") {
		if !isRingListing(c) && !c.Is("gcloud", "kms", "keys", "versions", "list") {
			t.Errorf("another Cloud KMS call: %s", c.Line())
		}
	}
	onlyReads(t, res)
}

// Requirement: App readiness that can't be read stops the plan

// Scenario: An App key's versions can't be listed
func TestAnAppKeysVersionsCantBeListed(t *testing.T) {
	denied := fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: (gcloud.kms.keys.versions.list) PERMISSION_DENIED: example-denial\n", Exit: 1},
		"gcloud", "kms", "keys", "versions", "list", "--key=app-labels")
	res := startWorkloads(t, run{answers: []fakecli.Rule{denied}})
	msg := stopped(t, res, wlDir+"/plan.tfplan")
	mentions(t, msg, "tackler-role=app-labels", "PERMISSION_DENIED: example-denial")
	if ps := calls(res, "tofu", "plan"); len(ps) != 0 {
		t.Errorf("tofu plan called: %s", ps[0].Line())
	}
}

// leftOutLines are the lines of the run page's section on the modules left out ("" when there
// is none), and whether it comes right after the stage's own section.
func leftOutLines(t *testing.T, summary string) ([]string, bool) {
	t.Helper()
	at := strings.Index(summary, leftOutSection+"\n")
	if at < 0 {
		return nil, false
	}
	stageAt := strings.Index(summary, "## Stage 2-workloads\n")
	after := stageAt >= 0 && stageAt < at && !strings.Contains(summary[stageAt+1:at], "\n## ")
	rest := summary[at+len(leftOutSection)+1:]
	if end := strings.Index(rest, "\n## "); end >= 0 {
		rest = rest[:end]
	}
	return strings.Split(rest, "\n"), after
}

// moduleLine is the line of lines that starts with "- `module`" ("" when none does).
func moduleLine(lines []string, module string) string {
	for _, l := range lines {
		if strings.HasPrefix(l, "- `"+module+"`") {
			return l
		}
	}
	return ""
}

// Requirement: The run page names each module left out and what to do

// Scenario: A module left out for its client ID
func TestAModuleLeftOutForItsClientID(t *testing.T) {
	res := startWorkloads(t, run{remove: []string{"config/github/apps/planning.client-id"}})
	wantLeftOut(t, res, "planning")
	lines, after := leftOutLines(t, res.Summary)
	if !after {
		t.Fatalf("no section %q right after ## Stage 2-workloads:\n%s", leftOutSection, res.Summary)
	}
	line := moduleLine(lines, "planning")
	mentions(t, line, "t49-tackler-tracking", "config/github/apps/planning.client-id", planningSetup)
	for _, l := range lines {
		if strings.Contains(l, "repos") || strings.Contains(l, "labels") {
			t.Errorf("a line names another module: %q", l)
		}
		if strings.Contains(l, oldPage) {
			t.Errorf("a line names the old App bootstrap page: %q", l)
		}
	}
}

// Scenario: A module left out for its key
func TestAModuleLeftOutForItsKey(t *testing.T) {
	res := startWorkloads(t, run{answers: []fakecli.Rule{versionsOf("planning", "DISABLED")}})
	wantLeftOut(t, res, "planning")
	lines, _ := leftOutLines(t, res.Summary)
	mentions(t, moduleLine(lines, "planning"), "tackler-role=app-planning", "no enabled version", "Setup · Import an App key", planningSetup)
}

// Scenario: A module left out for its manifest
func TestAModuleLeftOutForItsManifest(t *testing.T) {
	res := startWorkloads(t, run{remove: []string{"config/github/apps/planning.json"}})
	wantLeftOut(t, res, "planning")
	lines, _ := leftOutLines(t, res.Summary)
	line := moduleLine(lines, "planning")
	mentions(t, line, "config/github/apps/planning.json", signinPage+"/setup")
	if strings.Contains(line, "?app=") {
		t.Errorf("the line names an App's own setup page: %q", line)
	}
}

// Scenario: Modules left out for the read-only App
func TestModulesLeftOutForTheReadOnlyApp(t *testing.T) {
	res := startWorkloads(t, run{answers: []fakecli.Rule{versionsOf("readonly", "PENDING_IMPORT")}})
	wantLeftOut(t, res, "labels", "planning", "repos")
	lines, _ := leftOutLines(t, res.Summary)
	var order []string
	for _, l := range lines {
		if strings.HasPrefix(l, "- `") {
			order = append(order, strings.SplitN(l, "`", 3)[1])
			mentions(t, l, "t49-tackler-plan", "tackler-role=app-readonly")
		}
	}
	if got := strings.Join(order, ","); got != "labels,planning,repos" {
		t.Errorf("lines for %s, want labels,planning,repos in that order", got)
	}
}

// Scenario: No section when nothing is left out
func TestNoSectionWhenNothingIsLeftOut(t *testing.T) {
	res := startWorkloads(t, run{})
	wantLeftOut(t, res)
	for _, l := range strings.Split(res.Summary, "\n") {
		if strings.HasPrefix(l, leftOutSection) {
			t.Errorf("the run page has %q:\n%s", l, res.Summary)
		}
	}
}

// Scenario: Stage 2 reads only the App keys' versions (listed with the job's own sign-in before
// the read-only access is obtained, as the keys are.)
func TestTheAppKeysVersionsAreListedBeforeTheReadOnlyAccess(t *testing.T) {
	res := startWorkloads(t, run{})
	access := obtainedAt(res, stageNamed(wlStage))
	for i, c := range res.Calls {
		if c.Is("gcloud", "kms", "keys", "versions", "list") && (access < 0 || i > access) {
			t.Errorf("%s comes after the read-only access is obtained; calls:\n%s", c.Line(), callList(res))
		}
	}
}

// Requirement: The sign-in page's address comes from the sign-in App's manifest

// Scenario: The sign-in page's address can't be read
func TestTheSignInPagesAddressCantBeRead(t *testing.T) {
	res := startWorkloads(t, run{remove: []string{"config/github/apps/planning.client-id", "config/github/apps/signin.json"}})
	mentions(t, stopped(t, res, wlDir+"/plan.tfplan"), "config/github/apps/signin.json")
}
