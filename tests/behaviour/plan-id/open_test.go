package planid_test

// Scenarios of `plan-id open <dir>`.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
)

// in is the path of a sealed file in the copy fetched/ of the working directory dir.
func in(dir, rel string) string {
	return filepath.Join(dir, "fetched", filepath.FromSlash(rel))
}

// changeByte changes one byte of a sealed file in fetched/.
func changeByte(rel string) func(t testing.TB, dir string) {
	return func(t testing.TB, dir string) {
		t.Helper()
		data, err := os.ReadFile(in(dir, rel))
		if err != nil {
			t.Fatalf("the sealed plan has no %s: %v", rel, err)
		}
		if len(data) == 0 {
			t.Fatalf("%s is empty", rel)
		}
		data[0] ^= 0x01
		if err := os.WriteFile(in(dir, rel), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// changeRecord changes one byte of the record, keeping it a valid record of stage 2-project-factory: a
// digit of its state generation (design.md Decision 2 writes the generation in the record).
func changeRecord(t testing.TB, dir string) {
	t.Helper()
	path := in(dir, "plan-meta.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the sealed plan has no plan-meta.json: %v", err)
	}
	if bytes.Count(data, []byte("1700000000000002")) != 1 {
		t.Fatalf("the record does not hold the state generation 1700000000000002 once:\n%s", data)
	}
	data = bytes.Replace(data, []byte("1700000000000002"), []byte("1700000000000009"), 1)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// remove removes a sealed file from fetched/, and the directories it leaves empty, as a
// download of the artifact without that file would have them.
func remove(rel string) func(t testing.TB, dir string) {
	return func(t testing.TB, dir string) {
		t.Helper()
		if err := os.Remove(in(dir, rel)); err != nil {
			t.Fatalf("the sealed plan has no %s: %v", rel, err)
		}
		for d := filepath.Dir(in(dir, rel)); d != filepath.Join(dir, "fetched"); d = filepath.Dir(d) {
			if entries, err := os.ReadDir(d); err != nil || len(entries) != 0 {
				break
			}
			if err := os.Remove(d); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// add adds a file to fetched/.
func add(rel string) func(t testing.TB, dir string) {
	return func(t testing.TB, dir string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(in(dir, rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(in(dir, rel), []byte("added\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// --- Requirement: Check a plan ID with `plan-id check-run` and `plan-id open <dir>` ---

// Scenario: A sealed plan is opened
func TestASealedPlanIsOpened(t *testing.T) {
	o := runOpen(t, open{})
	succeeded(t, o.Result)
}

// --- Requirement: A plan ID is read as people type it ---

// Scenario: A pasted plan ID with spaces and upper case is opened
func TestAPastedPlanIDWithSpacesAndUpperCaseIsOpened(t *testing.T) {
	o := runOpen(t, open{planID: func(id string) string { return "  " + strings.ToUpper(id) + " " }})
	succeeded(t, o.Result)
}

// --- Requirement: Something that is not a plan ID is refused ---

// Scenario: Not a plan ID when opening
func TestNotAPlanIDWhenOpening(t *testing.T) {
	o := runOpen(t, open{planID: func(string) string { return "yes please" }})
	msg := refused(t, o.Result, "", o.before)
	mentions(t, msg, "is not a plan ID")
}

// --- Requirement: The fetched files are opened only if they are exactly what the plan ID names ---

// Scenario: A changed sealed file is refused
func TestAChangedSealedFileIsRefused(t *testing.T) {
	cases := map[string]func(t testing.TB, dir string){
		"the saved plan":      changeByte("2-project-factory/plan.tfplan"),
		"the dependency lock": changeByte("2-project-factory/" + lockFile),
		"a provider binary":   changeByte("2-project-factory/" + provider),
		"the record":          changeRecord,
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			o := runOpen(t, open{change: change})
			msg := refused(t, o.Result, "", o.before)
			mentions(t, msg, "don't match plan ID")
		})
	}
}

// Scenario: A removed sealed file is refused
func TestARemovedSealedFileIsRefused(t *testing.T) {
	for name, rel := range map[string]string{
		"the dependency lock": "2-project-factory/" + lockFile,
		"a provider binary":   "2-project-factory/" + provider,
	} {
		t.Run(name, func(t *testing.T) {
			o := runOpen(t, open{change: remove(rel)})
			msg := refused(t, o.Result, "", o.before)
			mentions(t, msg, "don't match plan ID")
		})
	}
}

// Scenario: An added file is refused
func TestAnAddedFileIsRefused(t *testing.T) {
	o := runOpen(t, open{change: add("2-project-factory/.terraform/providers/extra")})
	refused(t, o.Result, "", o.before)
}

// Scenario: Another hash is refused
func TestAnotherHashIsRefused(t *testing.T) {
	o := runOpen(t, open{planID: func(id string) string {
		last := id[len(id)-1]
		if last == '0' {
			return id[:len(id)-1] + "1"
		}
		return id[:len(id)-1] + "0"
	}})
	msg := refused(t, o.Result, "", o.before)
	mentions(t, msg, "don't match plan ID")
}

// Scenario: An empty or missing directory is refused
func TestAnEmptyOrMissingDirectoryIsRefused(t *testing.T) {
	for name, o := range map[string]open{
		"empty":   {emptyFetched: true},
		"missing": {noFetched: true},
	} {
		t.Run(name, func(t *testing.T) {
			res := runOpen(t, o)
			msg := refused(t, res.Result, "", res.before)
			mentions(t, msg, "fetched")
		})
	}
}

// --- Requirement: Nothing outside the seal is accepted ---

// Scenario: A file outside the seal is refused
func TestAFileOutsideTheSealIsRefused(t *testing.T) {
	for _, rel := range []string{"2-project-factory/main.tf", "0-org-setup/plan.tfplan", "README.md"} {
		t.Run(rel, func(t *testing.T) {
			o := runOpen(t, open{change: add(rel)})
			msg := refused(t, o.Result, "", o.before)
			mentions(t, msg, "not part of the sealed plan", rel)
		})
	}
}

// Scenario: A symbolic link is refused
func TestASymbolicLinkIsRefused(t *testing.T) {
	o := runOpen(t, open{change: func(t testing.TB, dir string) {
		t.Helper()
		plan := in(dir, "2-project-factory/plan.tfplan")
		data, err := os.ReadFile(plan)
		if err != nil {
			t.Fatal(err)
		}
		// The target lies outside fetched/, so the link is the only thing outside the seal.
		target := filepath.Join(dir, "elsewhere", "plan.tfplan")
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(plan); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, plan); err != nil {
			t.Fatal(err)
		}
	}})
	msg := refused(t, o.Result, "", o.before)
	mentions(t, msg, "not part of the sealed plan", "2-project-factory/plan.tfplan")
}

// --- Requirement: The record must belong to the plan ID's run and Apply's commit ---

// Scenario: The files of another run
func TestTheFilesOfAnotherRun(t *testing.T) {
	o := runOpen(t, open{planID: func(id string) string {
		if !strings.HasPrefix(id, "555:") {
			t.Fatalf("the sealed plan's ID %s is not of run 555", id)
		}
		return "556:" + strings.TrimPrefix(id, "555:")
	}})
	msg := refused(t, o.Result, "", o.before)
	mentions(t, msg, "sealed plan is of run 555, not 556")
}

// Scenario: Apply runs at another commit
func TestApplyRunsAtAnotherCommit(t *testing.T) {
	o := runOpen(t, open{env: map[string]string{"GITHUB_SHA": otherCommit}})
	msg := refused(t, o.Result, "", o.before)
	mentions(t, msg, "planned at aaaabbbbcccc", "main is now at 111122223333", "run Setup · Plan again")
}

// --- Requirement: An opened plan tells Apply its stage, state generation and modules and is
// laid over the checkout ---

// Scenario: Outputs of an opened plan
func TestOutputsOfAnOpenedPlan(t *testing.T) {
	o := runOpen(t, open{})
	succeeded(t, o.Result)
	sameLines(t, "GITHUB_OUTPUT", o.Output, "stage=2-project-factory", "state-generation=1700000000000002", "modules=labels,repos", "untaint=", "imports=")
}

// Scenario: The sealed files are laid over the checkout
func TestTheSealedFilesAreLaidOverTheCheckout(t *testing.T) {
	o := runOpen(t, open{})
	succeeded(t, o.Result)

	// What the sealed plan holds for the stage: every file under 2-project-factory/ in it.
	want := map[string]string{"2-project-factory/main.tf": mainTF}
	for _, f := range listFiles(t, o.sealed) {
		rel, ok := strings.CutPrefix(f, "2-project-factory/")
		if !ok {
			continue
		}
		data, err := os.ReadFile(filepath.Join(o.sealed, filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		want["2-project-factory/"+rel] = string(data)
	}
	for _, f := range []string{"2-project-factory/plan.tfplan", "2-project-factory/" + lockFile, "2-project-factory/" + provider} {
		if _, ok := want[f]; !ok {
			t.Fatalf("the sealed plan holds no %s; it holds %q", f, listFiles(t, o.sealed))
		}
	}

	got := listFiles(t, o.Path("tofu"))
	for _, f := range got {
		content, ok := want[f]
		if !ok {
			t.Errorf("tofu/%s was created, and is not a file of the sealed plan's stage", f)
			continue
		}
		data, err := os.ReadFile(o.Path("tofu/" + f))
		if err != nil {
			t.Errorf("reading tofu/%s: %v", f, err)
			continue
		}
		if string(data) != content {
			t.Errorf("tofu/%s holds %q, want %q", f, data, content)
		}
	}
	have := map[string]bool{}
	for _, f := range got {
		have[f] = true
	}
	for f := range want {
		if !have[f] {
			t.Errorf("tofu/%s does not exist", f)
		}
	}

	providers := 0
	for _, f := range got {
		if !strings.HasPrefix(f, "2-project-factory/.terraform/providers/") {
			continue
		}
		providers++
		info, err := os.Stat(o.Path("tofu/" + f))
		if err != nil {
			t.Errorf("tofu/%s: %v", f, err)
			continue
		}
		if info.Mode().Perm()&0o100 == 0 {
			t.Errorf("tofu/%s is not executable (mode %v)", f, info.Mode().Perm())
		}
	}
	if providers == 0 {
		t.Errorf("no provider binary under tofu/2-project-factory/.terraform/providers/")
	}
}

// Scenario: A stage 2 plan's modules
func TestAStage2PlansModules(t *testing.T) {
	o := runOpen(t, open{
		seal:  seal{stage: "2-workloads", changes: []moduleChange{{"", "update"}}},
		files: map[string]string{"tofu/2-workloads/main.tf": mainTF},
	})
	succeeded(t, o.Result)
	sameLines(t, "GITHUB_OUTPUT", o.Output, "stage=2-workloads", "state-generation=1700000000000003", "modules=", "untaint=", "imports=")
}

// Scenario: An opened plan's objects to untaint
func TestAnOpenedPlansObjectsToUntaint(t *testing.T) {
	service, bug := "google_cloud_run_v2_service.tackler", `module.labels.github_label.this["tackler/bug"]`
	o := runOpen(t, open{
		seal:  seal{stage: "2-workloads", changes: []moduleChange{}, untaint: []string{service, bug}},
		files: map[string]string{"tofu/2-workloads/main.tf": mainTF},
	})
	succeeded(t, o.Result)
	sameLines(t, "GITHUB_OUTPUT", o.Output, "stage=2-workloads", "state-generation=1700000000000003", "modules=", "untaint="+service+" "+bug, "imports=")
}

// The objects to import of change import-declared-state, and their descriptions in the
// checkout.
const (
	serviceAddr = "google_cloud_run_v2_service.tackler"
	projectAddr = `module.unit["weave"].module.project["example"].google_project.this`
	serviceDesc = "tofu/2-workloads/imports/2026-12-14-signin-service.json"
	projectDesc = "tofu/2-workloads/imports/2026-12-14-weave-example.json"
)

// importCheckout is a stage 2 checkout holding the two descriptions.
func importCheckout() map[string]string {
	return map[string]string{
		"tofu/2-workloads/main.tf": mainTF,
		serviceDesc:                `{"to": "google_cloud_run_v2_service.tackler"}` + "\n",
		projectDesc:                `{"to": "module.unit[\"weave\"].module.project[\"example\"].google_project.this"}` + "\n",
	}
}

// importRecord is the record's import list for the descriptions in checkout, sorted by
// address: each with its path and the SHA-256 of its bytes, as sealed.
func importRecord(checkout map[string]string) []any {
	entry := func(to, id, path string) any {
		sum := sha256.Sum256([]byte(checkout[path]))
		return map[string]any{"to": to, "id": id, "description": path, "sha256": hex.EncodeToString(sum[:])}
	}
	return []any{
		entry(serviceAddr, "projects/example-seed/locations/europe-north1/services/tackler", serviceDesc),
		entry(projectAddr, "example-project-id", projectDesc),
	}
}

// importSeal is a sealed plan of stage 2 with no change but the two objects to import, resealed
// with their descriptions as checkout holds them.
func importSeal(t *testing.T, checkout map[string]string) (dir, id string) {
	t.Helper()
	return resealedOf(t, seal{stage: "2-workloads", changes: []moduleChange{}},
		func(r map[string]any) { r["imports"] = importRecord(checkout) })
}

// Scenario: An opened plan's objects to import
func TestAnOpenedPlansObjectsToImport(t *testing.T) {
	checkout := importCheckout()
	dir, id := importSeal(t, checkout)
	o := runOpenOf(t, open{files: checkout}, dir, id)
	succeeded(t, o.Result)
	sameLines(t, "GITHUB_OUTPUT", o.Output, "stage=2-workloads", "state-generation=1700000000000003", "modules=", "untaint=",
		"imports="+serviceAddr+" "+projectAddr)
}

// --- Requirement: The sealed objects reach Apply only through the opened plan (change
// sealed-untaint) ---

// resealed is a copy of a sealed plan of stage 2-project-factory whose record is changed by edit, and
// the plan ID its files hash to: the scenario's "resealed so that they hash to the plan ID",
// the only place these tests compute a hash.
func resealed(t *testing.T, edit func(record map[string]any)) (dir, id string) {
	t.Helper()
	return resealedOf(t, seal{}, edit)
}

// resealedOf is resealed for a sealed plan made as s describes.
func resealedOf(t *testing.T, s seal, edit func(record map[string]any)) (dir, id string) {
	t.Helper()
	sealed, _ := sealedPlan(t, s)
	dir = filepath.Join(t.TempDir(), "sealed-plan")
	copyTree(t, sealed, dir)
	path := filepath.Join(dir, "plan-meta.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]any
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	edit(record)
	if data, err = json.MarshalIndent(record, "", "  "); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	hash, err := planid.HashDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir, "555:" + hash
}

// Scenario: A record with a malformed untaint list is refused (no untaint list)
func TestARecordWithoutAnUntaintListIsRefused(t *testing.T) {
	dir, id := resealed(t, func(r map[string]any) { delete(r, "untaint") })
	o := runOpenOf(t, open{}, dir, id)
	msg := refused(t, o.Result, "", o.before)
	mentions(t, msg, "the record of the sealed plan is malformed")
}

// Scenario: A record with a malformed untaint list is refused (not a list of strings)
func TestARecordWhoseUntaintListIsNotStringsIsRefused(t *testing.T) {
	for name, list := range map[string]any{
		"a string":          "google_cloud_run_v2_service.tackler",
		"a list of numbers": []any{1},
		"a list of lists":   []any{[]any{"google_cloud_run_v2_service.tackler"}},
		"an object":         map[string]any{"a": "google_cloud_run_v2_service.tackler"},
	} {
		t.Run(name, func(t *testing.T) {
			dir, id := resealed(t, func(r map[string]any) { r["untaint"] = list })
			o := runOpenOf(t, open{}, dir, id)
			msg := refused(t, o.Result, "", o.before)
			mentions(t, msg, "the record of the sealed plan is malformed")
		})
	}
}

// Scenario: A record with a malformed untaint list is refused (a data address, an address twice)
func TestARecordWithABadUntaintAddressIsRefused(t *testing.T) {
	for name, list := range map[string][]any{
		"a data address":    {"data.google_folder.units"},
		"an address twice":  {"google_folder.units", "google_folder.units"},
		"not an address":    {"-lock=false"},
		"two in one string": {"google_folder.units google_folder.weave"},
	} {
		t.Run(name, func(t *testing.T) {
			dir, id := resealed(t, func(r map[string]any) { r["untaint"] = list })
			o := runOpenOf(t, open{}, dir, id)
			msg := refused(t, o.Result, "", o.before)
			mentions(t, msg, "the record of the sealed plan is malformed")
		})
	}
}

// Scenario: A refused open names no object to untaint
func TestARefusedOpenNamesNoObjectToUntaint(t *testing.T) {
	service, bug := "google_cloud_run_v2_service.tackler", `module.labels.github_label.this["tackler/bug"]`
	o := runOpen(t, open{
		seal:   seal{stage: "2-workloads", changes: []moduleChange{}, untaint: []string{service, bug}},
		files:  map[string]string{"tofu/2-workloads/main.tf": mainTF},
		change: changeByte("2-workloads/plan.tfplan"),
	})
	refused(t, o.Result, "", o.before)
	for name, text := range map[string]string{"stdout": o.Stdout, "stderr": o.Stderr} {
		if strings.Contains(text, service) || strings.Contains(text, "tackler/bug") {
			t.Errorf("%s names an object to untaint:\n%s", name, text)
		}
	}
}

// --- Requirement: A refused plan tells Apply nothing ---

// Scenario: A refused open reports and places nothing
func TestARefusedOpenReportsAndPlacesNothing(t *testing.T) {
	earlier := "earlier=kept\n"
	o := runOpen(t, open{output: earlier, change: changeByte("2-project-factory/plan.tfplan")})
	refused(t, o.Result, earlier, o.before)
	if got := listFiles(t, o.Path("tofu/2-project-factory")); len(got) != 1 || got[0] != "main.tf" {
		t.Errorf("tofu/2-project-factory/ holds %q, want only main.tf", got)
	}
	for what, text := range map[string]string{"stdout": o.Stdout, "stderr": o.Stderr} {
		for _, s := range []string{"1700000000000002", "labels"} {
			if strings.Contains(text, s) {
				t.Errorf("%s contains %q:\n%s", what, s, text)
			}
		}
	}
}

// --- Requirement: The sealed imports reach Apply only through the opened plan (change
// import-declared-state) ---

// Scenario: A record with a malformed import list is refused
func TestARecordWithAMalformedImportListIsRefused(t *testing.T) {
	checkout := importCheckout()
	good := func() map[string]any { return importRecord(checkout)[0].(map[string]any) }
	without := func(key string) []any { e := good(); delete(e, key); return []any{e} }
	changed := func(key string, v any) []any { e := good(); e[key] = v; return []any{e} }
	for name, list := range map[string]any{
		"no import list":               nil,
		"a string":                     serviceAddr,
		"a list of strings":            []any{serviceAddr},
		"an object":                    good(),
		"no address":                   without("to"),
		"no ID":                        without("id"),
		"an empty ID":                  changed("id", ""),
		"an ID that is not a string":   changed("id", 7),
		"no path":                      without("description"),
		"a path in another stage":      changed("description", "tofu/2-project-factory/imports/2026-12-14-signin-service.json"),
		"a path outside imports/":      changed("description", "tofu/2-workloads/2026-12-14-signin-service.json"),
		"a path out of imports/ by ..": changed("description", "tofu/2-workloads/imports/../main.tf"),
		"an absolute path":             changed("description", "/tofu/2-workloads/imports/2026-12-14-signin-service.json"),
		"no SHA-256":                   without("sha256"),
		"a SHA-256 that is not one":    changed("sha256", "abc"),
		"a SHA-256 in upper case":      changed("sha256", strings.ToUpper(good()["sha256"].(string))),
		"another field":                changed("note", "x"),
		"a data address":               changed("to", "data.google_folder.units"),
		"not an address":               changed("to", "-lock=false"),
		"two addresses in one":         changed("to", serviceAddr+" "+projectAddr),
		"the same address twice":       []any{good(), good()},
	} {
		t.Run(name, func(t *testing.T) {
			dir, id := resealedOf(t, seal{stage: "2-workloads", changes: []moduleChange{}}, func(r map[string]any) {
				if list == nil {
					delete(r, "imports")
					return
				}
				r["imports"] = list
			})
			o := runOpenOf(t, open{files: checkout}, dir, id)
			msg := refused(t, o.Result, "", o.before)
			mentions(t, msg, "the record of the sealed plan is malformed")
		})
	}
}

// Scenario: A refused open names no object to import
func TestARefusedOpenNamesNoObjectToImport(t *testing.T) {
	checkout := importCheckout()
	dir, id := importSeal(t, checkout)
	o := runOpenOf(t, open{files: checkout, change: changeByte("2-workloads/plan.tfplan")}, dir, id)
	refused(t, o.Result, "", o.before)
	for name, text := range map[string]string{"stdout": o.Stdout, "stderr": o.Stderr} {
		if strings.Contains(text, serviceAddr) {
			t.Errorf("%s names an object to import:\n%s", name, text)
		}
	}
}

// --- Requirement: A sealed plan is of one of the stages (change remove-stage-1) ---

// Scenario: A sealed plan of stage 1 is refused
func TestASealedPlanOfStage1IsRefused(t *testing.T) {
	for _, name := range []string{"1-resman", "3-nothing"} {
		t.Run(name, func(t *testing.T) {
			dir, id := resealed(t, func(r map[string]any) { r["stage"] = name })
			// The stage's sealed files under its own name, as a seal of that stage holds them.
			if err := os.Rename(filepath.Join(dir, "2-project-factory"), filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
			hash, err := planid.HashDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			id = "555:" + hash
			o := runOpenOf(t, open{files: map[string]string{"tofu/" + name + "/main.tf": mainTF}}, dir, id)
			msg := refused(t, o.Result, "", o.before)
			mentions(t, msg, "malformed")
		})
	}
}
