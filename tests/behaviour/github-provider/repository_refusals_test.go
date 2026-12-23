package githubprovider_test

import (
	"net/http"
	"strings"
	"testing"
)

// Scenario: A refused token for a repository
func TestARefusedTokenForARepository(t *testing.T) {
	api, w := appliedRepository(t, repositoryConfiguration)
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

// Scenario: A missing permission for a repository
func TestAMissingPermissionForARepository(t *testing.T) {
	api := repositoryAPI(t)
	w := newWorkDir(t, repositoryConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	api.FailWrites(http.StatusForbidden, `{"message":"Resource not accessible by integration","documentation_url":"https://docs.github.com/rest","status":"403"}`)
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	said := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{"permission was refused", "tunnel49/weft", "Resource not accessible by integration"} {
		if !strings.Contains(said, want) {
			t.Errorf("the apply's output doesn't hold %q:\n%s", want, out)
		}
	}
}
