package githubprovider_test

import (
	"strings"
	"testing"
)

// Scenario: An import of a label fails
func TestAnImportOfALabelFails(t *testing.T) {
	// The label configuration with smoke's label made bug as the fake holds it, and an import
	// block that takes bug into github_label.smoke: an import that worked would plan no change,
	// so only the provider's refusal fails the plan.
	resource := `resource "github_label" "smoke" {
  repository  = "tackler"
  name        = "tackler:smoke"
  color       = "0e8a16"
  description = "Proves the path"
}`
	bug := `import {
  to = github_label.smoke
  id = "tackler/bug"
}

resource "github_label" "smoke" {
  repository = "tackler"
  name       = "bug"
  color      = "d73a4a"
}`
	configuration := strings.Replace(labelConfiguration, resource, bug, 1)
	if configuration == labelConfiguration {
		t.Fatal("the label configuration has no smoke resource to replace")
	}
	api := newAPI(t)
	w := newWorkDir(t, configuration).at(api)
	w.must("init", "-input=false")

	out, code := w.tofu("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan with an import block exited 0, want a failure:\n%s", out)
	}
	// A failed first plan may leave no state file at all, which holds no github_label either.
	state, code := w.tofu("state", "list")
	if code != 0 && !strings.Contains(state, "No state file was found") {
		t.Fatalf("tofu state list exited %d:\n%s", code, state)
	}
	if code == 0 && strings.Contains(state, "github_label") {
		t.Errorf("the state lists %q, want no github_label", state)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}
