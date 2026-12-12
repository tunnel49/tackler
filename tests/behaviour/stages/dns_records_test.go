// Behaviour tests for stage 2's DNS at Gandi, one per scenario of the dns-records spec
// (openspec/changes/stage-2-dns-records/specs/dns-records/spec.md). Each runs the scenario's
// .tftest.hcl in tests/behaviour/stages/2-workloads/ with stand-in providers, as stages_test.go
// describes.
package stages_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Requirement: Stage 2 makes each listed record set

// Scenario: Main's configuration manages no zone
// (The plan succeeds, and the one object it adds is the repository's label: no record set, no
// marker.)
func TestMainsConfigurationManagesNoZone(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "Main's configuration manages no zone",
		stage:   "2-workloads",
		file:    "main-dns-no-zone.tftest.hcl",
		planRun: "mains_configuration_manages_no_zone",
		want: []string{
			`# module.labels.github_label.this["tackler/tackler:smoke"] will be created`,
			"Plan: 1 to add, 0 to change, 0 to destroy.",
		},
	})
}

// Requirement: The Gandi provider is pinned

// Scenario: The provider's version is exact and locked
func TestTheProvidersVersionIsExactAndLocked(t *testing.T) {
	t.Parallel()
	// THEN the code requires go-gandi/gandi with the version constraint 2.3.0 and nothing looser.
	var required []string
	for _, f := range readStage(t, "2-workloads") {
		code := strings.Join(f.lines, "\n")
		for _, m := range providerRequirement.FindAllStringSubmatch(code, -1) {
			if attr(m[1], "source") != `"go-gandi/gandi"` {
				continue
			}
			// A module may leave the version to the stage (no constraint); any constraint given
			// is exactly 2.3.0, and the stage's own requirement must give it.
			got := strings.TrimSpace(strings.SplitN(attr(m[1], "version"), "#", 2)[0])
			if got == "" && strings.Contains(f.path, "/modules/") {
				continue
			}
			required = append(required, f.path)
			if got != `"2.3.0"` {
				t.Errorf("%s requires go-gandi/gandi with the version constraint %s, want exactly \"2.3.0\"", f.path, got)
			}
		}
	}
	if len(required) == 0 {
		t.Fatal("tofu/2-workloads/ does not require go-gandi/gandi with a version")
	}

	// AND its dependency lock names registry.opentofu.org/go-gandi/gandi at 2.3.0, with at least
	// one hash.
	lock, err := os.ReadFile(filepath.Join(stageDir(t, "2-workloads"), ".terraform.lock.hcl"))
	if err != nil {
		t.Fatalf("tofu/2-workloads/ has no dependency lock: %v", err)
	}
	m := regexp.MustCompile(`(?s)provider "registry\.opentofu\.org/go-gandi/gandi" \{(.*?)\n\}`).FindSubmatch(lock)
	if m == nil {
		t.Fatalf("the dependency lock does not name registry.opentofu.org/go-gandi/gandi:\n%s", lock)
	}
	if got := attr(string(m[1]), "version"); got != `"2.3.0"` {
		t.Errorf("the dependency lock names go-gandi/gandi at version %s, want \"2.3.0\"", got)
	}
	if !regexp.MustCompile(`"(h1|zh):[^"]+"`).Match(m[1]) {
		t.Errorf("the dependency lock holds no hash for go-gandi/gandi:\n%s", m[0])
	}
}

// providerRequirement is one entry of a required_providers block: its body.
var providerRequirement = regexp.MustCompile(`(?m)^\s*[a-z][a-z0-9_-]*\s*=\s*\{([^{}]*)\}`)
