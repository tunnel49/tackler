package githubapi_test

import (
	"net/http"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

func TestAnswersAnAppBySlugToTheSignedInUser(t *testing.T) {
	api := githubapi.New(t)
	api.SetSignIn(githubapi.SignIn{Code: "c", Token: "ghu_x"})
	api.SetKnownApps("t49-tackler-labels")
	if code, body := get(t, api.URL()+"/apps/t49-tackler-labels", "ghu_x"); code != http.StatusOK {
		t.Errorf("a known App = %d %s, want 200", code, body)
	}
	if code, _ := get(t, api.URL()+"/apps/t49-tackler-other", "ghu_x"); code != http.StatusNotFound {
		t.Errorf("an unknown App = %d, want 404", code)
	}
	if code, _ := get(t, api.URL()+"/apps/t49-tackler-labels", "wrong"); code != http.StatusUnauthorized {
		t.Errorf("another token = %d, want 401", code)
	}
}
