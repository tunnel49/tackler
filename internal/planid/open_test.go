package planid_test

// Unit tests of `open` (design.md Decision 6, plan-id open's nine steps; tasks.md 2.5). Each
// test runs in its own working directory, as the command does.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
)

const goodRecord = `{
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
`

const providerBin = "2-project-factory/.terraform/providers/registry.opentofu.org/hashicorp/google/6.0.0/linux_amd64/terraform-provider-google_v6.0.0"

// fetched are the files of a good sealed plan of stage 2-project-factory.
func fetched() map[string]string {
	return map[string]string{
		"plan-meta.json":                                 goodRecord,
		"2-project-factory/plan.tfplan":                  "plan",
		"2-project-factory/.terraform.lock.hcl":          "lock",
		providerBin:                                      "binary",
		"2-project-factory/.terraform/terraform.tfstate": "backend",
	}
}

// openDir makes a working directory with tofu/2-project-factory/main.tf and fetched/ holding files,
// changed by change, and returns the plan ID of what fetched/ holds.
func openDir(t *testing.T, files map[string]string, change func(dir string)) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	write(t, dir, map[string]string{"tofu/2-project-factory/main.tf": "config"})
	write(t, filepath.Join(dir, "fetched"), files)
	if change != nil {
		change(dir)
	}
	if _, err := os.Stat(filepath.Join(dir, "fetched")); err != nil {
		return "main:555:0123456789abcdef"
	}
	hash, err := planid.HashDir(filepath.Join(dir, "fetched"))
	if err != nil {
		t.Fatal(err)
	}
	return "main:555:" + hash
}

// untouched checks that tofu/ holds only main.tf.
func untouched(t *testing.T) {
	t.Helper()
	if got := tree(t, "tofu"); len(got) != 1 || got["2-project-factory/main.tf"] != "config" {
		t.Errorf("tofu/ holds %v", got)
	}
}

func refusedWith(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Errorf("got %v, want %s", err, want)
	}
	untouched(t)
}

func with(files map[string]string, kv ...string) map[string]string {
	for i := 0; i < len(kv); i += 2 {
		files[kv[i]] = kv[i+1]
	}
	return files
}

// Scenario: A sealed plan is opened; Outputs of an opened plan
func TestOpenReportsTheRecord(t *testing.T) {
	id := openDir(t, fetched(), nil)
	r, err := planid.Open("", "fetched", " "+strings.ToUpper(id)+"\n", tree1)
	if err != nil {
		t.Fatal(err)
	}
	if r.Stage != "2-project-factory" || r.StateGeneration != "1700000000000002" || strings.Join(r.Modules, ",") != "labels,repos" ||
		r.RunID != "555" || r.TreeSHA != tree1 {
		t.Errorf("%+v", r)
	}
}

// Scenario: The sealed files are laid over the checkout
func TestOpenLaysTheFilesOverTheCheckout(t *testing.T) {
	id := openDir(t, fetched(), func(dir string) {
		write(t, dir, map[string]string{"tofu/2-project-factory/.terraform.lock.hcl": "checked-in lock"})
		if err := os.Chmod(filepath.Join(dir, "tofu/2-project-factory/.terraform.lock.hcl"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dir, "fetched/2-project-factory/.terraform/modules"), 0o755); err != nil {
			t.Fatal(err)
		}
	})
	if _, err := planid.Open("", "fetched", id, tree1); err != nil {
		t.Fatal(err)
	}
	got := tree(t, "tofu")
	want := map[string]string{"2-project-factory/main.tf": "config"}
	for k, v := range fetched() {
		if k != "plan-meta.json" {
			want[k] = v
		}
	}
	if len(got) != len(want) {
		t.Errorf("tofu/ holds %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("tofu/%s = %q, want %q", k, got[k], v)
		}
	}
	if _, err := os.Stat("tofu/2-project-factory/.terraform/modules"); err == nil {
		t.Errorf("an empty directory was placed")
	}
	for name, mode := range map[string]os.FileMode{
		"2-project-factory/plan.tfplan":                  0o644,
		"2-project-factory/.terraform.lock.hcl":          0o644,
		"2-project-factory/.terraform/terraform.tfstate": 0o644,
		providerBin: 0o755,
	} {
		st, err := os.Stat(filepath.Join("tofu", name))
		if err != nil || st.Mode().Perm() != mode {
			t.Errorf("tofu/%s: mode %v, want %v (%v)", name, st.Mode().Perm(), mode, err)
		}
	}
}

// Scenarios of "A refused plan tells Apply nothing" and the order of open's steps
func TestOpenRefusesAtTheFirstFailingStep(t *testing.T) {
	cases := map[string]struct {
		files  map[string]string
		change func(dir string)
		id     func(id string) string
		sha    string
		want   string
	}{
		"1 before 2: not a plan ID, no directory": {
			change: func(dir string) { os.RemoveAll(filepath.Join(dir, "fetched")) },
			id:     func(string) string { return "yes" },
			want:   `"yes" is not a plan ID: a plan ID is <branch>:<run number>:<16 hex digits>, as the Plan run's page shows it`,
		},
		"2: no directory": {
			change: func(dir string) { os.RemoveAll(filepath.Join(dir, "fetched")) },
			want:   "fetched holds no sealed plan",
		},
		"2: empty directory": {
			change: func(dir string) {
				os.RemoveAll(filepath.Join(dir, "fetched"))
				os.Mkdir(filepath.Join(dir, "fetched"), 0o755)
			},
			want: "fetched holds no sealed plan",
		},
		"2: a link to a directory": {
			change: func(dir string) {
				os.Rename(filepath.Join(dir, "fetched"), filepath.Join(dir, "elsewhere"))
				os.Symlink(filepath.Join(dir, "elsewhere"), filepath.Join(dir, "fetched"))
			},
			want: "fetched holds no sealed plan",
		},
		"3 before 4: a file outside the seal": {
			files: with(fetched(), "2-project-factory/main.tf", "x"),
			id:    func(string) string { return "main:555:0000000000000000" },
			want:  "2-project-factory/main.tf is not part of the sealed plan",
		},
		"3: a file of another stage": {
			files: with(fetched(), "0-org-setup/plan.tfplan", "x"),
			want:  "0-org-setup/plan.tfplan is not part of the sealed plan",
		},
		"3: an empty directory outside the stage": {
			change: func(dir string) { os.MkdirAll(filepath.Join(dir, "fetched/0-org-setup/x"), 0o755) },
			want:   "0-org-setup/x is not part of the sealed plan",
		},
		"3: a file at the top": {
			files: with(fetched(), "README.md", "x"),
			want:  "README.md is not part of the sealed plan",
		},
		"3: a link": {
			change: func(dir string) {
				p := filepath.Join(dir, "fetched/2-project-factory/plan.tfplan")
				os.Remove(p)
				write(t, dir, map[string]string{"elsewhere/plan.tfplan": "plan"})
				os.Symlink(filepath.Join(dir, "elsewhere/plan.tfplan"), p)
			},
			want: "2-project-factory/plan.tfplan is not part of the sealed plan",
		},
		"3: a link to a directory": {
			change: func(dir string) {
				os.Symlink(filepath.Join(dir, "tofu"), filepath.Join(dir, "fetched/2-project-factory/.terraform/linked"))
			},
			want: "2-project-factory/.terraform/linked is not part of the sealed plan",
		},
		"3: no record": {
			change: func(dir string) { os.Remove(filepath.Join(dir, "fetched/plan-meta.json")) },
			want:   "the record of the sealed plan is malformed",
		},
		"4 before 5: another hash, a malformed record": {
			files: with(fetched(), "plan-meta.json", `{"stage":"2-project-factory","extra":1}`),
			id:    func(string) string { return "main:555:0000000000000000" },
			want:  "the files of plan run 555 don't match plan ID main:555:0000000000000000: apply only a plan ID that a Plan run showed",
		},
		"5 before 6: a malformed record of another run": {
			files: with(fetched(), "plan-meta.json", strings.Replace(strings.Replace(goodRecord, `"555"`, `"556"`, 1), "labels", "Labels", 1)),
			want:  "the record of the sealed plan is malformed",
		},
		"6: another run": {
			id:   func(id string) string { return strings.Replace(id, ":555:", ":556:", 1) },
			want: "the sealed plan is of run 555, not 556",
		},
		"6: other files": {
			sha:  otherTree,
			want: "the sealed plan was planned from files bbbbccccdddd, main now has 222233334444: run Setup · Plan again",
		},
		"6 before 7: other files, no stage directory": {
			change: func(dir string) { os.RemoveAll(filepath.Join(dir, "tofu")) },
			sha:    otherTree,
			want:   "the sealed plan was planned from files bbbbccccdddd, main now has 222233334444: run Setup · Plan again",
		},
		"7: no stage directory": {
			files: with(fetched(), "plan-meta.json", strings.Replace(goodRecord, "2-project-factory", "2-github", 1),
				"2-github/plan.tfplan", "plan"),
			change: func(dir string) {
				for _, f := range []string{"2-project-factory/plan.tfplan", "2-project-factory/.terraform.lock.hcl", providerBin, "2-project-factory/.terraform/terraform.tfstate"} {
					os.Remove(filepath.Join(dir, "fetched", f))
				}
				os.RemoveAll(filepath.Join(dir, "fetched/2-project-factory"))
			},
			want: "unknown stage 2-github",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			files := tc.files
			if files == nil {
				files = fetched()
			}
			id := openDir(t, files, tc.change)
			if tc.id != nil {
				id = tc.id(id)
			}
			sha := tree1
			if tc.sha != "" {
				sha = tc.sha
			}
			_, err := planid.Open("", "fetched", id, sha)
			if name == "6 before 7: other files, no stage directory" {
				if err == nil || err.Error() != tc.want {
					t.Errorf("got %v, want %s", err, tc.want)
				}
				return
			}
			refusedWith(t, err, tc.want)
		})
	}
}

// Scenario: A refused open reports and places nothing (the record is read strictly)
func TestOpenReadsTheRecordStrictly(t *testing.T) {
	bad := map[string]string{
		"unknown field":    strings.Replace(goodRecord, `"stage"`, `"refresh": "full",`+"\n"+`  "stage"`, 1),
		"missing field":    strings.Replace(goodRecord, `"run_id": "555",`, "", 1),
		"generation":       strings.Replace(goodRecord, `"1700000000000002"`, `"17x"`, 1),
		"empty generation": strings.Replace(goodRecord, `"1700000000000002"`, `""`, 1),
		"module name":      strings.Replace(goodRecord, `"repos"`, `"Repos"`, 1),
		"null modules":     strings.Replace(goodRecord, "[\n    \"labels\",\n    \"repos\"\n  ]", "null", 1),
		"no untaint list":  strings.Replace(goodRecord, "\n  \"untaint\": [],", "", 1),
		"no import list":   strings.Replace(goodRecord, ",\n  \"imports\": []", "", 1),
		"null import list": strings.Replace(goodRecord, `"imports": []`, `"imports": null`, 1),
		"import of a stage 2 path": strings.Replace(goodRecord, `"imports": []`,
			`"imports": [{"to": "google_folder.units", "id": "folders/1", "description": "tofu/2-github/imports/a.json", "sha256": "`+strings.Repeat("0", 64)+`"}]`, 1),
		"null untaint list":   strings.Replace(goodRecord, `"untaint": []`, `"untaint": null`, 1),
		"data address":        strings.Replace(goodRecord, `"untaint": []`, `"untaint": ["data.google_folder.units"]`, 1),
		"address twice":       strings.Replace(goodRecord, `"untaint": []`, `"untaint": ["google_folder.units", "google_folder.units"]`, 1),
		"space in a key":      strings.Replace(goodRecord, `"untaint": []`, `"untaint": ["google_folder.units[\"a b\"]"]`, 1),
		"line break in a key": strings.Replace(goodRecord, `"untaint": []`, `"untaint": ["google_folder.units[\"a\nmodules=x\"]"]`, 1),
		"trailing data":       goodRecord + "{}",
		"not JSON":            "secret-ish 1700000000000002 labels",
		"run_id as a number":  strings.Replace(goodRecord, `"555"`, `555`, 1),
	}
	for name, record := range bad {
		t.Run(name, func(t *testing.T) {
			id := openDir(t, with(fetched(), "plan-meta.json", record), nil)
			_, err := planid.Open("", "fetched", id, tree1)
			refusedWith(t, err, "the record of the sealed plan is malformed")
		})
	}
	t.Run("another stage", func(t *testing.T) {
		id := openDir(t, with(fetched(), "plan-meta.json", strings.Replace(goodRecord, `"2-project-factory"`, `"3-other"`, 1)), func(dir string) {
			if err := os.Rename(filepath.Join(dir, "fetched/2-project-factory"), filepath.Join(dir, "fetched/3-other")); err != nil {
				t.Fatal(err)
			}
		})
		_, err := planid.Open("", "fetched", id, tree1)
		refusedWith(t, err, "the record of the sealed plan is malformed")
	})
	t.Run("objects to untaint", func(t *testing.T) {
		list := `"untaint": ["google_cloud_run_v2_service.tackler", "module.labels.github_label.this[\"tackler/bug\"]"]`
		id := openDir(t, with(fetched(), "plan-meta.json", strings.Replace(goodRecord, `"untaint": []`, list, 1)), nil)
		r, err := planid.Open("", "fetched", id, tree1)
		if err != nil || strings.Join(r.Untaint, " ") != `google_cloud_run_v2_service.tackler module.labels.github_label.this["tackler/bug"]` {
			t.Errorf("%+v %v", r, err)
		}
	})
	t.Run("no modules", func(t *testing.T) {
		id := openDir(t, with(fetched(), "plan-meta.json", strings.Replace(goodRecord, "[\n    \"labels\",\n    \"repos\"\n  ]", "[]", 1)), nil)
		r, err := planid.Open("", "fetched", id, tree1)
		if err != nil || r.Modules == nil || len(r.Modules) != 0 {
			t.Errorf("%+v %v", r, err)
		}
	})
}

// Scenario: A removed sealed file is refused (empty directories inside the stage are ignored)
func TestOpenIgnoresEmptyDirectoriesInsideTheStage(t *testing.T) {
	id := openDir(t, fetched(), nil)
	// The provider binary goes, its directories stay: the hash no longer matches.
	if err := os.Remove(filepath.Join("fetched", providerBin)); err != nil {
		t.Fatal(err)
	}
	_, err := planid.Open("", "fetched", id, tree1)
	if err == nil || !strings.Contains(err.Error(), "don't match plan ID") {
		t.Errorf("%v", err)
	}
	untouched(t)
}
