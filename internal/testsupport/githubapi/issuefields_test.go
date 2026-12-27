package githubapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

func fieldsAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := githubapi.New(t)
	api.SetIssueField("tunnel49", githubapi.IssueField{Name: "Priority", Options: []githubapi.IssueFieldOption{
		{Name: "High", Color: "red"}, {Name: "Low", Color: "gray"},
	}})
	api.SetIssueField("tunnel49", githubapi.IssueField{Name: "Target date", DataType: "date"})
	api.SetRepo("tunnel49/tackler")
	api.SetIssue("tunnel49/tackler", githubapi.Issue{Number: 1, Title: "a"})
	api.SetIssueFieldValue("tunnel49/tackler", 1, "Priority", "High")
	return api
}

func TestListsIssueFieldsAsGitHubDoes(t *testing.T) {
	api := fieldsAPI(t)
	code, body := get(t, api.URL()+"/orgs/tunnel49/issue-fields", "t")
	if code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var got []struct {
		ID         int64  `json:"id"`
		Name       string `json:"name"`
		DataType   string `json:"data_type"`
		Visibility string `json:"visibility"`
		Options    []struct {
			ID       int64  `json:"id"`
			Name     string `json:"name"`
			Priority int    `json:"priority"`
		} `json:"options"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil || len(got) != 2 {
		t.Fatalf("listed %s (%v), want two fields", body, err)
	}
	if got[0].Name != "Priority" || got[0].DataType != "single_select" || got[0].Visibility != "all" || len(got[0].Options) != 2 || got[0].Options[1].Priority != 2 {
		t.Errorf("Priority is %+v", got[0])
	}
	if got[1].DataType != "date" || strings.Contains(body, `"Target date","options"`) {
		t.Errorf("Target date is %+v, want no options", got[1])
	}
	if code, _ := get(t, api.URL()+"/orgs/nobody/issue-fields", "t"); code != http.StatusNotFound {
		t.Errorf("an organization without fields got %d, want 404", code)
	}
}

func TestMakesAnIssueFieldMembersOnlyWithoutVisibility(t *testing.T) {
	api := fieldsAPI(t)
	code, body := do(t, http.MethodPost, api.URL()+"/orgs/tunnel49/issue-fields", "t", `{"name":"Kind","data_type":"single_select","options":[{"name":"B","color":"blue","priority":2},{"name":"A","color":"red","priority":1}]}`)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, body)
	}
	f, ok := api.IssueFieldNamed("tunnel49", "Kind")
	if !ok || f.Visibility != githubapi.MembersOnly || len(f.Options) != 2 || f.Options[0].Name != "A" {
		t.Errorf("the field is %+v, want members only with A first", f)
	}
	for _, bad := range []string{
		`{"name":"kind","data_type":"single_select","options":[]}`,
		`{"name":"X","data_type":"single_select","options":[{"name":"A","color":"Red"}]}`,
		`{"name":"X","data_type":"date"}`,
	} {
		if code, _ := do(t, http.MethodPost, api.URL()+"/orgs/tunnel49/issue-fields", "t", bad); code != http.StatusUnprocessableEntity {
			t.Errorf("POST %s got %d, want 422", bad, code)
		}
	}
}

func TestAPatchReplacesOptionsKeepingValuesOfThoseSentWithTheirID(t *testing.T) {
	api := fieldsAPI(t)
	f, _ := api.IssueFieldNamed("tunnel49", "Priority")
	url := api.URL() + "/orgs/tunnel49/issue-fields/" + itoa(f.ID)
	body := `{"options":[{"name":"Urgent","color":"red","priority":1,"id":` + itoa(f.Options[0].ID) + `}]}`
	if code, out := do(t, http.MethodPatch, url, "t", body); code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, out)
	}
	if v := api.IssueFieldValue("tunnel49/tackler", 1, "Priority"); v != "Urgent" {
		t.Errorf("issue 1 has %q, want Urgent (renamed)", v)
	}
	if code, _ := do(t, http.MethodPatch, url, "t", `{"options":[{"name":"New","color":"red"}]}`); code != http.StatusOK {
		t.Fatalf("second patch got %d", code)
	}
	if v := api.IssueFieldValue("tunnel49/tackler", 1, "Priority"); v != "" {
		t.Errorf("issue 1 has %q, want no value after Urgent was left out", v)
	}
	if code, _ := do(t, http.MethodPatch, url, "t", `{"data_type":"text"}`); code != http.StatusUnprocessableEntity {
		t.Errorf("a data type change got %d, want 422", code)
	}
	if got, _ := api.IssueFieldNamed("tunnel49", "Priority"); got.Visibility != "all" || len(got.Options) != 1 {
		t.Errorf("Priority is %+v", got)
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
