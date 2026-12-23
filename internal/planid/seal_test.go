package planid_test

// Unit tests of the seal (design.md Decisions 2 and 3; tasks.md 2.3).

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
)

const tree1 = "bbbbccccddddeeeeffff00001111222233334444" // the planned checkout's git tree

// Scenario: The stage to apply is sealed
func TestSealedPaths(t *testing.T) {
	for path, want := range map[string]bool{
		"plan-meta.json":                                 true,
		"2-project-factory/plan.tfplan":                  true,
		"2-project-factory/.terraform.lock.hcl":          true,
		"2-project-factory/.terraform/providers/a/b":     true,
		"2-project-factory/.terraform/terraform.tfstate": true,
		"2-project-factory/main.tf":                      false,
		"2-project-factory/left-out.json":                false,
		"2-project-factory/.terraform":                   false,
		"2-project-factory/.terraform/":                  false,
		"0-org-setup/plan.tfplan":                        false,
		"README.md":                                      false,
		"2-project-factory/sub/plan.tfplan":              false,
		"2-project-factory/.terraform.lock.hcl/x":        false,
		"2-project-factory/.terraform/../main.tf":        false,
		"2-project-factory/.terraform/./x":               false,
		"2-project-factory/.terraform//x":                false,
		"x/../2-project-factory/plan.tfplan":             false,
		"2-project-factory/plan.tfplan/":                 false,
		"/2-project-factory/plan.tfplan":                 false,
	} {
		if got := planid.Sealed("2-project-factory", path); got != want {
			t.Errorf("Sealed(2-project-factory, %q) = %v, want %v", path, got, want)
		}
	}
}

// Scenario: The modules left out are sealed for Apply (stage 2's record of the modules left
// out is part of its seal, and of no other stage's).
func TestSealedPathsOfStage2(t *testing.T) {
	for path, want := range map[string]bool{
		"2-github/left-out.json":   true,
		"2-github/plan.tfplan":     true,
		"2-github/left-out.json/x": false,
		"left-out.json":            false,
	} {
		if got := planid.Sealed("2-github", path); got != want {
			t.Errorf("Sealed(2-github, %q) = %v, want %v", path, got, want)
		}
	}
}

// Scenario: The modules left out are sealed for Apply (the seal writes the files it is given
// beside the stage's, and the plan ID covers them).
func TestSealWritesTheFilesItIsGiven(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"tofu/2-github/plan.tfplan": "plan"})
	r := record()
	r.Stage = "2-github"
	dst := filepath.Join(root, "sealed-plan")
	without, err := planid.Seal(dst, filepath.Join(root, "tofu/2-github"), "feature", r)
	if err != nil {
		t.Fatal(err)
	}
	with, err := planid.Seal(dst, filepath.Join(root, "tofu/2-github"), "feature", r, planid.File{Path: planid.LeftOutName, Content: []byte("[]\n")})
	if err != nil {
		t.Fatal(err)
	}
	if got := tree(t, dst)["2-github/"+planid.LeftOutName]; got != "[]\n" {
		t.Errorf("sealed %s = %q", planid.LeftOutName, got)
	}
	if with == without {
		t.Errorf("the plan ID %s doesn't change with the file", with)
	}
}

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			t.Errorf("%s is not a regular file", p)
		}
		data, err := os.ReadFile(p)
		rel, _ := filepath.Rel(root, p)
		out[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func record() planid.Record {
	return planid.Record{RunID: "555", TreeSHA: tree1, Stage: "2-project-factory", StateGeneration: "1700000000000002", Modules: []string{"labels", "repos"}}
}

// Scenario: The stage to apply is sealed
func TestSealCopiesOnlyTheStagesSealedFiles(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"tofu/2-project-factory/plan.tfplan":                   "plan",
		"tofu/2-project-factory/.terraform.lock.hcl":           "lock",
		"tofu/2-project-factory/.terraform/providers/p/binary": "binary",
		"tofu/2-project-factory/.terraform/terraform.tfstate":  "backend",
		"tofu/2-project-factory/main.tf":                       "config",
		"tofu/2-project-factory/sub/plan.tfplan":               "other",
		"tofu/0-org-setup/plan.tfplan":                         "plan 0",
		"tofu/0-org-setup/.terraform/providers/p/bin0":         "binary 0",
	})
	dst := filepath.Join(root, "sealed-plan")
	if _, err := planid.Seal(dst, filepath.Join(root, "tofu/2-project-factory"), "feature", record()); err != nil {
		t.Fatal(err)
	}
	got := tree(t, dst)
	delete(got, "plan-meta.json")
	want := map[string]string{
		"2-project-factory/plan.tfplan":                   "plan",
		"2-project-factory/.terraform.lock.hcl":           "lock",
		"2-project-factory/.terraform/providers/p/binary": "binary",
		"2-project-factory/.terraform/terraform.tfstate":  "backend",
	}
	if len(got) != len(want) {
		t.Errorf("sealed %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

// Scenario: The stage to apply is sealed
func TestSealNeedsOnlyTheSavedPlan(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"tofu/2-project-factory/plan.tfplan": "plan"})
	dst := filepath.Join(root, "sealed-plan")
	if _, err := planid.Seal(dst, filepath.Join(root, "tofu/2-project-factory"), "feature", record()); err != nil {
		t.Fatal(err)
	}
	got := tree(t, dst)
	if len(got) != 2 || got["2-project-factory/plan.tfplan"] != "plan" {
		t.Errorf("sealed %v", got)
	}

	write(t, root, map[string]string{"tofu/2-github/main.tf": "config"})
	if _, err := planid.Seal(dst, filepath.Join(root, "tofu/2-github"), "feature", record()); err == nil {
		t.Errorf("a stage without a saved plan was sealed")
	}
}

// Scenario: The stage to apply is sealed (OpenTofu's plugin cache can link providers)
func TestSealFollowsLinks(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"tofu/2-project-factory/plan.tfplan":   "plan",
		"cache/registry/p/binary":              "cached binary",
		"cache/lock":                           "cached lock",
		"tofu/2-project-factory/.terraform/xx": "x",
	})
	stage := filepath.Join(root, "tofu/2-project-factory")
	if err := os.Symlink(filepath.Join(root, "cache/registry"), filepath.Join(stage, ".terraform/providers")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "cache/lock"), filepath.Join(stage, ".terraform.lock.hcl")); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(root, "sealed-plan")
	if _, err := planid.Seal(dst, stage, "feature", record()); err != nil {
		t.Fatal(err)
	}
	got := tree(t, dst)
	if got["2-project-factory/.terraform/providers/p/binary"] != "cached binary" || got["2-project-factory/.terraform.lock.hcl"] != "cached lock" {
		t.Errorf("sealed %v", got)
	}
}

// Scenario: The record tells Apply what was planned
func TestSealWritesTheRecord(t *testing.T) {
	for name, tc := range map[string]struct {
		modules, untaint []string
		imports          []planid.Import
		want             string
	}{
		"objects to import": {nil, nil, []planid.Import{{To: "google_cloud_run_v2_service.tackler", ID: "projects/p/locations/l/services/tackler",
			Description: "tofu/2-github/imports/2026-12-14-signin-service.json", SHA256: strings.Repeat("ab", 32)}}, `{
  "run_id": "555",
  "tree_sha": "bbbbccccddddeeeeffff00001111222233334444",
  "stage": "2-project-factory",
  "state_generation": "1700000000000002",
  "modules": [],
  "untaint": [],
  "imports": [
    {
      "to": "google_cloud_run_v2_service.tackler",
      "id": "projects/p/locations/l/services/tackler",
      "description": "tofu/2-github/imports/2026-12-14-signin-service.json",
      "sha256": "` + strings.Repeat("ab", 32) + `"
    }
  ]
}
`},
		"modules": {[]string{"labels", "repos"}, nil, nil, `{
  "run_id": "555",
  "tree_sha": "bbbbccccddddeeeeffff00001111222233334444",
  "stage": "2-project-factory",
  "state_generation": "1700000000000002",
  "modules": [
    "labels",
    "repos"
  ],
  "untaint": [],
  "imports": []
}
`},
		"objects to untaint": {nil, []string{"google_cloud_run_v2_service.tackler", `module.labels.github_label.this["tackler/bug"]`}, nil, `{
  "run_id": "555",
  "tree_sha": "bbbbccccddddeeeeffff00001111222233334444",
  "stage": "2-project-factory",
  "state_generation": "1700000000000002",
  "modules": [],
  "untaint": [
    "google_cloud_run_v2_service.tackler",
    "module.labels.github_label.this[\"tackler/bug\"]"
  ],
  "imports": []
}
`},
		"no modules": {nil, nil, nil, `{
  "run_id": "555",
  "tree_sha": "bbbbccccddddeeeeffff00001111222233334444",
  "stage": "2-project-factory",
  "state_generation": "1700000000000002",
  "modules": [],
  "untaint": [],
  "imports": []
}
`},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, map[string]string{"tofu/2-project-factory/plan.tfplan": "plan"})
			r := record()
			r.Modules = tc.modules
			r.Untaint = tc.untaint
			r.Imports = tc.imports
			dst := filepath.Join(root, "sealed-plan")
			if _, err := planid.Seal(dst, filepath.Join(root, "tofu/2-project-factory"), "feature", r); err != nil {
				t.Fatal(err)
			}
			if got := tree(t, dst)["plan-meta.json"]; got != tc.want {
				t.Errorf("record:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

// Scenario: The plan ID on the run page
func TestSealGivesTheRunAndTheHashOfWhatItWrote(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"tofu/2-project-factory/plan.tfplan":            "plan",
		"tofu/2-project-factory/.terraform/providers/x": "bin",
		"sealed-plan/stale.txt":                         "stale",
		"sealed-plan/0-org-setup/plan.tfplan":           "stale",
	})
	dst := filepath.Join(root, "sealed-plan")
	id, err := planid.Seal(dst, filepath.Join(root, "tofu/2-project-factory"), "feature", record())
	if err != nil {
		t.Fatal(err)
	}
	names := slices.Sorted(func(yield func(string) bool) {
		for k := range tree(t, dst) {
			if !yield(k) {
				return
			}
		}
	})
	if strings.Join(names, " ") != "2-project-factory/.terraform/providers/x 2-project-factory/plan.tfplan plan-meta.json" {
		t.Errorf("sealed-plan/ holds %v", names)
	}
	hash, err := planid.HashDir(dst)
	if err != nil {
		t.Fatal(err)
	}
	if id.Branch != "feature" || id.Run != "555" || id.Hash != hash {
		t.Errorf("id %v, want feature:555:%s", id, hash)
	}
}
