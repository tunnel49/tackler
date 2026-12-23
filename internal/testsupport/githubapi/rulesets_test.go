package githubapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

var protected = githubapi.Ruleset{ID: 42, Name: "main", Target: "branch", Enforcement: "active",
	Include: []string{"~DEFAULT_BRANCH"}, Rules: []string{"deletion"}, Checks: map[string]int64{"ci": 7}, BypassRoles: []int64{5}}

func TestServesARulesetAsGitHubDoes(t *testing.T) {
	api := githubapi.New(t)
	api.SetRuleset("tunnel49/tackler", protected)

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
		"rules": []any{map[string]any{"type": "deletion"}, map[string]any{"type": "required_status_checks", "parameters": map[string]any{
			"strict_required_status_checks_policy": false,
			"required_status_checks":               []any{map[string]any{"context": "ci", "integration_id": float64(7)}},
		}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAnUnknownOrHiddenRulesetIsNotFound(t *testing.T) {
	api := githubapi.New(t)
	api.SetRuleset("tunnel49/tackler", protected)
	if code, _ := get(t, api.URL()+"/repos/tunnel49/tackler/rulesets/7", "t"); code != http.StatusNotFound {
		t.Errorf("unknown ruleset: status %d, want 404", code)
	}
	api.HideRepo("tunnel49/tackler")
	if code, _ := get(t, api.URL()+"/repos/tunnel49/tackler/rulesets/42", "t"); code != http.StatusNotFound {
		t.Errorf("hidden repository: status %d, want 404", code)
	}
}

// putRuleset sends body to the ruleset 42 and returns the answer's status and body.
func putRuleset(t *testing.T, api *githubapi.Server, body string) (int, string) {
	t.Helper()
	return sendRuleset(t, api, http.MethodPut, "/42", body)
}

// sendRuleset sends body to tackler's rulesets, or to one of them at path.
func sendRuleset(t *testing.T, api *githubapi.Server, method, path, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, api.URL()+"/repos/tunnel49/tackler/rulesets"+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer t")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	answer, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(answer)
}

func TestAnUpdateReplacesTheRulesAndKeepsWhatItLeavesOut(t *testing.T) {
	api := githubapi.New(t)
	api.SetRuleset("tunnel49/tackler", protected)
	if code, body := putRuleset(t, api, `{"rules":[{"type":"update"}]}`); code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, body)
	}
	want := protected
	want.Rules, want.Checks = []string{"update"}, nil
	if got, _ := api.Ruleset("tunnel49/tackler", 42); !reflect.DeepEqual(got, want) {
		t.Errorf("the ruleset is %+v, want %+v", got, want)
	}
	if code, _ := putRuleset(t, api, `{"bypass_actors":[]}`); code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	if got, _ := api.Ruleset("tunnel49/tackler", 42); got.BypassRoles != nil {
		t.Errorf("the bypass list is %v, want an empty list in the body to clear it", got.BypassRoles)
	}
}

func TestRequiredChecksWithoutTheStrictSettingAreRefused(t *testing.T) {
	api := githubapi.New(t)
	api.SetRuleset("tunnel49/tackler", protected)
	code, body := putRuleset(t, api, `{"rules":[{"type":"required_status_checks","parameters":{"required_status_checks":[{"context":"ci"}]}}]}`)
	if code != http.StatusUnprocessableEntity || !strings.Contains(body, "strict_required_status_checks_policy") {
		t.Errorf("status = %d, body %s, want 422 naming the missing setting", code, body)
	}
	if got, _ := api.Ruleset("tunnel49/tackler", 42); !reflect.DeepEqual(got, protected) {
		t.Errorf("the ruleset is %+v, want it unchanged", got)
	}
}

func TestTheStrictSettingIsKeptAndShown(t *testing.T) {
	api := githubapi.New(t)
	api.SetRuleset("tunnel49/tackler", protected)
	code, body := putRuleset(t, api, `{"rules":[{"type":"required_status_checks","parameters":{"strict_required_status_checks_policy":true,"required_status_checks":[{"context":"ci"}]}}]}`)
	if code != http.StatusOK || !strings.Contains(body, `"strict_required_status_checks_policy":true`) {
		t.Errorf("status = %d, body %s, want 200 with the strict setting on", code, body)
	}
	if got, _ := api.Ruleset("tunnel49/tackler", 42); !got.UpToDate {
		t.Errorf("the ruleset is %+v, want the strict setting on", got)
	}
}

func TestARulesetIsCreatedWithANewIDAndDeleted(t *testing.T) {
	api := githubapi.New(t)
	api.SetRuleset("tunnel49/tackler", protected)
	if code, body := sendRuleset(t, api, http.MethodPost, "", `{"name":"new","target":"branch","enforcement":"active","rules":[{"type":"update"}]}`); code != http.StatusCreated {
		t.Fatalf("created: status = %d, body %s", code, body)
	}
	all := api.Rulesets("tunnel49/tackler")
	if len(all) != 2 || all[1].ID == 42 || all[1].Name != "new" || !reflect.DeepEqual(all[1].Rules, []string{"update"}) {
		t.Fatalf("the rulesets are %+v, want 42 and a new one named new", all)
	}
	for _, want := range []int{http.StatusNoContent, http.StatusNotFound} {
		if code, _ := sendRuleset(t, api, http.MethodDelete, "/42", ""); code != want {
			t.Errorf("deleted: status %d, want %d", code, want)
		}
	}
}
