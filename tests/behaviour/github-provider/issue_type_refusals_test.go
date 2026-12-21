package githubprovider_test

import (
	"net/http"
	"strings"
	"testing"
)

// Scenario: A refused token for issue types
func TestARefusedTokenForIssueTypes(t *testing.T) {
	api := issueTypeAPI(t)
	w := applied(newWorkDir(t, issueTypeConfiguration).at(api))

	api.Fail(http.StatusUnauthorized, `{"message":"Bad credentials","documentation_url":"https://docs.github.com/rest","status":"401"}`)
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan reading the live objects exited 0, want a failure:\n%s", out)
	}
	said := strings.Join(strings.Fields(out), " ")
	if !strings.Contains(said, "token was refused") || !strings.Contains(said, "Bad credentials") {
		t.Errorf("the plan's output doesn't say the token was refused and hold Bad credentials:\n%s", out)
	}
}

// Scenario: A missing permission for issue types
func TestAMissingPermissionForIssueTypes(t *testing.T) {
	refused := func(t *testing.T, out string, code int) {
		t.Helper()
		if code == 0 {
			t.Fatalf("the apply exited 0, want a failure:\n%s", out)
		}
		said := strings.Join(strings.Fields(out), " ")
		for _, want := range []string{"permission was refused", "tunnel49", "Resource not accessible by integration"} {
			if !strings.Contains(said, want) {
				t.Errorf("the apply's output doesn't hold %q:\n%s", want, out)
			}
		}
	}

	t.Run("creating", func(t *testing.T) {
		api := issueTypeAPI(t)
		w := newWorkDir(t, issueTypeConfiguration).at(api)
		w.must("init", "-input=false")
		w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
		api.FailWrites(http.StatusForbidden, `{"message":"Resource not accessible by integration","documentation_url":"https://docs.github.com/rest","status":"403"}`)
		out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
		refused(t, out, code)
	})

	// GitHub's GraphQL API answers a refused mutation 200, with a FORBIDDEN error.
	t.Run("updating, refused as GraphQL refuses", func(t *testing.T) {
		api := issueTypeAPI(t)
		w := applied(newWorkDir(t, issueTypeConfiguration).at(api))
		w.write(issueTypeFor("Task", "green"))
		w.must("plan", "-input=false", "-out=green", "-var=token=read-token")
		api.FailPath(http.MethodPost, "/graphql", http.StatusOK, `{"data":{"updateIssueType":null},"errors":[{"type":"FORBIDDEN","path":["updateIssueType"],"message":"Resource not accessible by integration"}]}`)
		out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "green")
		refused(t, out, code)
		if got, _ := api.IssueTypeNamed("tunnel49", "Task"); got.Color != "gray" {
			t.Errorf("Task's colour is %q, want it unchanged, gray", got.Color)
		}
	})
}
