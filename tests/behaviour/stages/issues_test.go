// Behaviour tests for stage 2's issue types and issue fields, one per scenario of the github-issues
// spec (openspec/specs/github-issues/spec.md), run with Tackler's provider on a liveStage.
package stages_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// issueTargets limit a run to the module planning's issue types and issue fields.
var issueTargets = []string{"-target=module.planning.github_issue_type.this", "-target=module.planning.github_issue_field.this"}

func issueTypeAt(key string) string {
	return `module.planning.github_issue_type.this["` + key + `"]`
}

func issueFieldAt(key string) string {
	return `module.planning.github_issue_field.this["` + key + `"]`
}

// listedIssues are the addresses of what the repository's config/github/issues.yaml lists.
var listedIssues = map[string]bool{
	issueTypeAt("theme"): true, issueTypeAt("capture"): true, issueTypeAt("proposal"): true, issueTypeAt("story"): true,
	issueTypeAt("bug"): true, issueTypeAt("task"): true, issueTypeAt("goal"): true,
	issueFieldAt("capture-kind"): true, issueFieldAt("story-kind"): true, issueFieldAt("task-kind"): true, issueFieldAt("size"): true,
	issueFieldAt("certainty"): true, issueFieldAt("pillar"): true, issueFieldAt("behind-it"): true,
}

// optionNames are the names of a planned field's options, in their order.
func optionNames(field map[string]any) []string {
	var names []string
	options, _ := field["options"].([]any)
	for _, o := range options {
		name, _ := o.(map[string]any)["name"].(string)
		names = append(names, name)
	}
	return names
}

// plannedIssues are the issue types and fields that stage 2 plans to create from an empty state
// without asking GitHub, by address. issues replaces config/github/issues.yaml; "" keeps it.
func plannedIssues(t *testing.T, issues string) map[string]map[string]any {
	t.Helper()
	api := githubapi.New(t)
	s := newLiveStage(t, "2-github", api, "")
	if issues != "" {
		s.plant("2-github", issues, "config/github/issues.yaml")
	}
	s.must(slices.Concat([]string{"plan", "-refresh=false", "-input=false", "-out=plan"}, issueTargets, stage2Inputs)...)
	planned := map[string]map[string]any{}
	for address, c := range moduleChanges(s, "module.planning", "plan") {
		if !slices.Equal(c.Change.Actions, []string{"create"}) {
			t.Errorf("the plan proposes %v for %s, want it created", c.Change.Actions, address)
		}
		planned[address] = c.Change.After
	}
	if reqs := api.Requests(); len(reqs) != 0 {
		t.Errorf("the fake GitHub API received %d requests, want none: %+v", len(reqs), reqs)
	}
	return planned
}

// Requirement: Stage 2 plans the configured issue types and issue fields

// Scenario: Listed issue types and fields are planned
func TestListedIssueTypesAndFieldsArePlanned(t *testing.T) {
	t.Parallel()
	planned := plannedIssues(t, "test.issues.yaml")

	want := map[string]map[string]any{
		issueTypeAt("chore"): {"name": "Chore", "color": "gray", "description": "Upkeep", "enabled": true},
		issueTypeAt("old"):   {"name": "Old", "color": "red", "description": "", "enabled": false},
		issueFieldAt("weight"): {"name": "Weight", "description": "How heavy it is", "visibility": "all", "options": []any{
			map[string]any{"name": "Light", "color": "green", "description": "A day"},
			map[string]any{"name": "Heavy", "color": "red", "description": ""},
		}},
	}
	for address := range planned {
		delete(planned[address], "id")
	}
	if !reflect.DeepEqual(planned, want) {
		t.Errorf("planned %v, want %v", planned, want)
	}
}

// Scenario: The organization's issue types and fields are configured
func TestTheOrganizationsIssueTypesAndFieldsAreConfigured(t *testing.T) {
	t.Parallel()
	planned := plannedIssues(t, "")

	types, fields := map[string]bool{}, map[string][]string{}
	for address, after := range planned {
		name, _ := after["name"].(string)
		if strings.Contains(address, "github_issue_type") {
			types[name], _ = after["enabled"].(bool)
		} else {
			fields[name] = optionNames(after)
		}
	}
	if want := map[string]bool{"Theme": true, "Capture": true, "Proposal": true, "Story": true, "Bug": false, "Task": true, "Goal": false}; !maps.Equal(types, want) {
		t.Errorf("the issue types planned, and whether they are enabled: %v, want %v", types, want)
	}
	want := map[string][]string{
		"Capture kind": {"Signal", "Idea"},
		"Story kind":   {"Feature", "Bug", "Improvement"},
		"Task kind":    {"Change", "Chore", "Docs", "Refactoring", "Design"},
		"Size":         {"Small", "Medium", "Large", "Extra large"},
		"Certainty":    {"High", "Medium", "Low"},
		"Pillar": {
			"Expand span and batch by improving the machinery",
			"Hand over goals, not tasks",
			"The agent sees and acts wherever a human can",
			"Fix the machinery, not the output",
			"Define and enforce the qualities you care about",
			"The agent isn't done until the checks pass",
			"Value flows faster as span and batch grow",
			"Humans spend their time on problems, not reviewing",
			"No human reads or writes code",
		},
		"Behind it": {"Something happened", "Someone asked", "Nothing named"},
	}
	if !reflect.DeepEqual(fields, want) {
		t.Errorf("the issue fields planned, with their options: %v, want %v", fields, want)
	}
}

// Scenario: A text that GitHub would refuse fails the plan
func TestATooLongIssueFieldTextFailsThePlan(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, replaced string
		length         int
		wantErr        string // "" when the plan is made
	}{
		{"longest description", "How heavy it is", 100, ""},
		{"too long a description", "How heavy it is", 101, "at most 100 characters: Weight"},
		{"longest option name", "Heavy", 50, ""},
		{"too long an option name", "Heavy", 51, "at most 50 characters: " + strings.Repeat("x", 51)},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := newLiveStage(t, "2-github", githubapi.New(t), "")
			s.plant("2-github", "test.issues.yaml", "config/github/issues.yaml")
			replaceIn(t, filepath.Join(s.tree, "config", "github", "issues.yaml"), c.replaced, strings.Repeat("x", c.length))
			out, code := tofu(t, s.dir, s.env, slices.Concat([]string{"plan", "-no-color", "-refresh=false", "-input=false"}, issueTargets, stage2Inputs)...)
			if failed := code != 0; failed != (c.wantErr != "") {
				t.Fatalf("the plan failed is %v, want %v\n%s", failed, c.wantErr != "", out)
			}
			// OpenTofu wraps its messages, and marks each line of an error with a bar.
			if said := strings.Join(strings.Fields(strings.ReplaceAll(out, "│", " ")), " "); !strings.Contains(said, c.wantErr) {
				t.Errorf("the plan's error doesn't say %q:\n%s", c.wantErr, out)
			}
		})
	}
}

// Requirement: The live issue types and Capture kind are adopted

// describedTypes are the repository's descriptions of the live issue types, by address.
func describedTypes(t *testing.T) map[string]importdesc.Description {
	t.Helper()
	descs, problems, err := importdesc.Read(root, "tofu/2-github")
	if err != nil || len(problems) > 0 {
		t.Fatalf("stage 2's descriptions: %v %v", err, problems)
	}
	described := map[string]importdesc.Description{}
	for _, d := range descs {
		if strings.HasPrefix(d.To, "module.planning.github_issue_type.") {
			described[d.To] = d
		}
	}
	if len(described) != 7 {
		t.Fatalf("tofu/2-github/imports/ describes %d issue types, want 7", len(described))
	}
	return described
}

// liveIssues is a fake GitHub whose tunnel49 has the described issue types and the type Signal,
// turned off, and the fields Capture kind, as loom's planning made it, and Target date; issue 1
// has the type Capture and the kind Signal. descs get the IDs that the fake gives the types.
func liveIssues(t *testing.T, descs map[string]importdesc.Description) *githubapi.Server {
	t.Helper()
	api := githubapi.New(t)
	api.SetIssueType("tunnel49", githubapi.IssueType{Name: "Signal", Color: "orange"})
	for _, d := range descs {
		var live struct {
			Name, Color, Description string
			Enabled                  bool
		}
		attributes(t, d, &live)
		api.SetIssueType("tunnel49", githubapi.IssueType{Name: live.Name, Color: live.Color, Description: live.Description, Enabled: live.Enabled})
		made, _ := api.IssueTypeNamed("tunnel49", live.Name)
		id, err := json.Marshal(made.NodeID)
		if err != nil {
			t.Fatal(err)
		}
		d.Attributes["id"] = id
	}
	api.SetIssueField("tunnel49", githubapi.IssueField{
		Name: "Capture kind", Description: "What a Capture issue holds: something observed, owed triage, or something wanted, owed nothing",
		Options: []githubapi.IssueFieldOption{
			{Name: "Signal", Color: "orange", Description: "Something observed, such as an incident or an odd result; owed triage: refine it or close it"},
			{Name: "Idea", Color: "pink", Description: "Something wanted; owed nothing, it may wait"},
		},
	})
	api.SetIssueField("tunnel49", githubapi.IssueField{Name: "Target date", DataType: "date"})
	api.SetIssueFieldValue("tunnel49/loom", 1, "Capture kind", "Signal")
	return api
}

// Scenario: The live issue types and Capture kind are taken over
// (With the repository's own maintenance.tf; what the plan reads and the plan itself are compared as
// Apply compares them, as in TestTheWeaveProjectIsImported.)
func TestTheLiveIssueTypesAndCaptureKindAreTakenOver(t *testing.T) {
	t.Parallel()
	descs := describedTypes(t)
	api := liveIssues(t, descs)
	signal, _ := api.IssueTypeNamed("tunnel49", "Signal")
	date, _ := api.IssueFieldNamed("tunnel49", "Target date")
	kind, _ := api.IssueFieldNamed("tunnel49", "Capture kind")
	sealed, _ := seededPlan(t, "module.planning", issueTargets, descs)

	s := newLiveStage(t, "2-github", api, "")
	maintenance, err := os.ReadFile(filepath.Join(root, "tofu", "2-github", "maintenance.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.dir, "maintenance.tf"), maintenance, 0o644); err != nil {
		t.Fatal(err)
	}
	s.must(slices.Concat([]string{"plan", "-input=false", "-out=plan"}, issueTargets, stage2Inputs)...)
	fresh := []byte(s.must("show", "-json", "plan"))

	// changed are the types configured otherwise than described; the others are only imported.
	changed := map[string]bool{}
	for address, configured := range plannedIssues(t, "") {
		if d, described := descs[address]; described {
			var live map[string]any
			attributes(t, d, &live)
			delete(live, "id")
			delete(configured, "id")
			changed[address] = !reflect.DeepEqual(configured, live)
		}
	}
	if !changed[issueTypeAt("goal")] || !changed[issueTypeAt("bug")] {
		t.Errorf("the types configured otherwise than described: %v, want Goal and Bug among them", changed)
	}
	updates := 0
	changes := moduleChanges(s, "module.planning", "plan")
	if len(changes) != len(listedIssues) {
		t.Errorf("the plan holds %d issue types and fields, want %d", len(changes), len(listedIssues))
	}
	for address, c := range changes {
		want := []string{"no-op"}
		switch {
		case changed[address]:
			want = []string{"update"}
			updates++
		case strings.Contains(address, "github_issue_field"):
			want = []string{"create"}
		}
		if _, imported := descs[address]; imported != (len(c.Change.Importing) > 0) || !slices.Equal(c.Change.Actions, want) {
			t.Errorf("the plan proposes %v for %s, importing %s, want %v, the types imported", c.Change.Actions, address, c.Change.Importing, want)
		}
	}
	list, ids := slices.Collect(maps.Values(descs)), map[string]string{}
	for _, d := range list {
		ids[d.To] = d.ID
	}
	if differ, err := stage.LiveDifferences(fresh, list); err != nil || len(differ) != 0 {
		t.Errorf("the imported types differ from their descriptions: %+v (%v)", differ, err)
	}
	if differ, err := stage.CompareImporting(sealed, fresh, ids); err != nil || len(differ) != 0 {
		t.Errorf("the plan differs from the sealed one: %+v (%v)", differ, err)
	}

	s.must("apply", "-input=false", "-var=token_labels=none", "-var=token_repos=none", "-var=token_planning=none", "plan")

	made := map[string]int{}
	for _, r := range api.Requests() {
		if r.Method != http.MethodGet {
			made[r.Method+" "+r.Path]++
		}
	}
	if want := map[string]int{"POST /orgs/tunnel49/issue-fields": 6, "POST /graphql": updates}; !maps.Equal(made, want) {
		t.Errorf("the writes %v, want %v: the six new fields made and the types configured otherwise updated", made, want)
	}
	for _, name := range []string{"Goal", "Bug"} {
		if off, _ := api.IssueTypeNamed("tunnel49", name); off.Enabled {
			t.Errorf("the type %s is %+v, want it turned off", name, off)
		}
	}
	if now, _ := api.IssueFieldNamed("tunnel49", "Capture kind"); !reflect.DeepEqual(now, kind) {
		t.Errorf("Capture kind is %+v, want it as it was, %+v", now, kind)
	}
	if v := api.IssueFieldValue("tunnel49/loom", 1, "Capture kind"); v != "Signal" {
		t.Errorf("issue 1 has the Capture kind %q, want Signal", v)
	}
	if now, _ := api.IssueTypeNamed("tunnel49", "Signal"); now != signal {
		t.Errorf("the type Signal is %+v, want it as it was, %+v", now, signal)
	}
	if now, _ := api.IssueFieldNamed("tunnel49", "Target date"); !reflect.DeepEqual(now, date) {
		t.Errorf("the field Target date is %+v, want it as it was, %+v", now, date)
	}
	s.must(slices.Concat([]string{"plan", "-input=false", "-out=again"}, issueTargets, stage2Inputs)...)
	for address, c := range moduleChanges(s, "module.planning", "again") {
		if !slices.Equal(c.Change.Actions, []string{"no-op"}) {
			t.Errorf("planned again, %s has %v, want no change", address, c.Change.Actions)
		}
	}
}

// Requirement: An issue type or field taken out of the configuration stays on GitHub

// Scenario: An issue type and a field taken out stay on GitHub
func TestAnIssueTypeAndAFieldTakenOutStayOnGitHub(t *testing.T) {
	t.Parallel()
	api := githubapi.New(t)
	api.SetIssueType("tunnel49", githubapi.IssueType{Name: "Signal", Color: "orange"})
	api.SetIssueField("tunnel49", githubapi.IssueField{Name: "Target date", DataType: "date"})
	s := newLiveStage(t, "2-github", api, "")
	apply := slices.Concat([]string{"apply", "-input=false", "-auto-approve"}, issueTargets, stage2Inputs)

	s.plant("2-github", "test.issues.yaml", "config/github/issues.yaml")
	s.must(apply...)
	chore, madeType := api.IssueTypeNamed("tunnel49", "Chore")
	weight, madeField := api.IssueFieldNamed("tunnel49", "Weight")
	if !madeType || !madeField {
		t.Fatalf("the first apply made the type Chore: %v, the field Weight: %v, want both", madeType, madeField)
	}

	s.plant("2-github", "none.issues.yaml", "config/github/issues.yaml")
	before := len(api.Requests())
	s.must(apply...)

	noWrite(t, api.Requests()[before:])
	if now, _ := api.IssueTypeNamed("tunnel49", "Chore"); now != chore {
		t.Errorf("the type Chore is %+v, want it kept, %+v", now, chore)
	}
	if now, _ := api.IssueFieldNamed("tunnel49", "Weight"); !reflect.DeepEqual(now, weight) {
		t.Errorf("the field Weight is %+v, want it kept, %+v", now, weight)
	}
	if state := s.must("state", "list"); strings.Contains(state, "github_issue_") {
		t.Errorf("the state still holds an issue type or field:\n%s", state)
	}
}
