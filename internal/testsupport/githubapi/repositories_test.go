package githubapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

func TestCreatesARepositoryWithAReadme(t *testing.T) {
	api := githubapi.New(t)
	code, body := post(t, api.URL()+"/orgs/tunnel49/repos", "t", `{"name":"weft","visibility":"private","auto_init":true}`)
	if code != http.StatusCreated || !strings.Contains(body, `"visibility":"private"`) {
		t.Fatalf("status %d, body %s, want 201 and a private repository", code, body)
	}
	if got, ok := api.Repository("tunnel49/weft"); !ok || got != (githubapi.Repository{Visibility: "private", Readme: true}) {
		t.Errorf("Repository = %+v, %v; want private with a README", got, ok)
	}
	if code, body := post(t, api.URL()+"/orgs/tunnel49/repos", "t", `{"name":"weft"}`); code != http.StatusUnprocessableEntity || !strings.Contains(body, "name already exists") {
		t.Errorf("a taken name: status %d, body %s, want 422 saying the name already exists", code, body)
	}
}

func TestGeneratesARepositoryFromATemplateOnly(t *testing.T) {
	api := githubapi.New(t)
	api.SetRepository("tunnel49/loom-template", githubapi.Repository{IsTemplate: true})
	api.SetRepo("tunnel49/tackler")

	code, _ := post(t, api.URL()+"/repos/tunnel49/loom-template/generate", "t", `{"owner":"tunnel49","name":"weft","private":false}`)
	if code != http.StatusCreated {
		t.Fatalf("status %d, want 201", code)
	}
	if got, _ := api.Repository("tunnel49/weft"); got != (githubapi.Repository{Visibility: "public", GeneratedFrom: "tunnel49/loom-template"}) {
		t.Errorf("Repository = %+v, want public, generated from tunnel49/loom-template", got)
	}
	for _, template := range []string{"tackler", "missing"} {
		if code, _ := post(t, api.URL()+"/repos/tunnel49/"+template+"/generate", "t", `{"owner":"tunnel49","name":"warp"}`); code != http.StatusNotFound {
			t.Errorf("from %s: status %d, want 404", template, code)
		}
	}
	if _, ok := api.Repository("tunnel49/warp"); ok {
		t.Error("tunnel49/warp exists, want nothing generated from a repository that isn't a template")
	}
}

func TestEditsAVisibilityAndRenames(t *testing.T) {
	api := githubapi.New(t)
	api.SetLabel("tunnel49/weft", githubapi.Label{Name: "bug", Color: "d73a4a"})
	if code, body := do(t, http.MethodPatch, api.URL()+"/repos/tunnel49/weft", "t", `{"visibility":"private"}`); code != http.StatusOK || !strings.Contains(body, `"private":true`) {
		t.Fatalf("visibility: status %d, body %s", code, body)
	}
	if code, body := do(t, http.MethodPatch, api.URL()+"/repos/tunnel49/weft", "t", `{"name":"warp"}`); code != http.StatusOK || !strings.Contains(body, `"full_name":"tunnel49/warp"`) {
		t.Fatalf("rename: status %d, body %s", code, body)
	}
	if _, ok := api.Repository("tunnel49/weft"); ok {
		t.Error("tunnel49/weft still exists after the rename")
	}
	if got, _ := api.Repository("tunnel49/warp"); got.Visibility != "private" || len(api.Labels("tunnel49/warp")) != 1 {
		t.Errorf("tunnel49/warp is %+v with labels %+v, want it private with its label", got, api.Labels("tunnel49/warp"))
	}
}
