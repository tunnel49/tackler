// Behaviour tests for the Plan side of change import-declared-state
// (openspec/changes/import-declared-state/specs/stage-import/spec.md): an import run plans the
// repository's own tofu/2-workloads/ with an import block in its maintenance.tf and the
// description in its imports/ directory, as the spec's conventions name them. They call
// stage.Main in-process with the in-process fakes, as untaint_test.go does.
package behaviour_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/inproc"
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
	r.answers = append(r.answers, pull(importState))
	if r.show == "" {
		r.show = showJSON(nil, false)
	}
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
