// Behaviour tests for the requirement "Moving the configuration changes no planned object"
// (openspec/changes/config-fast-dataset/specs/stage-code/spec.md): each stage, planned with its
// test inputs and the repository's config/gcp/, plans the same objects, by address and
// configured values, as it planned before the configuration moved into FAST's dataset layout.
//
// The plans were recorded from the code and configuration as they were before the move
// (design.md of config-fast-dataset, Decision 5): with TACKLER_RECORD_PLANS=1 these tests write
// <stage>/before-move.plan.json instead of comparing. Only the attributes the stage's code sets
// are kept: the values a stand-in provider makes up for the rest are left out.
package stages_test

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// recordedObject is one object of a recorded plan.
type recordedObject struct {
	Address string         `json:"address"`
	Actions []string       `json:"actions"`
	Values  map[string]any `json:"values"`
}

// Scenario: Stage 0 plans what it planned before the move
// Scenario: The bootstrap set is the same
func TestStage0PlansWhatItPlannedBeforeTheMove(t *testing.T) {
	t.Parallel()
	samePlansAsBeforeTheMove(t, scenario{
		name:  "Stage 0 plans what it planned before the move",
		stage: "0-bootstrap",
		file:  "before-move.tftest.hcl",
	}, "whole", "bootstrap_set")
}

// Scenario: Stage 1 plans what it planned before the move
func TestStage1PlansWhatItPlannedBeforeTheMove(t *testing.T) {
	t.Parallel()
	samePlansAsBeforeTheMove(t, scenario{
		name:  "Stage 1 plans what it planned before the move",
		stage: "1-resman",
		file:  "before-move.tftest.hcl",
	}, "whole")
}

// Scenario: Stage 2 plans what it planned before the move
func TestStage2PlansWhatItPlannedBeforeTheMove(t *testing.T) {
	t.Parallel()
	samePlansAsBeforeTheMove(t, scenario{
		name:  "Stage 2 plans what it planned before the move",
		stage: "2-workloads",
		file:  "before-move.tftest.hcl",
	}, "whole")
}

// samePlansAsBeforeTheMove plans the scenario and compares each named run's planned objects
// with <stage>/before-move.plan.json (or records them there, with TACKLER_RECORD_PLANS=1).
func samePlansAsBeforeTheMove(t *testing.T, sc scenario, runs ...string) {
	t.Helper()
	got := movedPlanObjects(t, sc)
	fixture := filepath.Join(sc.stage, "before-move.plan.json")
	if os.Getenv("TACKLER_RECORD_PLANS") == "1" {
		data, err := json.MarshalIndent(got, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fixture, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatalf("the plan recorded before the move: %v", err)
	}
	var want map[string][]recordedObject
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatalf("%s: %v", fixture, err)
	}
	for _, run := range runs {
		if len(want[run]) == 0 {
			t.Fatalf("%s records no object for run %q", fixture, run)
		}
		wantByAddress := map[string]string{}
		for _, o := range want[run] {
			wantByAddress[o.Address] = canonical(t, o)
		}
		gotByAddress := map[string]string{}
		for _, o := range got[run] {
			gotByAddress[o.Address] = canonical(t, o)
		}
		for a, w := range wantByAddress {
			g, ok := gotByAddress[a]
			switch {
			case !ok:
				t.Errorf("Scenario %q: run %q no longer plans %s", sc.name, run, a)
			case g != w:
				t.Errorf("Scenario %q: run %q plans %s otherwise:\nbefore the move: %s\nnow:             %s", sc.name, run, a, w, g)
			}
		}
		for a, g := range gotByAddress {
			if _, ok := wantByAddress[a]; !ok {
				t.Errorf("Scenario %q: run %q plans %s, which it didn't before the move: %s", sc.name, run, a, g)
			}
		}
	}
}

func canonical(t *testing.T, o recordedObject) string {
	t.Helper()
	data, err := json.Marshal(o)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// movedPlanObjects runs the scenario file with `tofu test -json -verbose` (which must pass) and
// returns each run's planned objects, sorted by address, with the configured attributes only.
func movedPlanObjects(t *testing.T, sc scenario) map[string][]recordedObject {
	t.Helper()
	dir, env := readyScenario(t, sc)
	out, code := tofu(t, dir, env, "test", "-no-color", "-json", "-verbose", "-filter=tests/"+sc.file)
	if code != 0 {
		t.Fatalf("Scenario %q: tofu test failed (exit %d), want it to pass:\n%s", sc.name, code, out)
	}
	runs := map[string][]recordedObject{}
	sc2 := bufio.NewScanner(strings.NewReader(out))
	sc2.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for sc2.Scan() {
		var line struct {
			Type string          `json:"type"`
			Run  string          `json:"@testrun"`
			Plan json.RawMessage `json:"test_plan"`
		}
		if json.Unmarshal(sc2.Bytes(), &line) != nil || line.Type != "test_plan" {
			continue
		}
		runs[line.Run] = configuredObjects(t, line.Plan)
	}
	if err := sc2.Err(); err != nil {
		t.Fatal(err)
	}
	return runs
}

// planDoc is the part of a JSON plan read here.
type planDoc struct {
	ResourceChanges []struct {
		ModuleAddress string `json:"module_address"`
		Address       string `json:"address"`
		Mode          string `json:"mode"`
		Type          string `json:"type"`
		Name          string `json:"name"`
		Change        struct {
			Actions []string       `json:"actions"`
			After   map[string]any `json:"after"`
		} `json:"change"`
	} `json:"resource_changes"`
	Configuration struct {
		RootModule configModule `json:"root_module"`
	} `json:"configuration"`
}

type configModule struct {
	Resources []struct {
		Address     string                     `json:"address"`
		Expressions map[string]json.RawMessage `json:"expressions"`
	} `json:"resources"`
	ModuleCalls map[string]struct {
		Module configModule `json:"module"`
	} `json:"module_calls"`
}

var instanceKey = regexp.MustCompile(`\[[^\]]*\]`)

// configuredObjects is the plan's objects with, of each, only the attributes its block sets.
func configuredObjects(t *testing.T, raw json.RawMessage) []recordedObject {
	t.Helper()
	var plan planDoc
	if err := json.Unmarshal(raw, &plan); err != nil {
		t.Fatalf("the plan tofu test printed: %v", err)
	}
	configured := map[string]map[string]json.RawMessage{}
	var walk func(prefix string, m configModule)
	walk = func(prefix string, m configModule) {
		for _, r := range m.Resources {
			configured[prefix+r.Address] = r.Expressions
		}
		for name, call := range m.ModuleCalls {
			walk(prefix+"module."+name+".", call.Module)
		}
	}
	walk("", plan.Configuration.RootModule)
	var objects []recordedObject
	for _, rc := range plan.ResourceChanges {
		block := rc.Type + "." + rc.Name
		if rc.Mode == "data" {
			block = "data." + block
		}
		if rc.ModuleAddress != "" {
			block = instanceKey.ReplaceAllString(rc.ModuleAddress, "") + "." + block
		}
		values := map[string]any{}
		for k := range configured[block] {
			if v, ok := rc.Change.After[k]; ok {
				values[k] = v
			}
		}
		objects = append(objects, recordedObject{Address: rc.Address, Actions: rc.Change.Actions, Values: values})
	}
	slices.SortFunc(objects, func(a, b recordedObject) int { return strings.Compare(a.Address, b.Address) })
	return objects
}
