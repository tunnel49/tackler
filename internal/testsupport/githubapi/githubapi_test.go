package githubapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

func get(t *testing.T, url, token string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(body)
}

var planRun = githubapi.Run{
	ID:         555,
	Path:       ".github/workflows/plan.yaml",
	HeadBranch: "main",
	HeadSHA:    "aaaabbbbccccddddeeeeffff0000111122223333",
	HeadTree:   "bbbbccccddddeeeeffff00001111222233334444",
	Event:      "push",
	Status:     "completed",
	Conclusion: "success",
}

func TestServesARunAsGitHubDoes(t *testing.T) {
	api := githubapi.New(t)
	api.SetRun("tunnel49/tackler", planRun)

	code, body := get(t, api.URL()+"/repos/tunnel49/tackler/actions/runs/555", "ghs_example")
	if code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var got struct {
		ID         int64  `json:"id"`
		Path       string `json:"path"`
		HeadBranch string `json:"head_branch"`
		HeadSHA    string `json:"head_sha"`
		HeadCommit struct {
			ID     string `json:"id"`
			TreeID string `json:"tree_id"`
		} `json:"head_commit"`
		Event      string `json:"event"`
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("body is not JSON: %v\n%s", err, body)
	}
	if got.ID != 555 || got.Path != planRun.Path || got.HeadBranch != "main" || got.HeadSHA != planRun.HeadSHA ||
		got.Event != "push" || got.Status != "completed" || got.Conclusion != "success" ||
		got.HeadCommit.ID != planRun.HeadSHA || got.HeadCommit.TreeID != planRun.HeadTree || got.Repository.FullName != "tunnel49/tackler" {
		t.Errorf("run = %+v", got)
	}
}

func TestARunCanNameAnotherRepository(t *testing.T) {
	api := githubapi.New(t)
	r := planRun
	r.Repository = "tunnel49/other"
	api.SetRun("tunnel49/tackler", r)
	code, body := get(t, api.URL()+"/repos/tunnel49/tackler/actions/runs/555", "")
	if code != http.StatusOK || !strings.Contains(body, `"full_name":"tunnel49/other"`) {
		t.Errorf("status %d, body %s", code, body)
	}
	if code, _ := get(t, api.URL()+"/repos/tunnel49/other/actions/runs/555", ""); code != http.StatusNotFound {
		t.Errorf("the run is served under the repository it names too: status %d", code)
	}
}

func TestARunWithoutAConclusionHasNull(t *testing.T) {
	api := githubapi.New(t)
	r := planRun
	r.Status, r.Conclusion = "in_progress", ""
	api.SetRun("tunnel49/tackler", r)
	_, body := get(t, api.URL()+"/repos/tunnel49/tackler/actions/runs/555", "")
	if !strings.Contains(body, `"conclusion":null`) {
		t.Errorf("body = %s, want conclusion null", body)
	}
}

func TestJSONReplacesTheBody(t *testing.T) {
	api := githubapi.New(t)
	api.SetRun("tunnel49/tackler", githubapi.Run{ID: 555, JSON: "not json"})
	code, body := get(t, api.URL()+"/repos/tunnel49/tackler/actions/runs/555", "")
	if code != http.StatusOK || body != "not json" {
		t.Errorf("status %d, body %q", code, body)
	}
}

func TestUnknownRunsAndPathsAre404AndRecorded(t *testing.T) {
	api := githubapi.New(t)
	api.SetRun("tunnel49/tackler", planRun)
	for _, p := range []string{
		"/repos/tunnel49/tackler/actions/runs/556",
		"/repos/tunnel49/other/actions/runs/555",
		"/repos/tunnel49/tackler/actions/runs/555/artifacts",
		"/user",
	} {
		if code, _ := get(t, api.URL()+p, "ghs_x"); code != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", p, code)
		}
	}
	reqs := api.Requests()
	if len(reqs) != 4 || reqs[3].Path != "/user" || reqs[3].Method != "GET" || reqs[3].Token != "ghs_x" {
		t.Errorf("requests = %+v", reqs)
	}
}

func TestOnlyGETIsServed(t *testing.T) {
	api := githubapi.New(t)
	api.SetRun("tunnel49/tackler", planRun)
	resp, err := http.Post(api.URL()+"/repos/tunnel49/tackler/actions/runs/555", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Errorf("POST answered 200")
	}
	if reqs := api.Requests(); len(reqs) != 1 || reqs[0].Method != "POST" {
		t.Errorf("requests = %+v", reqs)
	}
}

func TestFailAnswersEveryRequest(t *testing.T) {
	api := githubapi.New(t)
	api.SetRun("tunnel49/tackler", planRun)
	api.Fail(http.StatusInternalServerError, "boom")
	code, body := get(t, api.URL()+"/repos/tunnel49/tackler/actions/runs/555", "")
	if code != http.StatusInternalServerError || body != "boom" {
		t.Errorf("status %d, body %q", code, body)
	}
	if len(api.Requests()) != 1 {
		t.Errorf("a failed request is not recorded: %+v", api.Requests())
	}
}

func TestRecordsMethodPathAndToken(t *testing.T) {
	api := githubapi.New(t)
	api.SetRun("tunnel49/tackler", planRun)
	if reqs := api.Requests(); len(reqs) != 0 {
		t.Errorf("requests before any = %+v", reqs)
	}
	get(t, api.URL()+"/repos/tunnel49/tackler/actions/runs/555?x=1", "ghs_example")
	get(t, api.URL()+"/repos/tunnel49/tackler/actions/runs/555", "")
	reqs := api.Requests()
	want := []githubapi.Request{
		{Method: "GET", Path: "/repos/tunnel49/tackler/actions/runs/555", Query: "x=1", Token: "ghs_example", Authorization: "Bearer ghs_example"},
		{Method: "GET", Path: "/repos/tunnel49/tackler/actions/runs/555"},
	}
	if len(reqs) != len(want) {
		t.Fatalf("requests = %+v", reqs)
	}
	for i := range want {
		if reqs[i].Method != want[i].Method || reqs[i].Path != want[i].Path || reqs[i].Query != want[i].Query ||
			reqs[i].Token != want[i].Token || reqs[i].Authorization != want[i].Authorization {
			t.Errorf("request %d = %+v, want %+v", i, reqs[i], want[i])
		}
	}
}

func TestATokenThatIsNotBearerIsNotTheToken(t *testing.T) {
	api := githubapi.New(t)
	req, _ := http.NewRequest(http.MethodGet, api.URL()+"/user", nil)
	req.Header.Set("Authorization", "token ghs_old")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if r := api.Requests(); len(r) != 1 || r[0].Token != "" || r[0].Authorization != "token ghs_old" {
		t.Errorf("requests = %+v", r)
	}
}

func TestServesARoleAsGitHubDoes(t *testing.T) {
	for role, permission := range map[string]string{
		"admin":    "admin",
		"maintain": "write",
		"write":    "write",
		"triage":   "read",
		"read":     "read",
	} {
		t.Run(role, func(t *testing.T) {
			api := githubapi.New(t)
			api.SetRole("tunnel49/tackler", "octo", role)
			code, body := get(t, api.URL()+"/repos/tunnel49/tackler/collaborators/octo/permission", "ghs_example")
			if code != http.StatusOK {
				t.Fatalf("status = %d, body %s", code, body)
			}
			var got struct {
				Permission string `json:"permission"`
				RoleName   string `json:"role_name"`
			}
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatalf("body is not JSON: %v\n%s", err, body)
			}
			if got.RoleName != role || got.Permission != permission {
				t.Errorf("got %+v, want role_name %q and permission %q", got, role, permission)
			}
		})
	}
}

func TestAnUnknownLoginOrRepositoryHasNoRole(t *testing.T) {
	api := githubapi.New(t)
	api.SetRole("tunnel49/tackler", "octo", "admin")
	for _, p := range []string{
		"/repos/tunnel49/tackler/collaborators/other/permission",
		"/repos/tunnel49/other/collaborators/octo/permission",
		"/repos/tunnel49/tackler/collaborators/octo",
	} {
		if code, _ := get(t, api.URL()+p, ""); code != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", p, code)
		}
	}
}

func TestSetRoleReplacesTheRole(t *testing.T) {
	api := githubapi.New(t)
	api.SetRole("tunnel49/tackler", "octo", "admin")
	api.SetRole("tunnel49/tackler", "octo", "read")
	_, body := get(t, api.URL()+"/repos/tunnel49/tackler/collaborators/octo/permission", "")
	if !strings.Contains(body, `"role_name":"read"`) {
		t.Errorf("body = %s, want role_name read", body)
	}
}

func TestRoleRequestsAreRecorded(t *testing.T) {
	api := githubapi.New(t)
	api.SetRole("tunnel49/tackler", "octo", "admin")
	get(t, api.URL()+"/repos/tunnel49/tackler/collaborators/octo/permission", "ghs_example")
	get(t, api.URL()+"/repos/tunnel49/tackler/collaborators/nobody/permission", "ghs_example")
	reqs := api.Requests()
	if len(reqs) != 2 || reqs[0].Path != "/repos/tunnel49/tackler/collaborators/octo/permission" ||
		reqs[0].Method != "GET" || reqs[0].Token != "ghs_example" ||
		reqs[1].Path != "/repos/tunnel49/tackler/collaborators/nobody/permission" {
		t.Errorf("requests = %+v", reqs)
	}
}

func TestOnlyGETIsServedForARole(t *testing.T) {
	api := githubapi.New(t)
	api.SetRole("tunnel49/tackler", "octo", "admin")
	resp, err := http.Post(api.URL()+"/repos/tunnel49/tackler/collaborators/octo/permission", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Errorf("POST answered 200")
	}
}

func TestFailAnswersARoleRequestToo(t *testing.T) {
	api := githubapi.New(t)
	api.SetRole("tunnel49/tackler", "octo", "admin")
	api.Fail(http.StatusInternalServerError, "boom")
	code, body := get(t, api.URL()+"/repos/tunnel49/tackler/collaborators/octo/permission", "")
	if code != http.StatusInternalServerError || body != "boom" {
		t.Errorf("status %d, body %q", code, body)
	}
}
