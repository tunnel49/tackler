// Behaviour tests for the stage-apply requirement "A later stage's state is looked for and
// started at its own place" (openspec/changes/stage-0-state-to-iac-org): stage 0's Apply looks
// for each later stage's state where the stage names it, as the stage's own read-write account.
package behaviour_test

import (
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

const (
	pfOnlyPlace = `{"bucket": "iac-stage-state", "prefix": "2-project-factory", "accounts": "iac-pf"}` + "\n"
)

// Scenario: A later stage's missing state is started at its own place
func TestALaterStagesMissingStateIsStartedAtItsOwnPlace(t *testing.T) {
	files := map[string]string{"tofu/2-project-factory/main.tf": applyMainTF, placeFile: pfOnlyPlace}
	res := startStage0ApplyWith(t, nil, files, []fakecli.Rule{
		bucketListing,
		fakecli.Prefix(fakecli.Answer{Stdout: pfNewRWTok + "\n"}, "gcloud", impersonate(pfNewRW)...),
		fakecli.Prefix(fakecli.Answer{Stderr: newMissing, Exit: 1}, "gcloud", "storage", "objects", "describe", newObject),
		fakecli.Prefix(fakecli.Answer{}, "tofu", "init"),
		fakecli.Prefix(fakecli.Answer{Stdout: "Apply complete! Resources: 0 added, 0 changed, 0 destroyed.\n"}, "tofu", "apply", "-input=false", "-no-color", "-auto-approve"),
	})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	read := false
	for _, c := range res.Calls {
		if c.Is("gcloud", "storage", "objects", "describe", newObject) {
			read = true
			if !slices.Contains(c.Args, "--impersonate-service-account="+pfNewRW) {
				t.Errorf("%s doesn't read the state as %s", c.Line(), pfNewRW)
			}
		}
	}
	if !read {
		t.Errorf("the state at %s was not looked for; calls:\n%s", newObject, callList(res))
	}
	started := startCalls(res, pfStage)
	var inits, applied int
	for _, c := range started {
		switch c.Args[0] {
		case "init":
			inits++
			if !slices.Contains(c.Args, "-backend-config=bucket="+newBucket) {
				t.Errorf("%s doesn't name the bucket %s", c.Line(), newBucket)
			}
		case "apply":
			applied++
		}
		if v, _ := c.Getenv("GOOGLE_OAUTH_ACCESS_TOKEN"); v != pfNewRWTok {
			t.Errorf("%s acts with %q, want %s's token", c.Line(), v, pfNewRW)
		}
	}
	if inits != 1 || applied != 1 {
		t.Errorf("the state of %s was started with %d inits and %d applies, want one each; calls:\n%s", pfStage, inits, applied, callList(res))
	}
}

// Scenario: A state still at the place it moves from is left alone
func TestAStateStillAtThePlaceItMovesFromIsLeftAlone(t *testing.T) {
	files := map[string]string{"tofu/2-project-factory/main.tf": applyMainTF, placeFile: movePlace}
	res := startStage0ApplyWith(t, nil, files, []fakecli.Rule{
		bucketListing,
		fakecli.Prefix(fakecli.Answer{Stdout: pfNewRWTok + "\n"}, "gcloud", impersonate(pfNewRW)...),
		fakecli.Prefix(fakecli.Answer{Stdout: pfOldRWTok + "\n"}, "gcloud", impersonate(pfOldRW)...),
		fakecli.Prefix(fakecli.Answer{Stderr: newMissing, Exit: 1}, "gcloud", "storage", "objects", "describe", newObject),
		fakecli.Prefix(fakecli.Answer{Stdout: oldGen + "\n"}, "gcloud", "storage", "objects", "describe", oldObject),
	})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	if started := startCalls(res, pfStage); len(started) > 0 {
		t.Errorf("a state is started: %s", started[0].Line())
	}
	read := false
	for _, c := range res.Calls {
		if c.Is("gcloud", "storage", "objects", "describe", oldObject) {
			read = true
		}
	}
	if !read {
		t.Errorf("the state at the place it moves from, %s, was not looked for; calls:\n%s", oldObject, callList(res))
	}
}

// Scenario: Stage 0 at its own place finds the later stages' states
func TestStage0AtItsOwnPlaceFindsTheLaterStagesStates(t *testing.T) {
	const orgRW = "iac-org-rw@example-seed.iam.gserviceaccount.com"
	files := map[string]string{
		"tofu/0-bootstrap/state-place.json": `{"bucket": "iac-org-state", "prefix": "0-org-setup", "accounts": "iac-org"}` + "\n",
		"tofu/2-project-factory/main.tf":    applyMainTF,
		placeFile:                           pfOnlyPlace,
		"tofu/2-workloads/main.tf":          applyMainTF,
	}
	res := startStage0ApplyWith(t, nil, files, append([]fakecli.Rule{
		bucketListing,
		fakecli.Prefix(fakecli.Answer{Stdout: "ya29.token-iac-org-rw\n"}, "gcloud", impersonate(orgRW)...),
		fakecli.Prefix(fakecli.Answer{Stdout: pfNewRWTok + "\n"}, "gcloud", impersonate(pfNewRW)...),
	}, laterRWTokens()...))
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range res.Calls {
		if c.Is("gcloud", "storage", "objects", "describe") && slices.Contains(c.Args, "--impersonate-service-account="+orgRW) &&
			!slices.Contains(c.Args, "gs://t49-orgxyz/0-org-setup/default.tfstate") {
			t.Errorf("a later stage's state is read as %s: %s", orgRW, c.Line())
		}
	}
	for _, prefix := range []string{pfStage, "2-workloads"} {
		if started := startCalls(res, prefix); len(started) > 0 {
			t.Errorf("a state is started: %s", started[0].Line())
		}
	}
}
