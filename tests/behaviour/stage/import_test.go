// Behaviour tests for the Plan side of change import-declared-state
// (openspec/specs/stage-import/spec.md): an import run plans the
// repository's own tofu/2-workloads/ with an import block in its maintenance.tf and the
// description in its imports/ directory, as the spec's conventions name them. They call
// stage.Main in-process with the in-process fakes, as untaint_test.go does.
package behaviour_test

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	cmdrun "github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// The import run's block and description (the spec's conventions).
const (
	serviceID      = "projects/example-seed/locations/europe-north1/services/tackler"
	descPath       = "tofu/2-workloads/imports/2026-12-14-signin-service.json"
	describedValue = "described-value-x"
	googleProvider = `provider["registry.opentofu.org/hashicorp/google"]`
	googleSource   = "registry.opentofu.org/hashicorp/google"
	cantReadDesc   = "can't read the description"
)

// importBlock is a dated import block for to with the literal id.
func importBlock(to, id string) string {
	return "\n# 2026-12-14: adopt " + to + "\nimport {\n  to = " + to + "\n  id = \"" + id + "\"\n}\n"
}

// serviceAttributes are the description's attributes of the sign-in service, one of them
// holding describedValue.
func serviceAttributes() map[string]any {
	return map[string]any{
		"name":     "tackler",
		"location": "europe-north1",
		"labels":   map[string]any{"managed-by": "tackler"},
		"template": []any{map[string]any{"containers": []any{map[string]any{"image": describedValue}}}},
	}
}

// descriptionOf is a description's content: the object to, its id and the attributes, at
// schema version 0 under the Google provider.
func descriptionOf(to, id string, attributes map[string]any) map[string]any {
	return map[string]any{
		"to": to, "id": id, "provider": googleProvider, "schema_version": 0, "attributes": attributes,
	}
}

// asJSON is v as indented JSON.
func asJSON(v any) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

// importFiles are an import run's files: the repository's own tofu/2-workloads/ with the
// import block added to its maintenance.tf, and the description.
func importFiles(t *testing.T) map[string]string {
	t.Helper()
	files := realStage(t, workloads.name)
	files[workloads.dir()+"/maintenance.tf"] += importBlock(serviceAddr, serviceID)
	files[descPath] = asJSON(descriptionOf(serviceAddr, serviceID, serviceAttributes()))
	return files
}

// importState is the import run's stage 2 state: the bug label, no service.
var importState = []stateEntry{{module: "module.labels", typ: "github_label", name: "this", key: "tackler/bug"}}

// resourceSchema is a resource type's schema as `tofu providers schema -json` shows it, in
// short: its version, its attributes and the one attribute marked sensitive, if any.
type resourceSchema struct {
	version    int
	attributes []string
	sensitive  string
}

// serviceSchema is the schema's google_cloud_run_v2_service (the spec's conventions): version
// 0, exactly the description's attributes, none sensitive.
func serviceSchema() resourceSchema {
	return resourceSchema{attributes: []string{"name", "location", "labels", "template"}}
}

// githubSource is the source of Tackler's GitHub provider.
const githubSource = "tunnel49.local/tackler/github"

// schemaJSON is `tofu providers schema -json` for stage 2's providers, the Google provider
// with the given resource types.
func schemaJSON(types map[string]resourceSchema) string {
	return providersSchemaJSON(map[string]map[string]resourceSchema{googleSource: types})
}

// providersSchemaJSON is `tofu providers schema -json` for stage 2's providers, each provider
// named by its source with the given resource types (none for a provider not named).
func providersSchemaJSON(providers map[string]map[string]resourceSchema) string {
	schemas := map[string]any{}
	for _, source := range []string{googleSource, "registry.opentofu.org/hashicorp/random", githubSource} {
		schemas[source] = map[string]any{"provider": map[string]any{"version": 0, "block": map[string]any{}},
			"resource_schemas": resourceSchemas(providers[source])}
	}
	return asJSON(map[string]any{"format_version": "1.0", "provider_schemas": schemas})
}

// resourceSchemas are the resource_schemas of a provider with the given types.
func resourceSchemas(types map[string]resourceSchema) map[string]any {
	resources := map[string]any{}
	for typ, rs := range types {
		attributes := map[string]any{}
		for _, a := range rs.attributes {
			attr := map[string]any{"type": "string", "optional": true}
			if a == rs.sensitive {
				attr["sensitive"] = true
			}
			attributes[a] = attr
		}
		resources[typ] = map[string]any{"version": rs.version, "block": map[string]any{"attributes": attributes}}
	}
	return resources
}

// schemaAnswer answers `tofu providers schema -json` in stage 2 with schema.
func schemaAnswer(schema string) fakecli.Rule {
	return fakecli.Exact(fakecli.Answer{Stdout: schema}, "tofu", "providers", "schema", "-json").In(workloads.dir())
}

// importRun is an import run changed by r: r.files, when set, replace importFiles (a test
// starts from importFiles and changes them), r's env wins over stage 2's settings.
func importRun(t *testing.T, r planRun) inproc.Result {
	t.Helper()
	env := stage2Settings()
	for k, v := range r.env {
		env[k] = v
	}
	r.env = env
	if r.files == nil {
		r.files = importFiles(t)
	}
	r.answers = append(r.answers, pull(importState),
		schemaAnswer(schemaJSON(map[string]resourceSchema{"google_cloud_run_v2_service": serviceSchema()})))
	if r.show == "" {
		r.show = showJSON(nil, false)
	}
	r.fallback = append(r.fallback, copyRules(r)...)
	return sealRun(t, r)
}

// --- Requirement: Each object to import needs a description ---

// Scenario: A description not in the form
func TestADescriptionNotInTheForm(t *testing.T) {
	without := descriptionOf(serviceAddr, serviceID, serviceAttributes())
	delete(without, "attributes")
	extra := descriptionOf(serviceAddr, serviceID, serviceAttributes())
	extra["colour"] = "blue"
	cases := map[string]struct{ path, content string }{
		"not JSON":           {descPath, "this is not JSON " + describedValue + "\n"},
		"without attributes": {descPath, asJSON(without)},
		"an extra key":       {descPath, asJSON(extra)},
		"a data source":      {descPath, asJSON(descriptionOf("data.google_folder.units", serviceID, serviceAttributes()))},
		"white space in to":  {descPath, asJSON(descriptionOf(`module.labels.github_label.this["tackler/good first issue"]`, serviceID, serviceAttributes()))},
		"no date":            {"tofu/2-workloads/imports/signin-service.json", asJSON(descriptionOf(serviceAddr, serviceID, serviceAttributes()))},
		"an impossible date": {"tofu/2-workloads/imports/2026-02-30-signin-service.json", asJSON(descriptionOf(serviceAddr, serviceID, serviceAttributes()))},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			files := importFiles(t)
			delete(files, descPath)
			files[c.path] = c.content
			res := importRun(t, planRun{files: files})
			msg := runStopped(t, res)
			mentions(t, msg, cantReadDesc, c.path)
			if name == "white space in to" {
				mentions(t, msg, "an address with white space can't be imported this way")
			}
			noExternalCalls(t, res)
		})
	}
}

// notPlanned checks that OpenTofu did not plan stage s.
func notPlanned(t *testing.T, res inproc.Result, s roStage) {
	t.Helper()
	if slices.Contains(planned(res), s.name) {
		t.Errorf("OpenTofu plans stage %s\ncalls:\n%s", s.name, callList(res))
	}
}

// Scenario: A description without an import block
func TestADescriptionWithoutAnImportBlock(t *testing.T) {
	other := "tofu/2-workloads/imports/2026-12-14-other.json"
	noBlock := importFiles(t)
	noBlock[workloads.dir()+"/maintenance.tf"] = realStage(t, workloads.name)[workloads.dir()+"/maintenance.tf"]
	second := importFiles(t)
	second[other] = asJSON(descriptionOf("google_folder.other", "folders/789", map[string]any{"display_name": "Other"}))
	cases := map[string]struct {
		files map[string]string
		desc  string
	}{
		"the import block left out": {noBlock, descPath},
		"a second description":      {second, other},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			res := importRun(t, planRun{files: c.files})
			msg := runStopped(t, res)
			mentions(t, msg, c.desc, "has no import block")
			notPlanned(t, res, workloads)
		})
	}
}

// Scenario: A description that doesn't match its block
func TestADescriptionThatDoesntMatchItsBlock(t *testing.T) {
	otherID := "projects/example-seed/locations/europe-north1/services/other"
	files := importFiles(t)
	files[descPath] = asJSON(descriptionOf(serviceAddr, otherID, serviceAttributes()))
	res := importRun(t, planRun{files: files})
	msg := runStopped(t, res)
	mentions(t, msg, descPath, serviceAddr, "id")
	for _, id := range []string{otherID, serviceID} {
		if strings.Contains(msg, id) {
			t.Errorf("message %q holds the ID %s", msg, id)
		}
	}
	notPlanned(t, res, workloads)
}

// Scenario: Two descriptions of one object
func TestTwoDescriptionsOfOneObject(t *testing.T) {
	second := "tofu/2-workloads/imports/2026-12-15-signin-service.json"
	files := importFiles(t)
	files[second] = files[descPath]
	res := importRun(t, planRun{files: files})
	msg := runStopped(t, res)
	mentions(t, msg, serviceAddr, descPath, second)
	notPlanned(t, res, workloads)
}

// Scenario: An import without a description
func TestAnImportWithoutADescription(t *testing.T) {
	files := importFiles(t)
	delete(files, descPath)
	files[sealed+"/"+record] = "{}\n"
	res := importRun(t, planRun{files: files})
	msg := runStopped(t, res)
	mentions(t, msg, "stage 2-workloads would adopt "+serviceAddr, noDescription, "tofu/2-workloads/imports/")
	notPlanned(t, res, workloads)
	if res.Exists(sealed) {
		t.Errorf("%s/ exists after the run", sealed)
	}
}

// --- Requirement: The stage is planned against a copy of its state that holds the described objects ---

// seededResource is a resource of a state that holds the described object as Plan seeds it
// (design.md Decision 2): no module, no index key.
func seededResource(typ, name string, attributes map[string]any) map[string]any {
	return map[string]any{"mode": "managed", "type": typ, "name": name, "provider": googleProvider,
		"instances": []any{map[string]any{"schema_version": 0, "attributes": attributes, "sensitive_attributes": []any{}}}}
}

// withSeeded is the state pulledState(objs) prints, its serial raised by one and the resources
// added after its own.
func withSeeded(t *testing.T, objs []stateEntry, resources ...map[string]any) string {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal([]byte(pulledState(objs)), &doc); err != nil {
		t.Fatal(err)
	}
	doc["serial"] = doc["serial"].(float64) + 1
	for _, r := range resources {
		doc["resources"] = append(doc["resources"].([]any), r)
	}
	return asJSON(doc)
}

// Scenario: The plan is made against the seeded copy (the object as described, under the
// description's provider; the other object as in the state; refresh off)
func TestThePlanIsMadeAgainstTheSeededCopy(t *testing.T) {
	res := importRun(t, planRun{})
	succeeded(t, res)
	if plan := stagePlan(t, res); !slices.Contains(plan.Args, "-refresh=false") {
		t.Errorf("stage 2-workloads is planned with refresh on: %s", plan.Line())
	}
	sameState(t, plannedAgainst(t, res), withSeeded(t, importState,
		seededResource("google_cloud_run_v2_service", "tackler", serviceAttributes())))
}

// Scenario: The plan is made against the seeded copy (only stage 2's read-only access, only
// key-2)
func TestTheSeededCopyIsPlannedWithOnlyTheStagesAccessAndKey(t *testing.T) {
	res := importRun(t, planRun{})
	succeeded(t, res)
	copyPlannedWithOnlyStage2(t, res)
}

// stateResource is the resource of the state at module ("" for the root), type and name, or
// fails the test.
func stateResource(t *testing.T, state, module, typ, name string) map[string]any {
	t.Helper()
	var doc struct {
		Resources []map[string]any `json:"resources"`
	}
	if err := json.Unmarshal([]byte(state), &doc); err != nil {
		t.Fatal(err)
	}
	for _, r := range doc.Resources {
		mod, _ := r["module"].(string)
		if mod == module && r["mode"] == "managed" && r["type"] == typ && r["name"] == name {
			return r
		}
	}
	t.Fatalf("the state planned against has no resource %s.%s in module %q:\n%s", typ, name, module, state)
	return nil
}

// instanceKeys are the index keys of a resource's instances, in order (nil for none).
func instanceKeys(r map[string]any) []any {
	var keys []any
	instances, _ := r["instances"].([]any)
	for _, in := range instances {
		keys = append(keys, in.(map[string]any)["index_key"])
	}
	return keys
}

// Scenario: An object inside a module, with an index
func TestAnObjectInsideAModuleWithAnIndex(t *testing.T) {
	t.Run("in a module", func(t *testing.T) {
		id := "projects/weave-example-1a2b"
		attributes := map[string]any{"project_id": "weave-example-1a2b", "name": "example"}
		files := importFiles(t)
		files[workloads.dir()+"/maintenance.tf"] = realStage(t, workloads.name)[workloads.dir()+"/maintenance.tf"] + importBlock(projectAddr, id)
		files[descPath] = asJSON(descriptionOf(projectAddr, id, attributes))
		res := importRun(t, planRun{files: files, answers: []fakecli.Rule{schemaAnswer(schemaJSON(map[string]resourceSchema{
			"google_project": {attributes: []string{"project_id", "name"}},
		}))}})
		succeeded(t, res)
		r := stateResource(t, plannedAgainst(t, res), `module.unit["weave"].module.project["example"]`, "google_project", "this")
		if keys := instanceKeys(r); len(keys) != 1 || keys[0] != nil {
			t.Errorf("google_project.this has instances with keys %v, want one without a key", keys)
		}
	})
	t.Run("beside a key of the same resource", func(t *testing.T) {
		question := `module.labels.github_label.this["tackler/question"]`
		attributes := map[string]any{"repository": "tackler", "name": "question"}
		desc := descriptionOf(question, "tackler:question", attributes)
		desc["provider"] = `provider["` + githubSource + `"]`
		files := importFiles(t)
		files[workloads.dir()+"/maintenance.tf"] = realStage(t, workloads.name)[workloads.dir()+"/maintenance.tf"] + importBlock(question, "tackler:question")
		files[descPath] = asJSON(desc)
		res := importRun(t, planRun{files: files, answers: []fakecli.Rule{schemaAnswer(providersSchemaJSON(map[string]map[string]resourceSchema{
			githubSource: {"github_label": {attributes: []string{"repository", "name"}}},
		}))}})
		succeeded(t, res)
		r := stateResource(t, plannedAgainst(t, res), "module.labels", "github_label", "this")
		if keys := instanceKeys(r); !reflect.DeepEqual(keys, []any{"tackler/bug", "tackler/question"}) {
			t.Errorf("module.labels.github_label.this has instances with keys %v, want tackler/bug and tackler/question", keys)
		}
	})
}

// Scenario: A saved plan made against the copy that still imports is not kept
func TestASavedPlanMadeAgainstTheCopyThatStillImportsIsNotKept(t *testing.T) {
	importing := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address:   serviceAddr,
		Actions:   noOpAction,
		Before:    map[string]any{"name": "tackler"},
		After:     map[string]any{"name": "tackler"},
		Importing: &tofuplan.Importing{ID: serviceID},
	}}}
	res := importRun(t, planRun{show: importing.JSON()})
	msg := runStopped(t, res)
	mentions(t, msg, "stage 2-workloads would adopt "+serviceAddr)
	wantPlanned(t, res, bootstrap.name, factory.name, workloads.name)
	if res.Exists(sealed) {
		t.Errorf("%s/ exists after the run", sealed)
	}
}

// serviceLabelsUpdate is the show output of a plan of the seeded copy that updates the
// service's labels.
var serviceLabelsUpdate = tofuplan.Plan{Changes: []tofuplan.Change{{
	Address: serviceAddr,
	Actions: []string{"update"},
	Before:  map[string]any{"name": "tackler", "labels": map[string]any{"managed-by": "tackler"}},
	After:   map[string]any{"name": "tackler", "labels": map[string]any{"managed-by": "tackler", "unit": "core"}},
}}}.JSON()

// Scenario: The code's change to an imported object is planned and sealed
func TestTheCodesChangeToAnImportedObjectIsPlannedAndSealed(t *testing.T) {
	res := importRun(t, planRun{changes: workloads.name, show: serviceLabelsUpdate})
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "stage=2-workloads", "changes=true", "modules=", "state-generation=1700000000000003")
	if !res.Exists(sealed + "/" + workloads.name + "/plan.tfplan") {
		t.Errorf("stage 2-workloads is not sealed; %s/ holds %q", sealed, files(t, res.Path(sealed)))
	}
	if sec := sectionFrom(res.Summary, "## Stage 2-workloads"); !strings.Contains(sec, planStdout) {
		t.Errorf("the section does not show the plan's text:\n%s", sec)
	}
}

// Scenario: Untaint and import in one stage
func TestUntaintAndImportInOneStage(t *testing.T) {
	tainted := []stateEntry{{module: "module.labels", typ: "github_label", name: "this", key: "tackler/bug", tainted: true}}
	res := importRun(t, planRun{
		env:     map[string]string{untaintStage: workloads.name, untaintList: bugAddr},
		answers: []fakecli.Rule{pull(tainted)},
	})
	succeeded(t, res)
	var stage2Plans int
	for _, c := range calls(res, "tofu", "plan") {
		if d := res.Rel(c.Dir); d != bootstrap.dir() && d != factory.dir() && d != factory.dir() {
			stage2Plans++
		}
	}
	if stage2Plans != 1 {
		t.Errorf("stage 2-workloads was planned %d times, want once; calls:\n%s", stage2Plans, callList(res))
	}
	sameState(t, plannedAgainst(t, res), withSeeded(t, importState,
		seededResource("google_cloud_run_v2_service", "tackler", serviceAttributes())))
	opened := openSeal(t, res, map[string]string{descPath: importFiles(t)[descPath]})
	if opened.Code != 0 {
		t.Fatalf("plan-id open: exit code = %d, want 0\nstderr:\n%s", opened.Code, opened.Stderr)
	}
	if !hasLine(opened.Output, "untaint="+bugAddr) || !hasLine(opened.Output, "imports="+serviceAddr) {
		t.Errorf("the seal's untaint is not %s or its imports not %s:\n%s", bugAddr, serviceAddr, opened.Output)
	}
}

// --- Requirement: Plan changes no state when it plans an import ---

// Scenario: The stage's state is left as it was by an import (only reads, no lock, no write
// with the stage's own backend)
func TestTheStagesStateIsLeftAsItWasByAnImport(t *testing.T) {
	stateLeftAsItWas(t, func(observe func(cmdrun.Command)) inproc.Result {
		return importRun(t, planRun{observe: observe})
	})
}

// Scenario: The stage's state is left as it was by an import (no copy left under tofu/, the
// stage's directory holds only its own files and plan.tfplan)
func TestNoCopyOfTheStageIsLeftByAnImport(t *testing.T) {
	res := importRun(t, planRun{})
	succeeded(t, res)
	onlyStage2sOwnFilesLeft(t, res, importFiles(t))
}

// Scenario: The copy is removed when an import run stops
func TestTheCopyIsRemovedWhenAnImportRunStops(t *testing.T) {
	res := importRun(t, planRun{fallback: []fakecli.Rule{fakecli.Prefix(failing, "tofu", "plan")}})
	msg := runStopped(t, res)
	mentions(t, msg, "tofu plan failed for stage 2-workloads")
	noCopyLeft(t, res)
}

// Scenario: No writing command is called (stage-plan, modified: an import run reads the
// providers' schema and the state, and writes the seeded copy only to the scratch copy)
func TestNoWritingCommandIsCalledByAnImport(t *testing.T) {
	res := importRun(t, planRun{})
	succeeded(t, res)
	onlyReads(t, res)
}

// Scenario: A description of an object already in the state is left alone
func TestADescriptionOfAnObjectAlreadyInTheStateIsLeftAlone(t *testing.T) {
	inState := append(slices.Clone(importState), stateEntry{typ: "google_cloud_run_v2_service", name: "tackler"})
	res := importRun(t, planRun{answers: []fakecli.Rule{pull(inState)}})
	succeeded(t, res)
	if plan := stagePlan(t, res); res.Rel(plan.Dir) != workloads.dir() {
		t.Errorf("stage 2-workloads was planned in %s, not against its own state", res.Rel(plan.Dir))
	}
	if pushed := calls(res, "tofu", "state", "push"); len(pushed) > 0 {
		t.Errorf("a state was given to OpenTofu: %s", pushed[0].Line())
	}
	if !hasLine(res.Output, "changes=false") {
		t.Errorf("GITHUB_OUTPUT has no line changes=false; the object in the state is counted as one to import:\n%s", res.Output)
	}
}

// --- Requirement: Objects to import are something to apply ---

// Scenario: An import with no other change is sealed; and An import with its description is
// planned
func TestAnImportWithNoOtherChangeIsSealed(t *testing.T) {
	res := importRun(t, planRun{})
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "stage=2-workloads", "changes=true", "modules=", "state-generation=1700000000000003")
	if !res.Exists(sealed+"/"+workloads.name+"/plan.tfplan") || !res.Exists(sealed+"/"+record) {
		t.Errorf("stage 2-workloads is not sealed; %s/ holds %q", sealed, files(t, res.Path(sealed)))
	}
	planIDOf(t, res)
}

// Scenario: `stage plan` keeps the plan of an import alone
func TestStagePlanKeepsThePlanOfAnImportAlone(t *testing.T) {
	res := importRun(t, planRun{args: []string{"plan", workloads.name}})
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "changes=true", "modules=", "state-generation=1700000000000003")
	if data, err := os.ReadFile(res.Path(workloads.plan())); err != nil || string(data) != copyPlanContent {
		t.Errorf("%s = %q (%v), want the plan of the seeded copy", workloads.plan(), data, err)
	}
}

// Scenario: An import in an earlier stage stops the run there
func TestAnImportInAnEarlierStageStopsTheRunThere(t *testing.T) {
	attributes := map[string]any{"display_name": "Audit", "parent": "organizations/123"}
	res := sealRun(t, planRun{
		files: map[string]string{
			factory.dir() + "/maintenance.tf":                       importBlock(auditAddr, "folders/456"),
			factory.dir() + "/imports/2026-12-14-audit-folder.json": asJSON(descriptionOf(auditAddr, "folders/456", attributes)),
		},
		answers: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stdout: pulledState([]stateEntry{{typ: "google_folder", name: "units"}})}, "tofu", "state", "pull").In(factory.dir()),
			fakecli.Exact(fakecli.Answer{Stdout: schemaJSON(map[string]resourceSchema{"google_folder": {attributes: []string{"display_name", "parent"}}})},
				"tofu", "providers", "schema", "-json").In(factory.dir()),
		},
		show:     showJSON(nil, false),
		fallback: copyRules(planRun{}),
	})
	succeeded(t, res)
	for _, l := range []string{"stage=2-project-factory", "changes=true"} {
		if !hasLine(res.Output, l) {
			t.Errorf("GITHUB_OUTPUT has no line %s:\n%s", l, res.Output)
		}
	}
	if !res.Exists(sealed + "/" + factory.name + "/plan.tfplan") {
		t.Errorf("stage 2-project-factory is not sealed")
	}
	notUsed(t, res, workloads, workloads.key)
}

// --- Requirement: The run page lists the objects to import ---

// serviceImportLine is how the run page lists the service to import.
const serviceImportLine = "- `" + serviceAddr + "` (ID `" + serviceID + "`)"

// listsImport checks that the section holds the line `Objects Apply will import:` followed by
// the lines, before the plan's fenced text.
func listsImport(t *testing.T, sec string, want ...string) {
	t.Helper()
	lines := strings.Split(sec, "\n")
	at := slices.Index(lines, "Objects Apply will import:")
	fence := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "```") })
	if at < 0 || fence < 0 || at > fence {
		t.Fatalf("no line `Objects Apply will import:` before the plan's fenced text:\n%s", sec)
	}
	for i, w := range want {
		if at+1+i >= fence || lines[at+1+i] != w {
			t.Errorf("line %d after `Objects Apply will import:` is not %q, before the plan's text:\n%s", i+1, w, sec)
		}
	}
}

// Scenario: The objects to import above the plan
func TestTheObjectsToImportAboveThePlan(t *testing.T) {
	res := importRun(t, planRun{})
	succeeded(t, res)
	sec := sectionFrom(res.Summary, "## Stage 2-workloads")
	if !hasLine(sec, "Changes: import only") {
		t.Errorf("the section has no line `Changes: import only`:\n%s", sec)
	}
	listsImport(t, sec, serviceImportLine)
	last := lastSection(res.Summary)
	if !strings.HasPrefix(last, "## Stage to apply: 2-workloads\n") || !hasLine(last, "Modules that need write access at Apply: none") {
		t.Errorf("the last section is not stage 2-workloads's to apply, with no module:\n%s", last)
	}
}

// Scenario: The import beside other changes
func TestTheImportBesideOtherChanges(t *testing.T) {
	res := importRun(t, planRun{changes: workloads.name, show: labelsUpdate})
	succeeded(t, res)
	sec := sectionFrom(res.Summary, "## Stage 2-workloads")
	if !hasLine(sec, "Changes: yes (modules: labels)") {
		t.Errorf("the section has no line `Changes: yes (modules: labels)`:\n%s", sec)
	}
	listsImport(t, sec, serviceImportLine)
}

// Scenario: No import list without objects to import
func TestNoImportListWithoutObjectsToImport(t *testing.T) {
	res := sealRun(t, planRun{changes: factory.name})
	succeeded(t, res)
	if hasLineStarting(res.Summary, "Objects Apply will import") {
		t.Errorf("the run page lists objects to import:\n%s", res.Summary)
	}
}

// --- Requirement: A description is complete for its resource type ---

// Scenario: A missing or unknown attribute
func TestAMissingOrUnknownAttribute(t *testing.T) {
	missing := serviceAttributes()
	delete(missing, "labels")
	unknown := serviceAttributes()
	unknown["colour"] = "blue"
	cases := map[string]struct {
		attributes map[string]any
		name       string
	}{
		"labels left out": {missing, "labels"},
		"an extra colour": {unknown, "colour"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			files := importFiles(t)
			files[descPath] = asJSON(descriptionOf(serviceAddr, serviceID, c.attributes))
			res := importRun(t, planRun{files: files})
			msg := runStopped(t, res)
			mentions(t, msg, serviceAddr, c.name)
			notPlanned(t, res, workloads)
		})
	}
}

// Scenario: Another schema version
func TestAnotherSchemaVersion(t *testing.T) {
	v1 := serviceSchema()
	v1.version = 1
	res := importRun(t, planRun{answers: []fakecli.Rule{
		schemaAnswer(schemaJSON(map[string]resourceSchema{"google_cloud_run_v2_service": v1})),
	}})
	msg := runStopped(t, res)
	mentions(t, msg, serviceAddr, "schema_version", "1")
	notPlanned(t, res, workloads)
}

// Scenario: A type the stage's providers don't have
func TestATypeTheStagesProvidersDontHave(t *testing.T) {
	nothing := "google_nothing.tackler"
	files := importFiles(t)
	files[workloads.dir()+"/maintenance.tf"] = realStage(t, workloads.name)[workloads.dir()+"/maintenance.tf"] + importBlock(nothing, serviceID)
	files[descPath] = asJSON(descriptionOf(nothing, serviceID, serviceAttributes()))
	res := importRun(t, planRun{files: files})
	msg := runStopped(t, res)
	mentions(t, msg, "google_nothing")
	notPlanned(t, res, workloads)
}

// valueNotShown checks that value is in none of the run's outputs.
func valueNotShown(t *testing.T, res inproc.Result, value string) {
	t.Helper()
	for name, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr,
		"GITHUB_OUTPUT": res.Output, "GITHUB_STEP_SUMMARY": res.Summary} {
		if strings.Contains(text, value) {
			t.Errorf("%s shows %s", name, value)
		}
	}
}

// Scenario: A type with a sensitive attribute is refused
func TestATypeWithASensitiveAttributeIsRefused(t *testing.T) {
	sensitive := serviceSchema()
	sensitive.sensitive = "template"
	res := importRun(t, planRun{answers: []fakecli.Rule{
		schemaAnswer(schemaJSON(map[string]resourceSchema{"google_cloud_run_v2_service": sensitive})),
	}})
	msg := runStopped(t, res)
	mentions(t, msg, serviceAddr, "template", "sensitive")
	notPlanned(t, res, workloads)
	valueNotShown(t, res, describedValue)
}

// --- Requirement: Descriptions and the state are never shown ---

// Scenario: Values are not shown by Plan (a run that succeeds; one that stops because the
// description misses an attribute)
func TestValuesAreNotShownByPlan(t *testing.T) {
	missing := serviceAttributes()
	delete(missing, "labels")
	stops := importFiles(t)
	stops[descPath] = asJSON(descriptionOf(serviceAddr, serviceID, missing))
	cases := map[string]struct {
		files map[string]string
		stops bool
	}{
		"a run that succeeds":            {importFiles(t), false},
		"a run that misses an attribute": {stops, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			res := importRun(t, planRun{files: c.files})
			if c.stops {
				runStopped(t, res)
			} else {
				succeeded(t, res)
			}
			for _, value := range []string{stateSecret, describedValue} {
				valueNotShown(t, res, value)
				for f, content := range readFiles(t, res.Dir) {
					// The description itself (and the seal's copy of it) aside.
					if content != c.files[descPath] && strings.Contains(content, value) {
						t.Errorf("%s holds %s", f, value)
					}
				}
			}
		})
	}
}

// --- Requirement: OpenTofu's own error reaches the log during an import ---

// Scenario: OpenTofu's error reaches Plan's log during an import (reading the providers'
// schema fails; reading the stage's state fails; writing the seeded copy fails; the plan
// against it fails)
func TestOpenTofusErrorReachesPlansLogDuringAnImport(t *testing.T) {
	failure := fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}
	cases := map[string]planRun{
		"reading the schema fails": {answers: []fakecli.Rule{fakecli.Exact(failure, "tofu", "providers", "schema", "-json").In(workloads.dir())}},
		"reading the state fails":  {answers: []fakecli.Rule{fakecli.Prefix(failure, "tofu", "state", "pull").In(workloads.dir())}},
		// The copy's own calls are answered after the stages' (fallback).
		"writing the copy fails":    {fallback: []fakecli.Rule{fakecli.Prefix(failure, "tofu", "state", "push")}},
		"the plan against it fails": {fallback: []fakecli.Rule{fakecli.Prefix(failure, "tofu", "plan")}},
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			res := importRun(t, r)
			msg := runStopped(t, res)
			mentions(t, msg, "stage 2-workloads", "Error: example failure")
			noCopyLeft(t, res)
		})
	}
}

// --- Requirement: The import is sealed with the plan ---

// Scenario: The record lists the imports
func TestTheRecordListsTheImports(t *testing.T) {
	res := importRun(t, planRun{})
	succeeded(t, res)
	opened := openSeal(t, res, map[string]string{descPath: importFiles(t)[descPath]})
	if opened.Code != 0 {
		t.Fatalf("plan-id open: exit code = %d, want 0\nstderr:\n%s", opened.Code, opened.Stderr)
	}
	sameLines(t, "plan-id open's GITHUB_OUTPUT", opened.Output, "stage=2-workloads", "state-generation=1700000000000003", "modules=",
		"untaint=", "imports="+serviceAddr)
}

// Scenario: A run without imports seals an empty list
func TestARunWithoutImportsSealsAnEmptyList(t *testing.T) {
	res := sealRun(t, planRun{changes: factory.name})
	succeeded(t, res)
	opened := openSeal(t, res)
	if opened.Code != 0 {
		t.Fatalf("plan-id open: exit code = %d, want 0\nstderr:\n%s", opened.Code, opened.Stderr)
	}
	if !hasLine(opened.Output, "imports=") {
		t.Errorf("plan-id open's GITHUB_OUTPUT has no line imports=:\n%s", opened.Output)
	}
}

// Scenario: The plan ID covers the descriptions
func TestThePlanIDCoversTheDescriptions(t *testing.T) {
	spaced := importFiles(t)
	spaced[descPath] += " "
	renamed := importFiles(t)
	renamed["tofu/2-workloads/imports/2026-12-15-signin-service.json"] = renamed[descPath]
	delete(renamed, descPath)
	ids := map[string]string{}
	for name, files := range map[string]map[string]string{"as written": importFiles(t), "a space added": spaced, "renamed": renamed} {
		res := importRun(t, planRun{files: files})
		succeeded(t, res)
		id := planIDOf(t, res)
		if other, ok := ids[id]; ok {
			t.Errorf("the runs %q and %q show the same plan ID %s", other, name, id)
		}
		ids[id] = name
	}
}

// --- Requirement: The sealed imports reach Apply only through the opened plan ---

// Scenario: A description that changed since the plan is refused
func TestADescriptionThatChangedSinceThePlanIsRefused(t *testing.T) {
	res := importRun(t, planRun{})
	succeeded(t, res)
	desc := importFiles(t)[descPath]
	for name, checkout := range map[string]map[string]string{
		"a byte changed":          {descPath: desc + " "},
		"without the description": {},
	} {
		t.Run(name, func(t *testing.T) {
			opened := openSeal(t, res, checkout)
			if opened.Code != 1 {
				t.Fatalf("plan-id open: exit code = %d, want 1\nstderr:\n%s", opened.Code, opened.Stderr)
			}
			mentions(t, opened.Stderr, descPath, "run Setup · Plan again")
			if opened.Output != "" {
				t.Errorf("GITHUB_OUTPUT = %q, want it unchanged (empty)", opened.Output)
			}
			want := []string{workloads.dir() + "/main.tf"}
			if _, ok := checkout[descPath]; ok {
				want = append(want, descPath)
			}
			slices.Sort(want)
			if got := files(t, opened.Path(".")); !slices.Equal(onlyUnder(got, "tofu/"), want) {
				t.Errorf("tofu/ holds %q, want only %q", got, want)
			}
		})
	}
}

// onlyUnder are the paths that start with prefix.
func onlyUnder(paths []string, prefix string) []string {
	var out []string
	for _, p := range paths {
		if strings.HasPrefix(p, prefix) {
			out = append(out, p)
		}
	}
	return out
}
