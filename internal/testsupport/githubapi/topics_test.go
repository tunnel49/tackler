package githubapi_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

func TestServesAndReplacesARepositorysTopics(t *testing.T) {
	api := githubapi.New(t)
	api.SetTopics("tunnel49/tackler", "old")
	repo := api.URL() + "/repos/tunnel49/tackler"

	if _, body := get(t, repo, "t"); !strings.Contains(body, `"topics":["old"]`) {
		t.Errorf("body %s, want the topic old", body)
	}
	if code, body := do(t, http.MethodPut, repo+"/topics", "t", `{"names":["Loom","factory"]}`); code != http.StatusOK {
		t.Errorf("%d %s, want the topics replaced", code, body)
	}
	if got := api.Topics("tunnel49/tackler"); !slices.Equal(got, []string{"loom", "factory"}) {
		t.Errorf("the topics are %v, want loom and factory in lower case", got)
	}
	for _, body := range []string{`{}`, `{"names":null}`, `{"names":["a"],"more":["b"]}`, `["a"]`} {
		if code, _ := do(t, http.MethodPut, repo+"/topics", "t", body); code != http.StatusUnprocessableEntity {
			t.Errorf("PUT %s answered %d, want 422", body, code)
		}
	}
	if code, _ := do(t, http.MethodPost, repo+"/topics", "t", `{"names":["a"]}`); code != http.StatusMethodNotAllowed {
		t.Errorf("a POST answered %d, want 405: GitHub has no call for one topic", code)
	}
	api.HideRepo("tunnel49/tackler")
	if code, _ := do(t, http.MethodPut, repo+"/topics", "t", `{"names":[]}`); code != http.StatusNotFound {
		t.Errorf("a hidden repository answered %d, want 404", code)
	}
}
