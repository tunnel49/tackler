// Behaviour tests for the Apply side of change sealed-untaint
// (openspec/changes/sealed-untaint/specs/stage-untaint/spec.md): `stage apply` given the objects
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
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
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
	s.answers = append(s.answers, pull(stateObjects))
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
