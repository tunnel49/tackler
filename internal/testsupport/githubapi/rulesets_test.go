package githubapi_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

func TestServesARulesetAsGitHubDoes(t *testing.T) {
	api := githubapi.New(t)
	api.SetRuleset("tunnel49/tackler", githubapi.Ruleset{ID: 42, Name: "main", Target: "branch", Enforcement: "active",
		Include: []string{"~DEFAULT_BRANCH"}, Rules: []string{"deletion"}})

	code, body := get(t, api.URL()+"/repos/tunnel49/tackler/rulesets/42", "t")
	if code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"id": float64(42), "name": "main", "target": "branch", "source_type": "Repository", "enforcement": "active",
		"conditions": map[string]any{"ref_name": map[string]any{"include": []any{"~DEFAULT_BRANCH"}, "exclude": []any{}}},
		"rules":      []any{map[string]any{"type": "deletion"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAnUnknownOrHiddenRulesetIsNotFound(t *testing.T) {
	api := githubapi.New(t)
	api.SetRuleset("tunnel49/tackler", githubapi.Ruleset{ID: 42, Name: "main"})
	if code, _ := get(t, api.URL()+"/repos/tunnel49/tackler/rulesets/7", "t"); code != http.StatusNotFound {
		t.Errorf("unknown ruleset: status %d, want 404", code)
	}
	api.HideRepo("tunnel49/tackler")
	if code, _ := get(t, api.URL()+"/repos/tunnel49/tackler/rulesets/42", "t"); code != http.StatusNotFound {
		t.Errorf("hidden repository: status %d, want 404", code)
	}
}
