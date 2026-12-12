package githubprovider_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Scenario: Planning from the state alone makes no request
func TestPlanningFromTheStateAloneMakesNoRequest(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	changed := strings.Replace(labelConfiguration, `"0e8a16"`, `"1d76db"`, 1) + `
resource "github_label" "other" {
  repository  = "tackler"
  name        = "tackler:other"
  color       = "0e8a16"
  description = "Another label"
}
`
	w.write(changed)
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=false", "-out=offline", "-var=token=none")
	if during := api.Requests()[before:]; len(during) != 0 {
		t.Errorf("the plan from the state alone sent %d requests, want none: %+v", len(during), during)
	}

	var plan struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Change  struct {
				Actions []string `json:"actions"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal([]byte(w.must("show", "-json", "offline")), &plan); err != nil {
		t.Fatalf("reading the saved plan: %v", err)
	}
	got := map[string][]string{}
	for _, rc := range plan.ResourceChanges {
		got[rc.Address] = rc.Change.Actions
	}
	for address, want := range map[string]string{"github_label.smoke": "update", "github_label.other": "create"} {
		if !slices.Equal(got[address], []string{want}) {
			t.Errorf("the plan proposes %v for %s, want [%s]", got[address], address, want)
		}
	}
}
