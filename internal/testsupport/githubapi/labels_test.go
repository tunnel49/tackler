package githubapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

func post(t *testing.T, url, token, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(data)
}

func TestServesALabelAsGitHubDoes(t *testing.T) {
	api := githubapi.New(t)
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "bug", Color: "d73a4a"})

	code, body := get(t, api.URL()+"/repos/tunnel49/tackler/labels/BUG", "t")
	if code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got["name"] != "bug" || got["color"] != "d73a4a" || got["description"] != nil {
		t.Errorf("label = %v", got)
	}

	if code, _ := get(t, api.URL()+"/repos/tunnel49/tackler/labels/missing", "t"); code != http.StatusNotFound {
		t.Errorf("a missing label: status %d, want 404", code)
	}
	if code, _ := get(t, api.URL()+"/repos/tunnel49/hidden/labels", "t"); code != http.StatusNotFound {
		t.Errorf("an unknown repository's labels: status %d, want 404", code)
	}
	code, body = get(t, api.URL()+"/repos/tunnel49/tackler/labels", "t")
	if code != http.StatusOK || !strings.Contains(body, `"name":"bug"`) {
		t.Errorf("the list: status %d, body %s", code, body)
	}
}

func TestCreatesALabelAndRecordsTheRequest(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")
	body := `{"name":"tackler:smoke","color":"0e8a16","description":"Proves the path"}`

	code, out := post(t, api.URL()+"/repos/tunnel49/tackler/labels", "write-token", body)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, out)
	}
	want := []githubapi.Label{{Name: "tackler:smoke", Color: "0e8a16", Description: "Proves the path"}}
	if got := api.Labels("tunnel49/tackler"); !reflect.DeepEqual(got, want) {
		t.Errorf("labels = %v, want %v", got, want)
	}
	reqs := api.Requests()
	if len(reqs) != 1 || reqs[0].Method != http.MethodPost || reqs[0].Body != body || reqs[0].Token != "write-token" {
		t.Errorf("requests = %+v", reqs)
	}

	if code, _ := post(t, api.URL()+"/repos/tunnel49/tackler/labels", "t", body); code != http.StatusUnprocessableEntity {
		t.Errorf("a label that exists: status %d, want 422", code)
	}
	if code, _ := post(t, api.URL()+"/repos/tunnel49/hidden/labels", "t", body); code != http.StatusNotFound {
		t.Errorf("an unknown repository: status %d, want 404", code)
	}
}

func TestEditsOnlyTheFieldsAPatchNames(t *testing.T) {
	api := githubapi.New(t)
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "tackler:smoke", Color: "ff0000", Description: "Proves the path"})
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "bug", Color: "d73a4a"})

	code, out := do(t, http.MethodPatch, api.URL()+"/repos/tunnel49/tackler/labels/tackler:smoke", "write-token", `{"color":"0e8a16"}`)
	if code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, out)
	}
	want := []githubapi.Label{
		{Name: "bug", Color: "d73a4a"},
		{Name: "tackler:smoke", Color: "0e8a16", Description: "Proves the path"},
	}
	if got := api.Labels("tunnel49/tackler"); !reflect.DeepEqual(got, want) {
		t.Errorf("labels = %v, want %v", got, want)
	}
	reqs := api.Requests()
	if len(reqs) != 1 || reqs[0].Method != http.MethodPatch || reqs[0].Path != "/repos/tunnel49/tackler/labels/tackler:smoke" || reqs[0].Body != `{"color":"0e8a16"}` {
		t.Errorf("requests = %+v", reqs)
	}

	if code, _ := do(t, http.MethodPatch, api.URL()+"/repos/tunnel49/tackler/labels/missing", "t", `{"color":"0e8a16"}`); code != http.StatusNotFound {
		t.Errorf("a missing label: status %d, want 404", code)
	}
	if code, _ := do(t, http.MethodPatch, api.URL()+"/repos/tunnel49/tackler/labels/bug", "t", `{"new_name":"tackler:smoke"}`); code != http.StatusUnprocessableEntity {
		t.Errorf("a new name already taken: status %d, want 422", code)
	}
	if code, _ := do(t, http.MethodPut, api.URL()+"/repos/tunnel49/tackler/labels/bug", "t", `{"color":"000000"}`); code != http.StatusMethodNotAllowed {
		t.Errorf("a PUT: status %d, want 405", code)
	}
}

func TestDeleteLabelTakesALabelOutWithoutARequest(t *testing.T) {
	api := githubapi.New(t)
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "tackler:smoke", Color: "0e8a16", Description: "Proves the path"})
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "bug", Color: "d73a4a"})

	api.DeleteLabel("tunnel49/tackler", "TACKLER:SMOKE")
	api.DeleteLabel("tunnel49/tackler", "missing")
	api.DeleteLabel("tunnel49/hidden", "bug")

	want := []githubapi.Label{{Name: "bug", Color: "d73a4a"}}
	if got := api.Labels("tunnel49/tackler"); !reflect.DeepEqual(got, want) {
		t.Errorf("labels = %v, want %v", got, want)
	}
	if got := api.Labels("tunnel49/hidden"); got != nil {
		t.Errorf("a repository that didn't exist holds %v, want none made", got)
	}
	if reqs := api.Requests(); len(reqs) != 0 {
		t.Errorf("requests = %+v, want none", reqs)
	}
	if code, _ := get(t, api.URL()+"/repos/tunnel49/tackler/labels/tackler:smoke", "t"); code != http.StatusNotFound {
		t.Errorf("the deleted label: status %d, want 404", code)
	}
}

func TestServesARepository(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")

	code, body := get(t, api.URL()+"/repos/tunnel49/tackler", "t")
	if code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var got struct {
		FullName string `json:"full_name"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("body %s: %v", body, err)
	}
	if got.FullName != "tunnel49/tackler" {
		t.Errorf("full_name = %q, want tunnel49/tackler", got.FullName)
	}
	if code, _ := get(t, api.URL()+"/repos/tunnel49/missing", "t"); code != http.StatusNotFound {
		t.Errorf("a repository that doesn't exist: status %d, want 404", code)
	}
	if code, _ := post(t, api.URL()+"/repos/tunnel49/tackler", "t", `{}`); code != http.StatusMethodNotAllowed {
		t.Errorf("a POST to the repository: status %d, want 405", code)
	}
}

func TestAHiddenRepositoryAnswersNotFoundAndKeepsItsLabels(t *testing.T) {
	api := githubapi.New(t)
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "bug", Color: "d73a4a"})
	api.SetLabel("tunnel49/other", githubapi.Label{Name: "bug", Color: "d73a4a"})

	api.HideRepo("TUNNEL49/Tackler")

	for _, path := range []string{"/repos/tunnel49/tackler", "/repos/tunnel49/tackler/labels", "/repos/tunnel49/tackler/labels/bug"} {
		if code, body := get(t, api.URL()+path, "t"); code != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404 (body %s)", path, code, body)
		}
	}
	if code, _ := post(t, api.URL()+"/repos/tunnel49/tackler/labels", "t", `{"name":"new"}`); code != http.StatusNotFound {
		t.Errorf("a POST of a label: status %d, want 404", code)
	}
	if code, _ := do(t, http.MethodPatch, api.URL()+"/repos/tunnel49/tackler/labels/bug", "t", `{"color":"000000"}`); code != http.StatusNotFound {
		t.Errorf("a PATCH of a label: status %d, want 404", code)
	}
	want := []githubapi.Label{{Name: "bug", Color: "d73a4a"}}
	if got := api.Labels("tunnel49/tackler"); !reflect.DeepEqual(got, want) {
		t.Errorf("the hidden repository's labels = %v, want %v kept", got, want)
	}
	if code, _ := get(t, api.URL()+"/repos/tunnel49/other/labels/bug", "t"); code != http.StatusOK {
		t.Errorf("another repository's label: status %d, want 200", code)
	}

	api.HideRepo("tunnel49/new")
	if got := api.Labels("tunnel49/new"); got == nil {
		t.Error("HideRepo of a new repository made none, want it to exist with no labels")
	}
}

func TestARenameKeepsTheLabelOnItsIssues(t *testing.T) {
	api := githubapi.New(t)
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "tackler:smoke", Color: "0e8a16"})
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "bug", Color: "d73a4a"})
	api.LabelIssue("tunnel49/tackler", 1, "bug")
	api.LabelIssue("tunnel49/tackler", 1, "TACKLER:SMOKE")
	api.LabelIssue("tunnel49/tackler", 1, "bug")
	api.LabelIssue("tunnel49/tackler", 2, "tackler:smoke")
	if reqs := api.Requests(); len(reqs) != 0 {
		t.Errorf("LabelIssue sent requests %+v, want none", reqs)
	}
	if got, want := api.IssueLabels("tunnel49/tackler", 1), []string{"bug", "tackler:smoke"}; !reflect.DeepEqual(got, want) {
		t.Errorf("issue 1 carries %v, want %v", got, want)
	}

	code, out := do(t, http.MethodPatch, api.URL()+"/repos/tunnel49/tackler/labels/tackler:smoke", "t", `{"new_name":"tackler:proof"}`)
	if code != http.StatusOK {
		t.Fatalf("the rename: status %d, body %s", code, out)
	}
	if got, want := api.IssueLabels("tunnel49/tackler", 1), []string{"bug", "tackler:proof"}; !reflect.DeepEqual(got, want) {
		t.Errorf("after the rename issue 1 carries %v, want %v", got, want)
	}
	if got, want := api.IssueLabels("tunnel49/tackler", 2), []string{"tackler:proof"}; !reflect.DeepEqual(got, want) {
		t.Errorf("after the rename issue 2 carries %v, want %v", got, want)
	}

	if code, _ := do(t, http.MethodPatch, api.URL()+"/repos/tunnel49/tackler/labels/bug", "t", `{"new_name":"tackler:proof"}`); code != http.StatusUnprocessableEntity {
		t.Errorf("a rename to a name taken: status %d, want 422", code)
	}
	if got, want := api.IssueLabels("tunnel49/tackler", 1), []string{"bug", "tackler:proof"}; !reflect.DeepEqual(got, want) {
		t.Errorf("after a refused rename issue 1 carries %v, want %v unchanged", got, want)
	}

	api.DeleteLabel("tunnel49/tackler", "tackler:proof")
	if got, want := api.IssueLabels("tunnel49/tackler", 1), []string{"bug"}; !reflect.DeepEqual(got, want) {
		t.Errorf("after the deletion issue 1 carries %v, want %v", got, want)
	}
	if got := api.IssueLabels("tunnel49/tackler", 2); got != nil {
		t.Errorf("after the deletion issue 2 carries %v, want none", got)
	}
	if got := api.IssueLabels("tunnel49/missing", 1); got != nil {
		t.Errorf("an issue of a repository that doesn't exist carries %v, want none", got)
	}
}

func TestLabelIssueRefusesALabelTheRepositoryDoesNotHave(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")
	defer func() {
		if recover() == nil {
			t.Error("LabelIssue of a missing label didn't panic")
		}
	}()
	api.LabelIssue("tunnel49/tackler", 1, "missing")
}

func TestDeletesALabelAndTakesItOffItsIssues(t *testing.T) {
	api := githubapi.New(t)
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "tackler:smoke", Color: "0e8a16"})
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "bug", Color: "d73a4a"})
	api.LabelIssue("tunnel49/tackler", 1, "tackler:smoke")
	api.LabelIssue("tunnel49/tackler", 1, "bug")
	api.SetLabel("tunnel49/loom", githubapi.Label{Name: "tackler:smoke", Color: "0e8a16"})

	code, out := do(t, http.MethodDelete, api.URL()+"/repos/tunnel49/tackler/labels/TACKLER:SMOKE", "write-token", "")
	if code != http.StatusNoContent || out != "" {
		t.Fatalf("the deletion: status %d, body %q, want 204 and no body", code, out)
	}
	if got, want := api.Labels("tunnel49/tackler"), []githubapi.Label{{Name: "bug", Color: "d73a4a"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("tunnel49/tackler holds %v, want %v", got, want)
	}
	if got, want := api.IssueLabels("tunnel49/tackler", 1), []string{"bug"}; !reflect.DeepEqual(got, want) {
		t.Errorf("issue 1 carries %v, want %v", got, want)
	}
	if got, want := api.Labels("tunnel49/loom"), []githubapi.Label{{Name: "tackler:smoke", Color: "0e8a16"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("tunnel49/loom holds %v, want %v untouched", got, want)
	}
	reqs := api.Requests()
	if len(reqs) != 1 || reqs[0].Method != http.MethodDelete || reqs[0].Path != "/repos/tunnel49/tackler/labels/TACKLER:SMOKE" || reqs[0].Token != "write-token" {
		t.Errorf("requests = %+v, want the one DELETE", reqs)
	}

	if code, _ := do(t, http.MethodDelete, api.URL()+"/repos/tunnel49/tackler/labels/tackler:smoke", "t", ""); code != http.StatusNotFound {
		t.Errorf("deleting a label already gone: status %d, want 404", code)
	}
	if code, _ := do(t, http.MethodDelete, api.URL()+"/repos/tunnel49/missing/labels/bug", "t", ""); code != http.StatusNotFound {
		t.Errorf("deleting in a repository that doesn't exist: status %d, want 404", code)
	}
	api.HideRepo("tunnel49/loom")
	if code, _ := do(t, http.MethodDelete, api.URL()+"/repos/tunnel49/loom/labels/tackler:smoke", "t", ""); code != http.StatusNotFound {
		t.Errorf("deleting in a hidden repository: status %d, want 404", code)
	}
	if got := api.Labels("tunnel49/loom"); len(got) != 1 {
		t.Errorf("a refused deletion changed tunnel49/loom to %v", got)
	}
}

func TestFailWritesAnswersWritesOnlyAndChangesNothing(t *testing.T) {
	api := githubapi.New(t)
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "bug", Color: "d73a4a"})
	api.FailWrites(http.StatusForbidden, `{"message":"Resource not accessible by integration"}`)

	code, body := post(t, api.URL()+"/repos/tunnel49/tackler/labels", "t", `{"name":"tackler:smoke","color":"0e8a16"}`)
	if code != http.StatusForbidden || body != `{"message":"Resource not accessible by integration"}` {
		t.Errorf("POST: status %d, body %q, want 403 and the given body", code, body)
	}
	if code, _ := get(t, api.URL()+"/repos/tunnel49/tackler/labels/bug", "t"); code != http.StatusOK {
		t.Errorf("GET of bug: status %d, want 200", code)
	}
	if got, want := api.Labels("tunnel49/tackler"), []githubapi.Label{{Name: "bug", Color: "d73a4a"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("labels = %+v, want %+v: a refused write changes nothing", got, want)
	}
	if n := len(api.Requests()); n != 2 {
		t.Errorf("%d requests recorded, want 2", n)
	}
}

func TestServesAndEditsARepositorysSettings(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")

	code, body := get(t, api.URL()+"/repos/tunnel49/tackler", "t")
	if code != http.StatusOK || !strings.Contains(body, `"delete_branch_on_merge":false`) {
		t.Fatalf("status = %d, body %s, want delete_branch_on_merge false", code, body)
	}
	code, out := do(t, http.MethodPatch, api.URL()+"/repos/tunnel49/tackler", "write-token", `{"delete_branch_on_merge":true}`)
	if code != http.StatusOK || !strings.Contains(out, `"delete_branch_on_merge":true`) {
		t.Fatalf("status = %d, body %s", code, out)
	}
	if got := api.RepoSettings("tunnel49/tackler"); got != (githubapi.RepoSettings{DeleteBranchOnMerge: true}) {
		t.Errorf("settings = %+v, want delete_branch_on_merge on", got)
	}
	api.SetRepoSettings("tunnel49/tackler", githubapi.RepoSettings{})
	if got := api.RepoSettings("tunnel49/tackler"); got.DeleteBranchOnMerge {
		t.Errorf("SetRepoSettings didn't turn it off: %+v", got)
	}

	if code, _ := do(t, http.MethodPatch, api.URL()+"/repos/tunnel49/missing", "t", `{"delete_branch_on_merge":true}`); code != http.StatusNotFound {
		t.Errorf("a missing repository: status %d, want 404", code)
	}
	if code, _ := do(t, http.MethodPatch, api.URL()+"/repos/tunnel49/tackler", "t", `{"description":"other"}`); code != http.StatusUnprocessableEntity {
		t.Errorf("a field the fake doesn't keep: status %d, want 422", code)
	}
	if code, _ := do(t, http.MethodPut, api.URL()+"/repos/tunnel49/tackler", "t", `{}`); code != http.StatusMethodNotAllowed {
		t.Errorf("a PUT: status %d, want 405", code)
	}
}

func TestServesAndEditsWhoMayOpenPullRequests(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")
	repo := api.URL() + "/repos/tunnel49/tackler"

	if _, body := get(t, repo, "t"); !strings.Contains(body, `"pull_request_creation_policy":"all"`) {
		t.Errorf("body %s, want the policy all, as a new repository has it", body)
	}
	code, body := do(t, http.MethodPatch, repo, "t", `{"pull_request_creation_policy":"collaborators_only"}`)
	if code != http.StatusOK || !strings.Contains(body, `"pull_request_creation_policy":"collaborators_only"`) {
		t.Errorf("status = %d, body %s, want the policy collaborators_only", code, body)
	}
	if code, _ := do(t, http.MethodPatch, repo, "t", `{"pull_request_creation_policy":"nobody"}`); code != http.StatusUnprocessableEntity {
		t.Errorf("a policy GitHub doesn't have: status %d, want 422", code)
	}
	if got := api.RepoSettings("tunnel49/tackler").PullRequestCreationPolicy; got != "collaborators_only" {
		t.Errorf("the policy is %q, want collaborators_only", got)
	}
}

func TestServesAndEditsWhatMergeCommitsTake(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")
	repo := api.URL() + "/repos/tunnel49/tackler"

	if _, body := get(t, repo, "t"); !strings.Contains(body, `"squash_merge_commit_message":"COMMIT_MESSAGES"`) || !strings.Contains(body, `"merge_commit_title":"MERGE_MESSAGE"`) {
		t.Errorf("body %s, want GitHub's defaults", body)
	}
	for _, kind := range []string{"squash_merge", "merge"} {
		if code, _ := do(t, http.MethodPatch, repo, "t", `{"`+kind+`_commit_message":"PR_BODY"}`); code != http.StatusUnprocessableEntity {
			t.Errorf("a %s commit message without its title: status %d, want 422", kind, code)
		}
		if code, body := do(t, http.MethodPatch, repo, "t", `{"`+kind+`_commit_title":"PR_TITLE","`+kind+`_commit_message":"PR_BODY"}`); code != http.StatusOK {
			t.Errorf("a %s commit title and message: status %d, body %s, want 200", kind, code, body)
		}
	}
	want := githubapi.RepoSettings{SquashMergeCommitTitle: "PR_TITLE", SquashMergeCommitMessage: "PR_BODY", MergeCommitTitle: "PR_TITLE", MergeCommitMessage: "PR_BODY"}
	if got := api.RepoSettings("tunnel49/tackler"); got != want {
		t.Errorf("settings %+v, want %+v", got, want)
	}
}

func TestHideMergeSettingsLeavesThemOutOfTheRepository(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepoSettings("tunnel49/tackler", githubapi.RepoSettings{DeleteBranchOnMerge: true})
	api.HideMergeSettings("tunnel49/tackler")

	code, body := get(t, api.URL()+"/repos/tunnel49/tackler", "t")
	if code != http.StatusOK || strings.Contains(body, "delete_branch_on_merge") {
		t.Errorf("status = %d, body %s, want the repository without delete_branch_on_merge", code, body)
	}
	if !api.RepoSettings("tunnel49/tackler").DeleteBranchOnMerge {
		t.Error("RepoSettings lost the setting, want it kept")
	}
}

func TestServesAndEditsTheWikiMergeMethodsAndAutoMerge(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")
	repo := api.URL() + "/repos/tunnel49/tackler"

	_, body := get(t, repo, "t")
	for _, want := range []string{`"has_wiki":true`, `"allow_squash_merge":true`, `"allow_merge_commit":true`, `"allow_rebase_merge":true`, `"allow_auto_merge":false`} {
		if !strings.Contains(body, want) {
			t.Errorf("body %s, want %s, as a new repository has it", body, want)
		}
	}
	code, body := do(t, http.MethodPatch, repo, "t", `{"has_wiki":false,"allow_squash_merge":false,"allow_merge_commit":false,"allow_auto_merge":true}`)
	if code != http.StatusOK || !strings.Contains(body, `"has_wiki":false`) {
		t.Errorf("status = %d, body %s, want the wiki off", code, body)
	}
	want := githubapi.RepoSettings{NoWiki: true, NoSquashMerge: true, NoMergeCommit: true, AutoMerge: true}
	if got := api.RepoSettings("tunnel49/tackler"); got != want {
		t.Errorf("settings %+v, want %+v", got, want)
	}

	api.HideMergeSettings("tunnel49/tackler")
	if _, body := get(t, repo, "t"); strings.Contains(body, "allow_") || !strings.Contains(body, `"has_wiki":false`) {
		t.Errorf("body %s, want no merge method or auto-merge, but the wiki, which GitHub shows to anyone", body)
	}
}

func TestServesAndChangesWhoMayOpenIssuesOnGraphQLOnly(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")
	graphQL := api.URL() + "/graphql"
	const read = `{"query":"query($owner: String!, $name: String!) { repository(owner: $owner, name: $name) { id issueCreationPolicy } }","variables":{"owner":"tunnel49","name":"tackler"}}`
	set := func(id, policy string) string {
		_, body := do(t, http.MethodPost, graphQL, "t", `{"query":"mutation($input: UpdateRepositoryInput!) { updateRepository(input: $input) { repository { id } } }","variables":{"input":{"repositoryId":"`+id+`","issueCreationPolicy":"`+policy+`"}}}`)
		return body
	}
	id := api.RepositoryNodeID("tunnel49/tackler")

	if _, body := do(t, http.MethodPost, graphQL, "t", read); !strings.Contains(body, `"issueCreationPolicy":"ALL"`) || !strings.Contains(body, id) {
		t.Errorf("body %s, want the policy ALL, as a new repository has it, and the ID %s", body, id)
	}
	if body := set(id, "COLLABORATORS_ONLY"); strings.Contains(body, "errors") {
		t.Errorf("body %s, want the change taken", body)
	}
	if got := api.RepoSettings("tunnel49/tackler").IssueCreationPolicy; got != "collaborators_only" {
		t.Errorf("the policy is %q, want collaborators_only", got)
	}
	for _, body := range []string{set(id, "NOBODY"), set("R_other", "ALL")} {
		if !strings.Contains(body, "errors") {
			t.Errorf("body %s, want an error for an unknown policy or repository", body)
		}
	}
	if _, body := get(t, api.URL()+"/repos/tunnel49/tackler", "t"); strings.Contains(body, "issue_creation") {
		t.Errorf("body %s, want no issue policy: GitHub's REST API doesn't show it", body)
	}

	api.HideIssuePolicy("tunnel49/tackler")
	if _, body := do(t, http.MethodPost, graphQL, "t", read); !strings.Contains(body, `"issueCreationPolicy":null`) {
		t.Errorf("body %s, want no policy shown", body)
	}
	api.HideRepo("tunnel49/tackler")
	if _, body := do(t, http.MethodPost, graphQL, "t", read); !strings.Contains(body, "NOT_FOUND") {
		t.Errorf("body %s, want a hidden repository not found", body)
	}
}
