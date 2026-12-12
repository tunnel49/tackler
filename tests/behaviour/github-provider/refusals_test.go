package githubprovider_test

import (
	"net/http"
	"strings"
	"testing"
)

// Scenario: A refused token
func TestARefusedToken(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	// With the label in the state, the plan reads it from GitHub, which refuses the token.
	api.Fail(http.StatusUnauthorized, `{"message":"Bad credentials","documentation_url":"https://docs.github.com/rest","status":"401"}`)
	before := len(api.Requests())
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan reading the live objects exited 0, want a failure:\n%s", out)
	}
	if len(api.Requests()) == before {
		t.Fatal("the plan sent no request, want a read answered 401")
	}
	if said := strings.Join(strings.Fields(out), " "); !strings.Contains(said, "token was refused") {
		t.Errorf("the plan's output doesn't say the token was refused:\n%s", out)
	}
}

// Scenario: A missing permission
func TestAMissingPermission(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")

	api.FailWrites(http.StatusForbidden, `{"message":"Resource not accessible by integration","documentation_url":"https://docs.github.com/rest","status":"403"}`)
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	if len(writes(api.Requests())) == 0 {
		t.Fatal("the apply made no write, want one answered 403")
	}
	if said := strings.Join(strings.Fields(out), " "); !strings.Contains(said, "permission was refused") {
		t.Errorf("the apply's output doesn't say a permission was refused:\n%s", out)
	}
}
