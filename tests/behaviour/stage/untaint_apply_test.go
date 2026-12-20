// Behaviour tests for the Apply side of change sealed-untaint
// (openspec/specs/stage-untaint/spec.md): `stage apply` given the objects
// to untaint (UNTAINT, as design.md Decision 3 names it), the value `plan-id open` hands on. They
// call stage.Main in-process with the in-process fakes, as credentials_test.go does for "a valid
// stage 2 apply".
//
// "An untaint apply" is a valid stage 2 apply given google_cloud_run_v2_service.tackler; the
// stage's state holds it and the label tainted (stateObjects in untaint_test.go). An object "was
// untainted" when OpenTofu was asked, in the stage's directory, to clear the taint of exactly
// that address.
package behaviour_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// untaintCalls are the calls that ask OpenTofu to clear a taint in dir.
func untaintCalls(res inproc.Result, dir string) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range calls(res, "tofu", "untaint") {
		if res.Rel(c.Dir) == dir {
			out = append(out, c)
		}
	}
	return out
}

// untaintedAddresses are the addresses OpenTofu was asked to untaint in dir, in order.
func untaintedAddresses(res inproc.Result, dir string) []string {
	var out []string
	for _, c := range untaintCalls(res, dir) {
		out = append(out, c.Args[len(c.Args)-1])
	}
	return out
}

// nothingUntainted checks that OpenTofu was never asked to clear a taint, wherever.
func nothingUntainted(t *testing.T, res inproc.Result) {
	t.Helper()
	for _, c := range calls(res, "tofu", "untaint") {
		t.Errorf("OpenTofu was asked to untaint: [%s] %s", res.Rel(c.Dir), c.Line())
	}
}

// --- Requirement: Apply untaints only tainted objects it was given ---

// Scenario: Apply without objects to untaint untaints nothing
func TestApplyWithoutObjectsToUntaintUntaintsNothing(t *testing.T) {
	res := startStage2(t, stage2{answers: []fakecli.Rule{pull(stateObjects)}})
	wantStage2Applied(t, res)
	nothingUntainted(t, res.Result)
}

// untaintApply is an untaint apply (the spec's conventions) changed by s, given addresses to
// untaint; s's env wins, so a test can unset or change UNTAINT.
func untaintApply(t *testing.T, s stage2, addresses string) s2result {
	t.Helper()
	env := map[string]string{untaintList: addresses}
	for k, v := range s.env {
		env[k] = v
	}
	s.env = env
	s.answers = append(s.answers, pull(stateObjects),
		fakecli.Prefix(fakecli.Answer{Stdout: "Resource instance has been successfully untainted.\n"}, "tofu", "untaint").In(wlDir))
	return startStage2(t, s)
}

// Scenario: Apply's untaint list is malformed
func TestApplysUntaintListIsMalformed(t *testing.T) {
	for name, addresses := range map[string]string{
		"a data source":    "data.google_folder.units",
		"a flag":           "-lock=false",
		"an address twice": serviceAddr + " " + serviceAddr,
	} {
		t.Run(name, func(t *testing.T) {
			res := untaintApply(t, stage2{}, addresses)
			msg := stopped(t, res.Result, wlFresh)
			nothingApplied(t, res.Result)
			mentions(t, msg, untaintList, strings.Fields(addresses)[0])
			noExternalCalls(t, res.Result)
			noRequests(t, res.api)
		})
	}
}

// Scenario: Apply's existing checks come first
func TestApplysExistingChecksComeFirst(t *testing.T) {
	for name, tc := range map[string]struct {
		answer fakecli.Rule
		want   []string
	}{
		"another state generation": {
			fakecli.Prefix(fakecli.Answer{Stdout: stateChanged + "\n"}, "gcloud", "storage", "objects", "describe"),
			[]string{"the state of stage 2-workloads has changed since it was planned", "run Setup · Plan again"},
		},
		"the read-write access refused": {
			refuse(wlRWAccount, false),
			[]string{"can't act as " + wlRWAccount, "only the approver's own first attempt of Setup · Apply"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			res := untaintApply(t, stage2{answers: []fakecli.Rule{tc.answer}}, serviceAddr)
			msg := stopped(t, res.Result, wlFresh)
			nothingApplied(t, res.Result)
			mentions(t, msg, tc.want...)
			noTofu(t, res.Result)
			nothingUntainted(t, res.Result)
		})
	}
}

// Scenario: An object no longer in the state
func TestAnObjectNoLongerInTheState(t *testing.T) {
	res := untaintApply(t, stage2{answers: []fakecli.Rule{pull(stateObjects[1:])}}, serviceAddr)
	msg := stopped(t, res.Result, wlFresh)
	mentions(t, msg, serviceAddr, "is not in the state of stage 2-workloads", "run Setup · Plan again")
	nothingUntainted(t, res.Result)
	nothingApplied(t, res.Result)
	noWriteToken(t, res)
	allRevoked(t, res)
}

// Scenario: An object no longer tainted
func TestAnObjectNoLongerTainted(t *testing.T) {
	res := untaintApply(t, stage2{answers: []fakecli.Rule{pull(untainted(serviceAddr))}}, serviceAddr)
	msg := stopped(t, res.Result, wlFresh)
	mentions(t, msg, serviceAddr, "is not tainted", "run Setup · Plan again")
	nothingUntainted(t, res.Result)
	nothingApplied(t, res.Result)
}

// --- Requirement: Apply untaints before its new plan ---

// callIndex is the index of the first of res's calls for which is holds, or -1.
func callIndex(res inproc.Result, is func(fakecli.Call) bool) int {
	for i, c := range res.Calls {
		if is(c) {
			return i
		}
	}
	return -1
}

// Scenario: The objects are untainted, then planned and applied (untainted once, with the
// read-write access and key-2, after the generation check and before the new plan)
func TestTheObjectsAreUntaintedWithTheReadWriteAccessBeforeTheNewPlan(t *testing.T) {
	res := untaintApply(t, stage2{}, serviceAddr)
	wantStage2Applied(t, res)
	cs := untaintCalls(res.Result, wlDir)
	if got := untaintedAddresses(res.Result, wlDir); len(got) != 1 || got[0] != serviceAddr {
		t.Fatalf("untainted %q in %s, want %s once; calls:\n%s\nstderr:\n%s", got, wlDir, serviceAddr, callList(res.Result), res.Stderr)
	}
	c := cs[0]
	if got := c.Lookup("GOOGLE_OAUTH_ACCESS_TOKEN"); len(got) != 1 || got[0] != rwToken {
		t.Errorf("%s got access token(s) %q, want only %s's (%q)", c.Line(), got, wlRWAccount, rwToken)
	}
	for _, other := range allTokens() {
		if where := reachesTofu(c, other); where != "" {
			t.Errorf("%s sees another Google access (%s in %s)", c.Line(), other, where)
		}
	}
	want := strings.ReplaceAll(encryption, stateKey, workloads.key)
	if values := c.Lookup("TF_ENCRYPTION"); len(values) != 1 || strings.TrimSuffix(values[0], "\n") != want {
		t.Errorf("%s: TF_ENCRYPTION = %q, want only the configuration with %s", c.Line(), values, workloads.key)
	}
	at := callIndex(res.Result, func(x fakecli.Call) bool { return x.Is("tofu", "untaint") })
	checked := callIndex(res.Result, func(x fakecli.Call) bool { return x.Is("gcloud", "storage", "objects", "describe") })
	planned := callIndex(res.Result, func(x fakecli.Call) bool { return x.Is("tofu", "plan") })
	if checked < 0 || at < checked {
		t.Errorf("untainted before the state generation was checked; calls:\n%s", callList(res.Result))
	}
	if planned < 0 || at > planned {
		t.Errorf("untainted after the new plan was made; calls:\n%s", callList(res.Result))
	}
}

// Scenario: The objects are untainted, then planned and applied (applied from the new plan, the
// untainted section before the applied one, the other tainted object untouched)
func TestTheObjectsAreUntaintedThenPlannedAndApplied(t *testing.T) {
	res := untaintApply(t, stage2{}, serviceAddr)
	wantStage2Applied(t, res)
	for _, c := range applies(res.Result) {
		if savedPlanArg(c) != "fresh.tfplan" {
			t.Errorf("%s does not apply the new plan", c.Line())
		}
	}
	if got := untaintedAddresses(res.Result, wlDir); slices.Contains(got, bugAddr) {
		t.Errorf("%s was untainted; untainted: %q", bugAddr, got)
	}
	heading := "## Stage 2-workloads: untainted"
	sec := sectionFrom(res.Summary, heading)
	if sec == "" {
		t.Fatalf("GITHUB_STEP_SUMMARY has no section that starts with %q:\n%s", heading, res.Summary)
	}
	if !hasLine(sec, "- `"+serviceAddr+"`") {
		t.Errorf("the section %q does not list %s:\n%s", heading, serviceAddr, sec)
	}
	if at, applied := strings.Index(res.Summary, heading), strings.Index(res.Summary, wlApplied); applied < 0 || at > applied {
		t.Errorf("the section %q is not before %q:\n%s", heading, wlApplied, res.Summary)
	}
}

// Scenario: Several objects are untainted
func TestSeveralObjectsAreUntainted(t *testing.T) {
	res := untaintApply(t, stage2{}, serviceAddr+" "+bugAddr)
	wantStage2Applied(t, res)
	if got, want := untaintedAddresses(res.Result, wlDir), []string{serviceAddr, bugAddr}; !slices.Equal(got, want) {
		t.Errorf("untainted %q in %s, want %q, each once, in that order", got, wlDir, want)
	}
	last := -1
	for i, c := range res.Calls {
		if c.Is("tofu", "untaint") {
			last = i
		}
	}
	if planned := callIndex(res.Result, func(x fakecli.Call) bool { return x.Is("tofu", "plan") }); planned < 0 || last > planned {
		t.Errorf("untainted after the new plan was made; calls:\n%s", callList(res.Result))
	}
}

// Scenario: The untaint waits for the read credentials
func TestTheUntaintWaitsForTheReadCredentials(t *testing.T) {
	res := untaintApply(t, stage2{github: func(api *githubapi.Server) {
		api.RefuseToken(appName("readonly"), readHalf(t, "planning"), 422, "example-refusal")
	}}, serviceAddr)
	msg := stopped(t, res.Result, wlFresh)
	mentions(t, msg, "can't get read access for module planning", "example-refusal")
	nothingApplied(t, res.Result)
	nothingUntainted(t, res.Result)
}

// Scenario: Untaint in a stage without module credentials
func TestUntaintInAStageWithoutModuleCredentials(t *testing.T) {
	none := &tofuplan.Plan{}
	res := startApply(t, apply{
		env:      map[string]string{untaintList: "google_folder.units"},
		approved: none,
		fresh:    none,
		answers: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stdout: pulledState([]stateEntry{{typ: "google_folder", name: "units", tainted: true}})}, "tofu", "state", "pull").In(stageDir),
			fakecli.Prefix(fakecli.Answer{Stdout: "Resource instance google_folder.units has been successfully untainted.\n"}, "tofu", "untaint").In(stageDir),
			fakecli.Prefix(fakecli.Answer{Stdout: newPlanNone, Files: map[string]string{"fresh.tfplan": "new plan of 2-project-factory"}}, "tofu", "plan").In(stageDir),
		},
	})
	wantApplied(t, res)
	cs := untaintCalls(res, stageDir)
	if got := untaintedAddresses(res, stageDir); !slices.Equal(got, []string{"google_folder.units"}) {
		t.Fatalf("untainted %q in %s, want google_folder.units once; calls:\n%s\nstderr:\n%s", got, stageDir, callList(res), res.Stderr)
	}
	if got := cs[0].Lookup("GOOGLE_OAUTH_ACCESS_TOKEN"); len(got) != 1 || got[0] != rwToken {
		t.Errorf("%s got access token(s) %q, want only %s's (%q)", cs[0].Line(), got, rwAccount, rwToken)
	}
	for _, other := range allTokens() {
		if where := reachesTofu(cs[0], other); where != "" {
			t.Errorf("%s sees another Google access (%s in %s)", cs[0].Line(), other, where)
		}
	}
}

// --- Requirement: Plans that disagree after an untaint say the state changed ---

// Scenario: The new plan differs after the untaint
func TestTheNewPlanDiffersAfterTheUntaint(t *testing.T) {
	bug := tofuplan.Change{
		Address: bugAddr, Actions: updateAction,
		Before: map[string]any{"repository": "tackler", "name": "bug", "color": "d73a4a"},
		After:  map[string]any{"repository": "tackler", "name": "bug", "color": "ee0701"},
	}
	res := untaintApply(t, stage2{fresh: planOf(labelsBug(), bug)}, serviceAddr)
	stage2Refused(t, res)
	if lines := errorLines(res.Stderr); len(lines) > 0 {
		mentions(t, lines[0], serviceAddr+" was untainted", "run Setup · Plan again")
	}
	line := "Untainted before the plans were compared: " + serviceAddr + ". The state has changed: run Setup · Plan again."
	if sec := sectionFrom(res.Summary, wlNotApplied); !hasLine(sec, line) {
		t.Errorf("the section %q does not hold the line %q:\n%s", wlNotApplied, line, sec)
	}
	noWriteToken(t, res)
	allRevoked(t, res)
}

// Scenario: The live objects are recorded after an untaint
// (stage-apply, as changed by openspec/changes/apply-records-live-state)
func TestTheLiveObjectsAreRecordedAfterAnUntaint(t *testing.T) {
	bug := tofuplan.Change{
		Address: bugAddr, Actions: updateAction,
		Before: map[string]any{"repository": "tackler", "name": "bug", "color": "d73a4a"},
		After:  map[string]any{"repository": "tackler", "name": "bug", "color": "ee0701"},
	}
	res := untaintApply(t, stage2{fresh: planOf(labelsBug(), bug)}, serviceAddr)
	stage2Refused(t, res)
	untaint, refresh := -1, -1
	n := 0
	for i, c := range res.Calls {
		switch {
		case c.Is("tofu", "untaint"):
			untaint = i
		case c.Is("tofu", "apply") && isRefresh(c):
			refresh = i
			n++
		}
	}
	if n != 1 || untaint < 0 || refresh < untaint {
		t.Errorf("the live objects were recorded %d times, want once after the untaint; calls:\n%s", n, callList(res.Result))
	}
	if lines := errorLines(res.Stderr); len(lines) > 0 {
		mentions(t, lines[0], serviceAddr+" was untainted", "the state of stage 2-workloads now records the live objects")
	}
}

// --- Requirement: OpenTofu's own error reaches the log ---

// failure is what OpenTofu prints on standard error when a step fails.
var failure = fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}

// Scenario: OpenTofu's error reaches Apply's log
func TestOpenTofusErrorReachesApplysLog(t *testing.T) {
	for name, tc := range map[string]struct {
		answer fakecli.Rule
		want   []string
	}{
		"reading the state": {fakecli.Prefix(failure, "tofu", "state", "pull").In(wlDir), nil},
		"clearing the taint": {fakecli.Prefix(failure, "tofu", "untaint").In(wlDir),
			[]string{"tofu untaint failed for stage 2-workloads"}},
	} {
		t.Run(name, func(t *testing.T) {
			res := untaintApply(t, stage2{answers: []fakecli.Rule{tc.answer}}, serviceAddr)
			msg := stopped(t, res.Result, wlFresh)
			mentions(t, msg, append([]string{"stage 2-workloads", "Error: example failure"}, tc.want...)...)
			nothingApplied(t, res.Result)
		})
	}
}

// Scenario: A later untaint fails
func TestALaterUntaintFails(t *testing.T) {
	res := untaintApply(t, stage2{answers: []fakecli.Rule{
		fakecli.Prefix(failure, "tofu", "untaint").In(wlDir).Ending(bugAddr),
	}}, serviceAddr+" "+bugAddr)
	msg := stopped(t, res.Result, wlFresh)
	mentions(t, msg, "tofu untaint failed for stage 2-workloads", bugAddr, "Error: example failure", serviceAddr+" was untainted")
	for _, c := range calls(res.Result, "tofu", "plan") {
		t.Errorf("the new plan is made: %s", c.Line())
	}
	nothingApplied(t, res.Result)
}

// Scenario: The state is never shown by Apply
func TestTheStateIsNeverShownByApply(t *testing.T) {
	t.Run("applied", func(t *testing.T) {
		res := untaintApply(t, stage2{}, serviceAddr)
		wantStage2Applied(t, res)
		stateNotShown(t, res.Result)
	})
	t.Run("no longer tainted", func(t *testing.T) {
		res := untaintApply(t, stage2{answers: []fakecli.Rule{pull(untainted(serviceAddr))}}, serviceAddr)
		stopped(t, res.Result, wlFresh)
		stateNotShown(t, res.Result)
	})
}

// Scenario: A stop after the untaint says what was untainted
func TestAStopAfterTheUntaintSaysWhatWasUntainted(t *testing.T) {
	for name, answer := range map[string]fakecli.Rule{
		"the new plan fails": fakecli.Prefix(failure, "tofu", "plan").In(wlDir),
		"applying fails":     fakecli.Prefix(failure, "tofu", "apply").In(wlDir),
	} {
		t.Run(name, func(t *testing.T) {
			res := untaintApply(t, stage2{answers: []fakecli.Rule{answer}}, serviceAddr)
			if res.Code != 1 {
				t.Errorf("exit code = %d, want 1 (stopped)", res.Code)
			}
			lines := errorLines(res.Stderr)
			if len(lines) != 1 {
				t.Fatalf("want exactly one ::error:: line, got %d:\n%s", len(lines), res.Stderr)
			}
			mentions(t, lines[0], "Error: example failure", serviceAddr+" was untainted", "run Setup · Plan again")
		})
	}
}
