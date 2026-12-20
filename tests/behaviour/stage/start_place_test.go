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
