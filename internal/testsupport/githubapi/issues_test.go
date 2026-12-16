package githubapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

const issueRepo = "tunnel49/tackler"

func TestListsOpenIssuesByCreator(t *testing.T) {
	api := githubapi.New(t)
	api.SetIssue(issueRepo, githubapi.Issue{Number: 1, Title: "a", User: "github-actions[bot]"})
	api.SetIssue(issueRepo, githubapi.Issue{Number: 2, Title: "b", User: "someone-else"})
	api.SetIssue(issueRepo, githubapi.Issue{Number: 3, Title: "c", User: "github-actions[bot]", State: "closed"})

	code, body := get(t, api.URL()+"/repos/"+issueRepo+"/issues?state=open&creator=github-actions%5Bbot%5D&per_page=100", "t")
	if code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var got []struct {
		Number int `json:"number"`
		User   struct {
			Login string `json:"login"`
		} `json:"user"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Number != 1 || got[0].User.Login != "github-actions[bot]" {
		t.Errorf("listed %s, want issue 1 only", body)
	}
}

func TestCreatesAnIssueAsTheJobsBot(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepo(issueRepo)
	api.SetLabel(issueRepo, githubapi.Label{Name: "tackler:manual"})

	code, body := do(t, http.MethodPost, api.URL()+"/repos/"+issueRepo+"/issues", "t", `{"title":"T","body":"B","labels":["tackler:manual"]}`)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, body)
	}
	issues := api.Issues(issueRepo)
	if len(issues) != 1 || issues[0].Title != "T" || issues[0].Body != "B" || issues[0].User != "github-actions[bot]" ||
		issues[0].State != "open" || len(issues[0].Labels) != 1 || issues[0].Labels[0] != "tackler:manual" {
		t.Errorf("issues = %+v", issues)
	}
}

func TestAnUnknownLabelIsCreatedAsGitHubDoes(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepo(issueRepo)

	if code, body := do(t, http.MethodPost, api.URL()+"/repos/"+issueRepo+"/issues", "t", `{"title":"T","labels":["new"]}`); code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, body)
	}
	if labels := api.Labels(issueRepo); len(labels) != 1 || labels[0].Name != "new" {
		t.Errorf("labels = %+v, want the new label", labels)
	}
}

func TestEditsAndClosesAnIssue(t *testing.T) {
	api := githubapi.New(t)
	api.SetLabel(issueRepo, githubapi.Label{Name: "tackler:manual"})
	api.SetIssue(issueRepo, githubapi.Issue{Number: 4, Title: "T", Body: "old", User: "github-actions[bot]"})

	if code, body := do(t, http.MethodPatch, api.URL()+"/repos/"+issueRepo+"/issues/4", "t", `{"body":"new","labels":["tackler:manual"]}`); code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, body)
	}
	if code, body := do(t, http.MethodPatch, api.URL()+"/repos/"+issueRepo+"/issues/4", "t", `{"state":"closed","state_reason":"completed"}`); code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, body)
	}
	i := api.Issues(issueRepo)[0]
	if i.Body != "new" || i.State != "closed" || i.StateReason != "completed" || len(i.Labels) != 1 {
		t.Errorf("issue = %+v", i)
	}
	if code, _ := do(t, http.MethodPatch, api.URL()+"/repos/"+issueRepo+"/issues/9", "t", `{}`); code != http.StatusNotFound {
		t.Errorf("editing a missing issue answered %d, want 404", code)
	}
}
