// Behaviour tests for Apply's push of the sign-in image (openspec/changes/signin-deploy/specs/
// stage-apply/spec.md, "Apply pushes the image the agreed plan deploys, before applying", and
// object-writes' "A manifest is pushed by digest, never by tag"). They call stage.Main
// in-process as the other Apply tests do, with a stand-in Artifact Registry
// (internal/testsupport/registry) as the registry every image request goes to.
package behaviour_test

import (
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/registry"
)

// noRegistryRequests checks that the stand-in registry got no request.
func noRegistryRequests(t *testing.T, reg *registry.Server) {
	t.Helper()
	if rs := reg.Requests(); len(rs) > 0 {
		t.Errorf("the registry got %d requests, want none: %v", len(rs), rs)
	}
}

// Scenario: A plan that deploys no image pushes nothing
func TestAPlanThatDeploysNoImagePushesNothing(t *testing.T) {
	t.Run("stage 2, a label only", func(t *testing.T) {
		reg := registry.New(t)
		res := startStage2(t, stage2{registry: reg.URL()})
		wantStage2Applied(t, res)
		noRegistryRequests(t, reg)
	})
	t.Run("stage 1", func(t *testing.T) {
		reg := registry.New(t)
		res := startApply(t, apply{registry: reg.URL()})
		wantApplied(t, res)
		noRegistryRequests(t, reg)
	})
}
