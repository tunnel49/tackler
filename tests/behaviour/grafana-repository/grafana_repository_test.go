// Behaviour tests for the program that tells Grafana which repository holds its dashboards: the scenarios
// of the requirements in openspec/specs/grafana-cloud/spec.md added by the change
// grafana-reads-a-repository. The services are fakes.
package behaviour_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/grafanarepository"
	"github.com/tunnel49/tackler/internal/testsupport/grafanacloud"
	"github.com/tunnel49/tackler/internal/testsupport/grafanainstance"
)

type result struct {
	code int
	out  string // both outputs
}

func run(t *testing.T, cloud *grafanacloud.Server, grafana *grafanainstance.Server, tackler, path string) result {
	t.Helper()
	defer func(w, p time.Duration) { grafanarepository.Wait, grafanarepository.Poll = w, p }(grafanarepository.Wait, grafanarepository.Poll)
	grafanarepository.Poll = time.Millisecond
	var out bytes.Buffer
	code := grafanarepository.Main([]string{"-stack", "tunnel49", "-stack-id", "1978734", "-name", "weave", "-title", "Weave",
		"-url", "https://github.com/tunnel49/weave", "-branch", "main", "-path", path}, []string{
		"TF_VAR_token_grafana=" + tackler, "GRAFANA_CLOUD_API_URL=" + cloud.URL, "GRAFANA_URL=" + grafana.URL,
	}, &out, &out)
	for _, hidden := range []string{grafanacloud.Token, grafanacloud.ServiceToken} {
		if strings.Contains(out.String(), hidden) {
			t.Errorf("the output holds %q:\n%s", hidden, out.String())
		}
	}
	return result{code, out.String()}
}

func fakes(t *testing.T) (*grafanacloud.Server, *grafanainstance.Server) {
	return grafanacloud.New(t), grafanainstance.New(t, grafanacloud.ServiceToken)
}

func wantFailure(t *testing.T, res result, want ...string) {
	t.Helper()
	if res.code != 1 {
		t.Errorf("exit code = %d, want 1:\n%s", res.code, res.out)
	}
	for _, w := range want {
		if !strings.Contains(res.out, w) {
			t.Errorf("the output doesn't hold %q:\n%s", w, res.out)
		}
	}
}

func noAccountLeft(t *testing.T, cloud *grafanacloud.Server) {
	t.Helper()
	if len(cloud.Accounts) != 1 || len(cloud.LiveAccounts) != 0 {
		t.Errorf("service accounts made: %d, still there: %v; want one made and none there", len(cloud.Accounts), cloud.LiveAccounts)
	}
}

func spec(t *testing.T, g *grafanainstance.Server) map[string]any {
	t.Helper()
	if len(g.Repositories) != 1 {
		t.Fatalf("repositories: %v, want only weave", g.Repositories)
	}
	return g.Repositories["weave"]["spec"].(map[string]any)
}

// Scenario: Grafana gets a repository to read
func TestGrafanaGetsARepositoryToRead(t *testing.T) {
	cloud, grafana := fakes(t)
	if res := run(t, cloud, grafana, grafanacloud.Token, "grafana/"); res.code != 0 {
		t.Fatalf("exit code = %d, want 0:\n%s", res.code, res.out)
	}
	repo := grafana.Repositories["weave"]
	if repo["kind"] != "Repository" || repo["apiVersion"] != "provisioning.grafana.app/v0alpha1" {
		t.Errorf("repository = %v", repo)
	}
	s := spec(t, grafana)
	gh := s["github"].(map[string]any)
	sync := s["sync"].(map[string]any)
	if gh["url"] != "https://github.com/tunnel49/weave" || gh["branch"] != "main" || gh["path"] != "grafana/" || gh["token"] != nil {
		t.Errorf("github = %v", gh)
	}
	if sync["enabled"] != true || sync["target"] != "folder" || sync["intervalSeconds"] != float64(60) {
		t.Errorf("sync = %v", sync)
	}
	if w, ok := s["workflows"].([]any); !ok || len(w) != 0 || s["type"] != "github" || s["title"] != "Weave" {
		t.Errorf("spec = %v", s)
	}
	for _, m := range grafana.Methods {
		if m == "PUT" {
			t.Error("a PUT was sent")
		}
	}
	if acc := cloud.Accounts[0]; acc["role"] != "Admin" || !strings.HasPrefix(acc["name"].(string), "tackler-repository-") {
		t.Errorf("the service account was asked for with %v", acc)
	}
	if cloud.Tokens[0]["secondsToLive"] != float64(600) {
		t.Errorf("the token was asked for with %v", cloud.Tokens[0])
	}
}

// Scenario: Grafana already reads the repository
func TestGrafanaAlreadyReadsTheRepository(t *testing.T) {
	cloud, grafana := fakes(t)
	run(t, cloud, grafana, grafanacloud.Token, "grafana/")
	if res := run(t, cloud, grafana, grafanacloud.Token, "dashboards/"); res.code != 0 {
		t.Fatalf("exit code = %d, want 0:\n%s", res.code, res.out)
	}
	if got := spec(t, grafana)["github"].(map[string]any)["path"]; got != "dashboards/" {
		t.Errorf("path = %v, want dashboards/", got)
	}
	patched := false
	for i, m := range grafana.Methods {
		if m == "PATCH" {
			patched = grafana.Types[i] == "application/merge-patch+json"
		}
		if m == "PUT" {
			t.Error("a PUT was sent")
		}
	}
	if !patched {
		t.Errorf("no merge patch was sent: %v %v", grafana.Methods, grafana.Types)
	}
}

// Scenario: The program for a repository is run at Plan
func TestTheProgramForARepositoryIsRunAtPlan(t *testing.T) {
	cloud, grafana := fakes(t)
	wantFailure(t, run(t, cloud, grafana, "none", "grafana/"), "missing")
	if cloud.Calls != 0 || len(grafana.Methods) != 0 {
		t.Errorf("Grafana was called: %d, %v", cloud.Calls, grafana.Methods)
	}
}

// Scenario: Grafana can't reach the repository
func TestGrafanaCantReachTheRepository(t *testing.T) {
	cloud, grafana := fakes(t)
	grafana.Unhealthy = []string{"example: repository not found"}
	wantFailure(t, run(t, cloud, grafana, grafanacloud.Token, "grafana/"), "example: repository not found")
}

// Scenario: Grafana can't use a file
func TestGrafanaCantUseAFile(t *testing.T) {
	cloud, grafana := fakes(t)
	grafana.SyncState = "error"
	grafana.SyncMessage = []string{"example: grafana/notes.json is no dashboard"}
	wantFailure(t, run(t, cloud, grafana, grafanacloud.Token, "grafana/"), "grafana/notes.json is no dashboard")
}

// Scenario: Grafana doesn't get to reading the repository
func TestGrafanaDoesntGetToReadingTheRepository(t *testing.T) {
	cloud, grafana := fakes(t)
	grafana.NeverRead = true
	defer func(w time.Duration) { grafanarepository.Wait = w }(grafanarepository.Wait)
	grafanarepository.Wait = 50 * time.Millisecond
	wantFailure(t, run(t, cloud, grafana, grafanacloud.Token, "grafana/"), "hasn't read")
	noAccountLeft(t, cloud)
}

// Scenario: The service account is gone after a run
func TestTheServiceAccountIsGoneAfterARun(t *testing.T) {
	cloud, grafana := fakes(t)
	if res := run(t, cloud, grafana, grafanacloud.Token, "grafana/"); res.code != 0 {
		t.Fatalf("exit code = %d:\n%s", res.code, res.out)
	}
	noAccountLeft(t, cloud)
}

// Scenario: The service account is gone after a failure
func TestTheServiceAccountIsGoneAfterAFailure(t *testing.T) {
	t.Run("Grafana refuses the repository", func(t *testing.T) {
		cloud, grafana := fakes(t)
		grafana.Refuse = true
		wantFailure(t, run(t, cloud, grafana, grafanacloud.Token, "grafana/"), "example: repository refused")
		noAccountLeft(t, cloud)
	})
	t.Run("making its token fails", func(t *testing.T) {
		cloud, grafana := fakes(t)
		cloud.RefuseToken = true
		wantFailure(t, run(t, cloud, grafana, grafanacloud.Token, "grafana/"), "example: no permission to make a token")
		noAccountLeft(t, cloud)
	})
}

// Scenario: Deleting the service account fails
func TestDeletingTheServiceAccountFails(t *testing.T) {
	cloud, grafana := fakes(t)
	cloud.RefuseAccountDelete = true
	wantFailure(t, run(t, cloud, grafana, grafanacloud.Token, "grafana/"), "example: no permission to delete a service account", "service account 41")
}
