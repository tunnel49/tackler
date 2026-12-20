// Unit tests of the maintenance rules (spec state-maintenance, change maintenance-blocks):
// citrack.Check run on a tree's tofu/, one test per scenario of the rules' requirements.
package citrack_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/citrack"
)

// check writes files (slash path under the tree -> content) into a fresh tree and runs the
// rules on its tofu/.
func check(t *testing.T, files map[string]string) []string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	problems, err := citrack.Check(root)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return problems
}

// passes fails the test when the check found a problem.
func passes(t *testing.T, scenario string, files map[string]string) {
	t.Helper()
	if problems := check(t, files); len(problems) != 0 {
		t.Errorf("Scenario %q: the check fails:\n%s", scenario, strings.Join(problems, "\n"))
	}
}

// Scenario: Maintenance blocks, comments and blank lines are accepted
func TestMaintenanceBlocksCommentsAndBlankLinesAreAccepted(t *testing.T) {
	passes(t, "Maintenance blocks, comments and blank lines are accepted", map[string]string{
		"tofu/2-workloads/maintenance.tf": `# Renames of labels and projects.
// Another comment style.

/* A block comment
   over two lines. */

# 2026-12-14: label tackler:smoke renamed to tackler:proof
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
`,
	})
}

// fails fails the test unless the check found a problem that holds every text of want.
func fails(t *testing.T, scenario string, files map[string]string, want ...string) {
	t.Helper()
	problems := check(t, files)
	for _, p := range problems {
		all := true
		for _, w := range want {
			all = all && strings.Contains(p, w)
		}
		if all {
			return
		}
	}
	t.Errorf("Scenario %q: no problem holds %q; the check found:\n%s", scenario, want, strings.Join(problems, "\n"))
}

// Scenario: A resource in a maintenance.tf is refused
func TestAResourceInAMaintenanceTfIsRefused(t *testing.T) {
	fails(t, "A resource in a maintenance.tf is refused", map[string]string{
		"tofu/2-project-factory/maintenance.tf": `# Maintenance of stage 1.

# 2026-12-14: a resource has no place here
resource "google_folder" "extra" {
  display_name = "extra"
  parent       = "organizations/1"
}
`,
	}, "tofu/2-project-factory/maintenance.tf:4", "resource")
}

// Scenario: Any other block in a maintenance.tf is refused
func TestAnyOtherBlockInAMaintenanceTfIsRefused(t *testing.T) {
	for kind, header := range map[string]string{
		"locals":   `locals {`,
		"variable": `variable "extra" {`,
		"output":   `output "extra" {`,
		"data":     `data "google_folder" "extra" {`,
		"module":   `module "extra" {`,
	} {
		t.Run(kind, func(t *testing.T) {
			fails(t, "Any other block in a maintenance.tf is refused", map[string]string{
				"tofu/2-project-factory/maintenance.tf": "# Maintenance of stage 1.\n\n" + header + "\n  x = 1\n}\n",
			}, "tofu/2-project-factory/maintenance.tf:3", kind)
		})
	}
}

// Requirement: A maintenance.tf holds only maintenance blocks (a case found while building the
// check: a line that is neither a block, a comment nor blank)
func TestALineOutsideAnyBlockInAMaintenanceTfIsRefused(t *testing.T) {
	fails(t, "A maintenance.tf holds only maintenance blocks", map[string]string{
		"tofu/2-project-factory/maintenance.tf": "# Maintenance of stage 1.\n\nx = 1\n",
	}, "tofu/2-project-factory/maintenance.tf:3", "maintenance.tf")
}

// Scenario: A dated block is accepted
func TestADatedBlockIsAccepted(t *testing.T) {
	passes(t, "A dated block is accepted", map[string]string{
		"tofu/2-workloads/maintenance.tf": `# 2026-12-14: label tackler:smoke renamed to tackler:proof
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
`,
	})
}

// Scenario: A block without a comment is refused
func TestABlockWithoutACommentIsRefused(t *testing.T) {
	moved := "moved {\n  from = module.labels.github_label.this[\"tackler/tackler:smoke\"]\n  to   = module.labels.github_label.this[\"tackler/tackler:proof\"]\n}\n"
	for name, content := range map[string]string{
		"blank line above": "# Renames.\n# 2026-12-14: an earlier rename\n#\n# More about renames.\n\n\n" + moved,
		"nothing above":    "\n\n\n\n\n\n" + moved,
	} {
		t.Run(name, func(t *testing.T) {
			fails(t, "A block without a comment is refused", map[string]string{
				"tofu/2-workloads/maintenance.tf": content,
			}, "tofu/2-workloads/maintenance.tf:7", "# YYYY-MM-DD:")
		})
	}
	t.Run("block on the first line", func(t *testing.T) {
		fails(t, "A block without a comment is refused", map[string]string{
			"tofu/2-workloads/maintenance.tf": moved,
		}, "tofu/2-workloads/maintenance.tf:1", "# YYYY-MM-DD:")
	})
}

// Scenario: A comment without a date is refused
func TestACommentWithoutADateIsRefused(t *testing.T) {
	fails(t, "A comment without a date is refused", map[string]string{
		"tofu/2-workloads/maintenance.tf": `# Renames.

# rename tackler:smoke to tackler:proof
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
`,
	}, "tofu/2-workloads/maintenance.tf:4", "# YYYY-MM-DD:")
}

// Scenario: An impossible date is refused
func TestAnImpossibleDateIsRefused(t *testing.T) {
	for _, date := range []string{"2026-02-30", "2026-13-01"} {
		t.Run(date, func(t *testing.T) {
			fails(t, "An impossible date is refused", map[string]string{
				"tofu/2-workloads/maintenance.tf": "# " + date + `: rename
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
`,
			}, "tofu/2-workloads/maintenance.tf:2", date)
		})
	}
}

// Scenario: A date without a reason is refused
func TestADateWithoutAReasonIsRefused(t *testing.T) {
	fails(t, "A date without a reason is refused", map[string]string{
		"tofu/2-workloads/maintenance.tf": `# 2026-12-14:
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
`,
	}, "tofu/2-workloads/maintenance.tf:2", "reason is missing")
}

// Scenario: More comment lines after the dated line are accepted
func TestMoreCommentLinesAfterTheDatedLineAreAccepted(t *testing.T) {
	passes(t, "More comment lines after the dated line are accepted", map[string]string{
		"tofu/2-workloads/maintenance.tf": `# Renames.

# 2026-12-14: rename
# tackler:smoke is now tackler:proof, as the label of a proof run;
# issues keep it.
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
`,
	})
}

// lines is n lines of stage code, to put a block on a given line.
func lines(n int) string {
	return strings.Repeat("locals {}\n", n)
}

// Scenario: A moved block in another file is refused
func TestAMovedBlockInAnotherFileIsRefused(t *testing.T) {
	fails(t, "A moved block in another file is refused", map[string]string{
		"tofu/2-workloads/main.tf": lines(10) + `# 2026-12-14: rename
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
`,
	}, "tofu/2-workloads/main.tf:12", "maintenance.tf")
}

// Scenario: An import or removed block in another file is refused
func TestAnImportOrRemovedBlockInAnotherFileIsRefused(t *testing.T) {
	for kind, body := range map[string]string{
		"import":  "  to = google_folder.unit[\"weave\"]\n  id = \"folders/123\"\n",
		"removed": "  from = google_folder.unit\n  lifecycle {\n    destroy = false\n  }\n",
	} {
		t.Run(kind, func(t *testing.T) {
			fails(t, "An import or removed block in another file is refused", map[string]string{
				"tofu/2-project-factory/units.tf": lines(3) + "# 2026-12-14: adopt the folder\n" + kind + " {\n" + body + "}\n",
			}, "tofu/2-project-factory/units.tf:5", kind, "maintenance.tf")
		})
	}
}

// Scenario: A commented-out block is not a block
func TestACommentedOutBlockIsNotABlock(t *testing.T) {
	passes(t, "A commented-out block is not a block", map[string]string{
		"tofu/2-workloads/main.tf": `locals {}

# moved {
#   from = module.labels.github_label.this["tackler/tackler:smoke"]
#   to   = module.labels.github_label.this["tackler/tackler:canary"]
# }
`,
	})
}

// datedMoved is a dated moved block.
const datedMoved = `# 2026-12-14: rename tackler:smoke
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
`

// Scenario: A maintenance.tf outside a stage's code is refused
func TestAMaintenanceTfOutsideAStagesCodeIsRefused(t *testing.T) {
	for _, file := range []string{"tofu/maintenance.tf", "tofu/0-bootstrap/tests/maintenance.tf"} {
		t.Run(file, func(t *testing.T) {
			fails(t, "A maintenance.tf outside a stage's code is refused", map[string]string{
				file: datedMoved,
			}, file, "belongs in a stage or module directory")
		})
	}
}

// auditImport is tofu/2-project-factory/maintenance.tf holding a dated import block for
// google_folder.audit on line 3.
const auditImport = `
# 2026-12-14: adopt the audit folder made by hand
import {
  to = google_folder.audit
  id = "folders/456"
}
`

// auditDescription is a description of google_folder.audit with id folders/456, in the form;
// its attributes hold described-value-x.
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

// Scenario: An import in a stage's maintenance.tf is accepted
func TestAnImportInAStagesMaintenanceTfIsAccepted(t *testing.T) {
	passes(t, "An import in a stage's maintenance.tf is accepted", map[string]string{
		"tofu/2-project-factory/maintenance.tf": auditImport,
		auditDescribed:                          auditDescription,
	})
}

// Scenario: A description in its place is accepted
func TestADescriptionInItsPlaceIsAccepted(t *testing.T) {
	passes(t, "A description in its place is accepted", map[string]string{
		"tofu/2-project-factory/maintenance.tf": auditImport,
		auditDescribed:                          auditDescription,
	})
}

// Scenario: An import in a module's maintenance.tf is refused
func TestAnImportInAModulesMaintenanceTfIsRefused(t *testing.T) {
	fails(t, "An import in a module's maintenance.tf is refused", map[string]string{
		"tofu/2-workloads/modules/labels/maintenance.tf": `# 2026-12-14: adopt a label made by hand
import {
  to = github_label.this["tackler/tackler:proof"]
  id = "tackler:tackler:proof"
}
`,
	}, "tofu/2-workloads/modules/labels/maintenance.tf:2", "import blocks belong in the stage's own directory")
}

// Scenario: A moved block in a module's maintenance.tf is accepted
func TestAMovedBlockInAModulesMaintenanceTfIsAccepted(t *testing.T) {
	passes(t, "A moved block in a module's maintenance.tf is accepted", map[string]string{
		"tofu/2-workloads/modules/labels/maintenance.tf": `# 2026-12-14: rename tackler:smoke
moved {
  from = github_label.this["tackler/tackler:smoke"]
  to   = github_label.this["tackler/tackler:proof"]
}
`,
	})
}

// Scenario: A removed block that forgets is accepted
func TestARemovedBlockThatForgetsIsAccepted(t *testing.T) {
	for name, lifecycle := range map[string]string{
		"one line":  "  lifecycle { destroy = false }\n",
		"its lines": "  lifecycle {\n    destroy = false\n  }\n",
	} {
		t.Run(name, func(t *testing.T) {
			passes(t, "A removed block that forgets is accepted", map[string]string{
				"tofu/2-project-factory/maintenance.tf": "# 2026-12-14: weave's folder is managed by hand from now on\nremoved {\n  from = google_folder.unit\n" + lifecycle + "}\n",
			})
		})
	}
}

// Scenario: A removed block without its lifecycle is refused
func TestARemovedBlockWithoutItsLifecycleIsRefused(t *testing.T) {
	fails(t, "A removed block without its lifecycle is refused", map[string]string{
		"tofu/2-project-factory/maintenance.tf": "\n# 2026-12-14: weave's folder is managed by hand from now on\nremoved {\n  from = google_folder.unit\n}\n",
	}, "tofu/2-project-factory/maintenance.tf:3", "destroy = false")
}

// Scenario: A removed block that destroys is refused
func TestARemovedBlockThatDestroysIsRefused(t *testing.T) {
	fails(t, "A removed block that destroys is refused", map[string]string{
		"tofu/2-project-factory/maintenance.tf": "# 2026-12-14: weave's folder goes\nremoved {\n  from = google_folder.unit\n  lifecycle { destroy = true }\n}\n",
	}, "tofu/2-project-factory/maintenance.tf:2", "destroy = false")
}

// Scenario: A description in the wrong place or with the wrong name is refused
func TestADescriptionInTheWrongPlaceOrWithTheWrongNameIsRefused(t *testing.T) {
	for _, file := range []string{
		"tofu/2-workloads/modules/labels/imports/2026-12-14-audit-folder.json",
		"tofu/2-project-factory/imports/audit-folder.json",
		"tofu/2-project-factory/imports/2026-02-30-audit-folder.json",
		"tofu/2-project-factory/imports/2026-12-14-audit-folder.yaml",
	} {
		t.Run(file, func(t *testing.T) {
			fails(t, "A description in the wrong place or with the wrong name is refused", map[string]string{
				"tofu/2-project-factory/maintenance.tf": auditImport,
				file:                                    auditDescription,
			}, file)
		})
	}
}

// Scenario: A description not in the form is refused
func TestADescriptionNotInTheFormIsRefused(t *testing.T) {
	for name, content := range map[string]string{
		"not JSON":       "to = google_folder.audit\n",
		"no provider":    strings.Replace(auditDescription, `"provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",`, "", 1),
		"an extra key":   strings.Replace(auditDescription, `"schema_version": 0,`, `"schema_version": 0, "notes": "made by hand",`, 1),
		"to not literal": strings.Replace(auditDescription, `"to": "google_folder.audit"`, `"to": "google_folder.audit[*]"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if content == auditDescription {
				t.Fatal("the case doesn't change the description")
			}
			fails(t, "A description not in the form is refused", map[string]string{
				"tofu/2-project-factory/maintenance.tf": auditImport,
				auditDescribed:                          content,
			}, auditDescribed)
		})
	}
}

// Scenario: An import block without a description
func TestAnImportBlockWithoutADescription(t *testing.T) {
	fails(t, "An import block without a description", map[string]string{
		"tofu/2-project-factory/maintenance.tf": auditImport,
	}, "tofu/2-project-factory/maintenance.tf:3", "google_folder.audit", "description")
}

// Scenario: A description without an import block
func TestADescriptionWithoutAnImportBlock(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"no block": {
			"tofu/2-project-factory/maintenance.tf": "# State maintenance of stage 1.\n",
			auditDescribed:                          auditDescription,
		},
		"the block in another stage": {
			"tofu/2-workloads/maintenance.tf": auditImport,
			auditDescribed:                    auditDescription,
		},
	} {
		t.Run(name, func(t *testing.T) {
			fails(t, "A description without an import block", files, auditDescribed, "google_folder.audit")
		})
	}
}

// Scenario: A description with another ID
func TestADescriptionWithAnotherID(t *testing.T) {
	for name, maintenance := range map[string]string{
		"another literal": auditImport,
		"var.audit_id":    strings.Replace(auditImport, `id = "folders/456"`, "id = var.audit_id", 1),
	} {
		t.Run(name, func(t *testing.T) {
			description := auditDescription
			if name == "another literal" {
				description = strings.Replace(auditDescription, `"id": "folders/456"`, `"id": "folders/789"`, 1)
			}
			fails(t, "A description with another ID", map[string]string{
				"tofu/2-project-factory/maintenance.tf": maintenance,
				auditDescribed:                          description,
			}, auditDescribed, "tofu/2-project-factory/maintenance.tf:3", "id")
		})
	}
}

// Scenario: Two descriptions of one object
func TestTwoDescriptionsOfOneObject(t *testing.T) {
	fails(t, "Two descriptions of one object", map[string]string{
		"tofu/2-project-factory/maintenance.tf":                auditImport,
		auditDescribed:                                         auditDescription,
		"tofu/2-project-factory/imports/2026-12-15-audit.json": auditDescription,
	}, auditDescribed, "tofu/2-project-factory/imports/2026-12-15-audit.json", "google_folder.audit")
}
