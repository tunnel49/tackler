// Behaviour tests for stage 2's GitHub Projects, one per scenario of the github-projects spec
// (openspec/specs/github-projects/spec.md), run as labels_test.go runs the labels' scenarios.
package stages_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// weaveProject is the Weave project's address in stage 2.
const weaveProject = `module.planning.github_project.this["weave"]`

// projectTargets limit a run to the module planning's GitHub Projects: its issue types and issue
// fields have tests of their own (issues_test.go).
var projectTargets = []string{
	"-target=module.planning.github_project.this", "-target=module.planning.github_project_status_options.this",
	"-target=module.planning.github_project_field.this", "-target=module.planning.github_project_view.this",
}

// Requirement: Stage 2 plans the configured projects

// Scenario: Each configured project is planned
func TestEachConfiguredProjectIsPlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:     "Each configured project is planned",
		stage:    "2-github",
		file:     "configured-projects.tftest.hcl",
		projects: "board-and-plain.projects.yaml",
	})
}

// Scenario: The Weave project is configured
func TestTheWeaveProjectIsConfigured(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The Weave project is configured",
		stage: "2-github",
		file:  "weave-project-configured.tftest.hcl",
	})
}

// Requirement: Stage 2 plans the configured Status options and views

// Scenario: Listed Status options and views are planned
// Scenario: A listed field is planned
func TestListedStatusOptionsAndViewsArePlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:     "Listed Status options and views are planned",
		stage:    "2-github",
		file:     "listed-views.tftest.hcl",
		projects: "board-with-views.projects.yaml",
	})
}

// Scenario: The Weave project's Status options and views are configured
// Scenario: The Weave project's field PR kind is configured
func TestTheWeaveProjectsStatusOptionsAndViewsAreConfigured(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The Weave project's Status options and views are configured",
		stage: "2-github",
		file:  "weave-views-configured.tftest.hcl",
	})
}

// Requirement: A changed project is corrected in place

// Scenario: A new title updates in place
// (As "A turned-off setting updates in place", with the helper module set-projects/.)
func TestANewTitleUpdatesInPlace(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:     "A new title updates in place",
		stage:    "2-github",
		file:     "new-project-title.tftest.hcl",
		projects: "board-and-plain.projects.yaml",
		planRun:  "plan_with_the_new_title",
		want: []string{
			`# module.planning.github_project.this["board"] will be updated in-place
			~ resource "github_project" "this" {
			      id                = "1"
			    ~ title             = "Board" -> "Roadmap"
			      # (2 unchanged attributes hidden)
			  }`,
			"Plan: 0 to add, 1 to change, 0 to destroy.",
		},
	})
}

// Requirement: A project taken out of the configuration is left as it is

// Scenario: A project taken out is left untouched on GitHub
// (On a liveStage, as "A repository taken out is left untouched on GitHub".)
func TestAProjectTakenOutIsLeftUntouchedOnGitHub(t *testing.T) {
	t.Parallel()
	api := githubapi.New(t)
	api.SetProject("tunnel49", githubapi.Project{Number: 7, Title: "Old"})
	api.SetProject("tunnel49", githubapi.Project{Number: 8, Title: "Old"})
	s := newLiveStage(t, "2-github", api, "")
	apply := slices.Concat([]string{"apply", "-input=false", "-auto-approve"}, projectTargets, stage2Inputs)

	s.plant("2-github", "board-and-plain.projects.yaml", "config/github/projects.yaml")
	s.must(apply...)
	if p, _ := api.ProjectNumbered("tunnel49", 8); p.Title != "Plain" {
		t.Fatalf("after the first apply project 8 is titled %q, want Plain", p.Title)
	}

	s.plant("2-github", "board-only.projects.yaml", "config/github/projects.yaml")
	before := len(api.Requests())
	s.must(apply...)

	noWrite(t, api.Requests()[before:])
	if p, _ := api.ProjectNumbered("tunnel49", 8); p.Title != "Plain" {
		t.Errorf("project 8 is titled %q, want it kept as it was, Plain", p.Title)
	}
	if state := s.must("state", "list"); strings.Contains(state, `github_project.this["plain"]`) {
		t.Errorf("the state still holds plain:\n%s", state)
	}
}

// Requirement: Taking Status options or a view out of the configuration

// Scenario: Status options taken out stay on GitHub, a view taken out is deleted
// Scenario: A field taken out stays on GitHub
func TestStatusOptionsTakenOutStayAndAViewTakenOutIsDeleted(t *testing.T) {
	t.Parallel()
	api := githubapi.New(t)
	api.SetProject("tunnel49", githubapi.Project{Number: 7, Title: "Board"})
	api.SetProject("tunnel49", githubapi.Project{Number: 8, Title: "Plain"})
	api.SetProjectField("tunnel49", 7, githubapi.ProjectField{Name: "Status"})
	api.SetProjectField("tunnel49", 7, githubapi.ProjectField{Name: "Type", DataType: "issue_type"})
	api.SetProjectField("tunnel49", 7, githubapi.ProjectField{Name: "Labels", DataType: "labels"})
	s := newLiveStage(t, "2-github", api, "")
	apply := slices.Concat([]string{"apply", "-input=false", "-auto-approve"}, projectTargets, stage2Inputs)

	s.plant("2-github", "board-with-views.projects.yaml", "config/github/projects.yaml")
	s.must(apply...)
	options, _ := api.ProjectFieldNamed("tunnel49", 7, "Status")
	if got := viewNames(api, 7); !slices.Equal(got, []string{"Lanes", "Open"}) || len(options.Options) != 2 {
		t.Fatalf("after the first apply project 7 has the views %v and the options %+v, want Lanes, Open and two options", got, options.Options)
	}

	size, ok := api.ProjectFieldNamed("tunnel49", 7, "Size")
	if !ok || len(size.Options) != 2 {
		t.Fatalf("after the first apply project 7's field Size is %+v, want it with two options", size)
	}

	s.plant("2-github", "board-with-one-view.projects.yaml", "config/github/projects.yaml")
	before := len(api.Requests())
	s.must(apply...)

	if got := projectWrites(api.Requests()[before:]); len(got) != 1 || !strings.Contains(got[0], "deleteProjectV2View") {
		t.Errorf("the second apply wrote %v, want only the view's deletion", got)
	}
	if got := viewNames(api, 7); !slices.Equal(got, []string{"Lanes"}) {
		t.Errorf("project 7 has the views %v, want only Lanes", got)
	}
	if now, _ := api.ProjectFieldNamed("tunnel49", 7, "Status"); !reflect.DeepEqual(now, options) {
		t.Errorf("project 7's Status field is %+v, want it kept, %+v", now, options)
	}
	if now, _ := api.ProjectFieldNamed("tunnel49", 7, "Size"); !reflect.DeepEqual(now, size) {
		t.Errorf("project 7's field Size is %+v, want it kept, %+v", now, size)
	}
}

// viewNames are the names of the views of tunnel49's project number, sorted.
func viewNames(api *githubapi.Server, number int) []string {
	var names []string
	for _, v := range api.ProjectViews("tunnel49", number) {
		names = append(names, v.Name)
	}
	slices.Sort(names)
	return names
}

// projectWrites are the bodies of the requests that write: neither a GET nor a GraphQL query.
func projectWrites(requests []githubapi.Request) []string {
	var bodies []string
	for _, r := range requests {
		if r.Method != http.MethodGet && !strings.HasPrefix(r.Body, `{"query":"query `) {
			bodies = append(bodies, r.Body)
		}
	}
	return bodies
}

// noWrite fails the test for each request that isn't a GET.
func noWrite(t *testing.T, requests []githubapi.Request) {
	t.Helper()
	for _, r := range requests {
		if r.Method != http.MethodGet {
			t.Errorf("sent %s %s %s, want no write", r.Method, r.Path, r.Body)
		}
	}
}

// Requirement: Stage 2 plans projects without GitHub

// Scenario: Projects are planned with no request to GitHub
func TestProjectsArePlannedWithNoRequestToGitHub(t *testing.T) {
	t.Parallel()
	api := githubapi.New(t)
	s := newLiveStage(t, "2-github", api, "")
	s.must(append([]string{"plan", "-refresh=false", "-input=false", "-out=plan"}, stage2Inputs...)...)

	got := labelChange(t, s.changes("plan"), weaveProject).Change
	if !slices.Equal(got.Actions, []string{"create"}) || got.After["number"] != 2.0 || got.After["title"] != "Weave" {
		t.Errorf("the plan proposes %v of %v, want project 2 titled Weave created", got.Actions, got.After)
	}
	if reqs := api.Requests(); len(reqs) != 0 {
		t.Errorf("the fake GitHub API received %d requests, want none: %+v", len(reqs), reqs)
	}
}

// Requirement: The live Weave project is adopted unchanged

// The addresses of the Weave project's Status options, field and views in stage 2.
const (
	weaveOptions = `module.planning.github_project_status_options.this["weave"]`
	weaveKind    = `module.planning.github_project_field.this["weave/pr-kind"]`
	weaveBoard   = `module.planning.github_project_view.this["weave/board"]`
	weaveByType  = `module.planning.github_project_view.this["weave/by-type"]`
	weavePulls   = `module.planning.github_project_view.this["weave/pull-requests"]`
	weaveNeeds   = `module.planning.github_project_view.this["weave/needs-approval"]`
	weaveStarred = `module.planning.github_project_view.this["weave/starred"]`
)

// listedProjects are the addresses of what the repository's config/github/projects.yaml lists.
var listedProjects = map[string]bool{weaveProject: true, weaveOptions: true, weaveKind: true, weaveBoard: true, weaveByType: true, weavePulls: true, weaveNeeds: true, weaveStarred: true}

// describedWeave are the repository's descriptions of the Weave project's objects, by address.
func describedWeave(t *testing.T) map[string]importdesc.Description {
	t.Helper()
	descs, problems, err := importdesc.Read(root, "tofu/2-github")
	if err != nil || len(problems) > 0 {
		t.Fatalf("stage 2's descriptions: %v %v", err, problems)
	}
	weave := map[string]importdesc.Description{}
	for _, d := range descs {
		if strings.HasPrefix(d.To, "module.planning.github_project") {
			weave[d.To] = d
		}
	}
	for _, address := range []string{weaveProject, weaveOptions, weaveBoard, weaveByType} {
		if _, ok := weave[address]; !ok {
			t.Fatalf("tofu/2-github/imports/ holds no description of %s", address)
		}
	}
	return weave
}

// attributes reads a description's attributes into v, by their names.
func attributes(t *testing.T, d importdesc.Description, v any) {
	t.Helper()
	data, err := json.Marshal(d.Attributes)
	if err == nil {
		err = json.Unmarshal(data, v)
	}
	if err != nil {
		t.Fatalf("the description of %s: %v", d.To, err)
	}
}

// seededPlan is `tofu show -json` of stage 2 planned with refresh off against a state that holds
// descs, seeded as Plan seeds it (stage.Seed), with the arguments targets, and module's changes by address.
func seededPlan(t *testing.T, module string, targets []string, descs map[string]importdesc.Description) ([]byte, map[string]planChange) {
	t.Helper()
	s := newLiveStage(t, "2-github", githubapi.New(t), "")
	empty := `{"version":4,"terraform_version":"1.13.0","serial":1,"lineage":"weave-project-test","outputs":{},"resources":[]}`
	seeded, err := stage.Seed([]byte(empty), slices.Collect(maps.Values(descs)))
	if err != nil {
		t.Fatalf("stage.Seed: %v", err)
	}
	f := filepath.Join(t.TempDir(), "seeded.tfstate")
	if err := os.WriteFile(f, seeded, 0o600); err != nil {
		t.Fatal(err)
	}
	s.must("state", "push", f)
	s.must(slices.Concat([]string{"plan", "-refresh=false", "-input=false", "-out=plan"}, targets, stage2Inputs)...)
	return []byte(s.must("show", "-json", "plan")), moduleChanges(s, module, "plan")
}

// moduleChanges are the changes of module in the saved plan, by address.
func moduleChanges(s *liveStage, module, plan string) map[string]planChange {
	s.t.Helper()
	changes := map[string]planChange{}
	for _, c := range s.changes(plan) {
		if strings.HasPrefix(c.Address, module+".") {
			changes[c.Address] = c
		}
	}
	return changes
}

// Scenario: The described Weave project plans no change to the project
// Scenario: The By type view is planned to be replaced
func TestTheDescribedWeaveProjectPlansNoChangeToTheProject(t *testing.T) {
	t.Parallel()
	_, changes := seededPlan(t, "module.planning", projectTargets, describedWeave(t))
	want := map[string][]string{
		weaveProject: {"no-op"}, weaveOptions: {"update"}, weaveKind: {"create"}, weaveBoard: {"update"}, weaveByType: {"delete", "create"}, weavePulls: {"create"}, weaveNeeds: {"create"}, weaveStarred: {"create"},
	}
	for address, c := range changes {
		if !slices.Equal(c.Change.Actions, want[address]) {
			t.Errorf("the plan proposes %v for %s, from %v to %v, want %v", c.Change.Actions, address, c.Change.Before, c.Change.After, want[address])
		}
	}
	if len(changes) != len(want) {
		t.Errorf("the plan holds %d planning objects, want %d", len(changes), len(want))
	}
}

// liveWeave is a fake GitHub that holds the Weave project as described, its view By type grouped
// by Type, which GitHub doesn't show, and each view at its described number.
func liveWeave(t *testing.T, descs map[string]importdesc.Description) *githubapi.Server {
	t.Helper()
	var project struct {
		Number           int
		Title            string
		ShortDescription string `json:"short_description"`
	}
	attributes(t, descs[weaveProject], &project)
	api := githubapi.New(t)
	api.SetProject("tunnel49", githubapi.Project{Number: project.Number, Title: project.Title, ShortDescription: project.ShortDescription})

	var status struct {
		Options []struct{ Name, Color, Description string }
	}
	attributes(t, descs[weaveOptions], &status)
	field := githubapi.ProjectField{Name: "Status"}
	for _, o := range status.Options {
		field.Options = append(field.Options, githubapi.ProjectOption{Name: o.Name, Color: o.Color, Description: o.Description})
	}
	api.SetProjectField("tunnel49", project.Number, field)
	api.SetProjectField("tunnel49", project.Number, githubapi.ProjectField{Name: "Type", DataType: "issue_type"})
	// The fields that GitHub gives every project and that the views show.
	for name, dataType := range map[string]string{"Labels": "labels", "Repository": "repository", "Reviewers": "reviewers", "Linked pull requests": "linked_pull_requests", "Sub-issues progress": "sub_issues_progress"} {
		api.SetProjectField("tunnel49", project.Number, githubapi.ProjectField{Name: name, DataType: dataType})
	}

	at := map[int]githubapi.ProjectView{}
	last := 0
	for _, address := range []string{weaveBoard, weaveByType} {
		var v struct {
			ID, Name, Layout, Filter string
			VerticalGroupBy          string `json:"vertical_group_by"`
		}
		attributes(t, descs[address], &v)
		number, err := strconv.Atoi(strings.TrimPrefix(v.ID, "2/"))
		if err != nil {
			t.Fatalf("the described id of %s is %q, want 2/<view number>", address, v.ID)
		}
		view := githubapi.ProjectView{Name: v.Name, Layout: v.Layout, Filter: v.Filter, VerticalGroupBy: v.VerticalGroupBy}
		if address == weaveByType {
			view.GroupBy = "Type"
		}
		at[number], last = view, max(last, number)
	}
	// The fake numbers views as they come, so views since deleted took the other numbers.
	for n := 1; n <= last; n++ {
		v, ok := at[n]
		if !ok {
			v = githubapi.ProjectView{Name: fmt.Sprintf("deleted %d", n), Layout: "table"}
		}
		api.SetProjectView("tunnel49", project.Number, v)
	}
	for n := 1; n <= last; n++ {
		api.DeleteProjectView("tunnel49", project.Number, fmt.Sprintf("deleted %d", n))
	}
	return api
}

// onlyTheseWrites says whether writes set the Status options, make the field PR kind, change one view, delete one and make By type, Pull requests,
// Needs approval and Starred, in any order but with By type made after the delete, and the views grouped by the field after the field.
func onlyTheseWrites(writes []string) bool {
	at := func(text string) int {
		return slices.IndexFunc(writes, func(w string) bool { return strings.Contains(w, text) })
	}
	deleted, byType := at("deleteProjectV2View"), at(`"name":"By type"`)
	pulls, needs := at(`"name":"Pull requests"`), at(`"name":"Needs approval"`)
	starred := at(`"name":"Starred"`)
	updated, field := at("updateProjectV2View"), at("createProjectV2Field")
	options := at(`"name":"Draft"`)
	return len(writes) == 8 && options >= 0 && strings.Contains(writes[options], "updateProjectV2Field") && starred >= 0 && field >= 0 && field < pulls && field < needs && updated >= 0 && deleted >= 0 && deleted < byType
}

// statusOptionIDs are the IDs of project 2's Status options, by name.
func statusOptionIDs(t *testing.T, api *githubapi.Server) map[string]string {
	t.Helper()
	field, ok := api.ProjectFieldNamed("tunnel49", 2, "Status")
	if !ok || len(field.Options) == 0 {
		t.Fatal("project 2 has no Status options")
	}
	ids := map[string]string{}
	for _, o := range field.Options {
		ids[o.Name] = o.ID
	}
	return ids
}

// Scenario: The Weave project is imported with one Status option more
// Scenario: The By type view is imported and replaced
// Scenario: The field is made before the views grouped by it
// (With the repository's own maintenance.tf, whose import blocks the harness takes out of the
// stage's copy; what the plan reads is compared as Apply compares it, stage.LiveDifferences, and
// the plan with the one Plan seals, stage.CompareImporting.)
func TestTheWeaveProjectIsImported(t *testing.T) {
	t.Parallel()
	descs := describedWeave(t)
	api := liveWeave(t, descs)
	live, _ := api.ProjectNumbered("tunnel49", 2)
	id, err := json.Marshal(live.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	descs[weaveProject].Attributes["id"] = id
	sealed, _ := seededPlan(t, "module.planning", projectTargets, descs)

	s := newLiveStage(t, "2-github", api, "")
	maintenance, err := os.ReadFile(filepath.Join(root, "tofu", "2-github", "maintenance.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.dir, "maintenance.tf"), maintenance, 0o644); err != nil {
		t.Fatal(err)
	}
	s.must(slices.Concat([]string{"plan", "-input=false", "-out=plan"}, projectTargets, stage2Inputs)...)
	fresh := []byte(s.must("show", "-json", "plan"))

	for address, c := range moduleChanges(s, "module.planning", "plan") {
		if address == weaveKind || address == weavePulls || address == weaveNeeds || address == weaveStarred {
			continue // made, not imported
		}
		want := []string{"no-op"}
		switch address {
		case weaveByType:
			want = []string{"delete", "create"}
		case weaveOptions, weaveBoard:
			want = []string{"update"}
		}
		if len(c.Change.Importing) == 0 || !slices.Equal(c.Change.Actions, want) {
			t.Errorf("the plan proposes %v for %s, importing %s, want an import with %v", c.Change.Actions, address, c.Change.Importing, want)
		}
	}
	list, ids := slices.Collect(maps.Values(descs)), map[string]string{}
	for _, d := range list {
		ids[d.To] = d.ID
	}
	if differ, err := stage.LiveDifferences(fresh, list); err != nil || len(differ) != 0 {
		t.Errorf("the imported objects differ from their descriptions: %+v (%v)", differ, err)
	}
	if differ, err := stage.CompareImporting(sealed, fresh, ids); err != nil || len(differ) != 0 {
		t.Errorf("the plan differs from the sealed one: %+v (%v)", differ, err)
	}

	before := statusOptionIDs(t, api)
	// The saved plan holds every input but the ephemeral tokens.
	s.must("apply", "-input=false", "-var=token_labels=none", "-var=token_repos=none", "-var=token_planning=none", "plan")
	if got := projectWrites(api.Requests()); !onlyTheseWrites(got) {
		t.Errorf("the writes %v, want only the Status options set, PR kind made, Board changed, By type deleted and made, Starred made, and Pull requests and Needs approval made after PR kind", got)
	}
	// An option sent without its ID is a new one, and the items that had it lose their Status.
	after := statusOptionIDs(t, api)
	for name, id := range before {
		if after[name] != id {
			t.Errorf("the Status option %s has the ID %q after the apply, want %q", name, after[name], id)
		}
	}
	if got := viewNames(api, 2); !slices.Equal(got, []string{"Board", "By type", "Needs approval", "Pull requests", "Starred"}) {
		t.Errorf("project 2 has the views %v, want Board, By type, Needs approval, Pull requests and Starred once each", got)
	}
	for _, v := range api.ProjectViews("tunnel49", 2) {
		if v.Name == "By type" && v.GroupBy != "Type" {
			t.Errorf("By type is grouped by %q, want Type", v.GroupBy)
		}
	}
	state := s.must("state", "pull")
	for address, d := range descs {
		if !strings.Contains(s.must("state", "list"), address) {
			t.Errorf("the state doesn't hold %s", address)
		}
		// The description names the provider configuration as the state writes it.
		provider, err := json.Marshal(d.Provider)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(state, `"provider":`+string(provider)) {
			t.Errorf("the state doesn't record the described provider %s", provider)
		}
	}
	s.must(slices.Concat([]string{"plan", "-input=false", "-out=again"}, projectTargets, stage2Inputs)...)
	for address, c := range moduleChanges(s, "module.planning", "again") {
		if !slices.Equal(c.Change.Actions, []string{"no-op"}) {
			t.Errorf("planned again, %s has %v, want no change", address, c.Change.Actions)
		}
	}
}
