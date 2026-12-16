package plancompare

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tunnel49/tackler/internal/providerbuild"
	"github.com/tunnel49/tackler/internal/run"
)

// scenarioPath is a stage's planning scenario in a tree (slash path), and scenarioName its
// name in the stage copy's tests/.
func scenarioPath(stage string) string {
	return "tests/behaviour/stages/" + stage + "/whole-plan.tftest.hcl"
}

const scenarioName = "whole-plan.tftest.hcl"

// object is one planned object: its actions and the values its block sets.
type object struct {
	Actions []string       `json:"actions"`
	Values  map[string]any `json:"values"`
}

// runs are a scenario's plans: run name -> address -> object.
type runs map[string]map[string]object

// planner plans stages under work with tofu, in the environment env; goEnv is the Go
// toolchain's, which builds Tackler's provider.
type planner struct {
	r     run.Runner
	env   []string
	goEnv []string
	work  string
	// configs are the CLI configurations of the providers built so far, by tree name.
	configs map[string]string
}

// plan plans stage of tree with the scenario (its content) under `tofu test` and returns each
// run's planned objects; the error holds tofu's own message.
func (p planner) plan(tree, name, stage string, scenario []byte) (runs, error) {
	root := filepath.Join(p.work, "plan", name, stage)
	dir := filepath.Join(root, "tofu", stage)
	if err := copyDir(filepath.Join(tree, "tofu", stage), dir); err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(tree, "config")); err == nil {
		if err := copyDir(filepath.Join(tree, "config"), filepath.Join(root, "config")); err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "tests"), 0o755); err != nil {
		return nil, err
	}
	scenario, err := withBootstrapTargets(scenario, dir)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "tests", scenarioName), scenario, 0o644); err != nil {
		return nil, err
	}
	env := p.env
	uses, err := usesTacklersProvider(dir)
	if err != nil {
		return nil, err
	}
	if uses {
		rc, err := p.provider(tree, name)
		if err != nil {
			return nil, err
		}
		env = append(append([]string{}, env...), "TF_CLI_CONFIG_FILE="+rc)
	}
	if _, err := p.tofu(dir, env, "init", "-backend=false", "-input=false", "-no-color"); err != nil {
		return nil, err
	}
	out, err := p.tofu(dir, offline(env), "test", "-no-color", "-json", "-verbose", "-filter=tests/"+scenarioName)
	if err != nil {
		return nil, err
	}
	return plansOf(out)
}

// bootstrapTargetsMarker is what a run limited to the bootstrap set names in its plan
// options, as the stage tests write it.
const bootstrapTargetsMarker = "target = [terraform_data.BOOTSTRAP_TARGETS]"

// withBootstrapTargets writes the bootstrap set of the stage copy in dir (its bootstrap.targets:
// one address per line, `#` comments and blank lines left out) into the scenario in place of
// bootstrapTargetsMarker. A scenario without the marker is returned as it is.
func withBootstrapTargets(scenario []byte, dir string) ([]byte, error) {
	if !bytes.Contains(scenario, []byte(bootstrapTargetsMarker)) {
		return scenario, nil
	}
	data, err := os.ReadFile(filepath.Join(dir, "bootstrap.targets"))
	if err != nil {
		return nil, fmt.Errorf("the scenario is limited to the bootstrap set: %w", err)
	}
	var targets []string
	for _, l := range strings.Split(string(data), "\n") {
		if i := strings.Index(l, "#"); i >= 0 {
			l = l[:i]
		}
		if l = strings.TrimSpace(l); l != "" {
			targets = append(targets, l)
		}
	}
	if len(targets) == 0 {
		return nil, errors.New("the scenario is limited to the bootstrap set, but bootstrap.targets holds no address")
	}
	return bytes.ReplaceAll(scenario, []byte(bootstrapTargetsMarker), []byte("target = ["+strings.Join(targets, ", ")+"]")), nil
}

// provider builds Tackler's provider from the tree's own code, once per tree (design.md,
// Decision 4), and returns the CLI configuration that installs it.
func (p planner) provider(tree, name string) (string, error) {
	if rc, ok := p.configs[name]; ok {
		return rc, nil
	}
	rc, err := providerbuild.Build(p.r, tree, filepath.Join(p.work, "provider", name), p.goEnv)
	if err != nil {
		return "", fmt.Errorf("Tackler's provider: %w", err)
	}
	p.configs[name] = rc
	return rc, nil
}

// usesTacklersProvider reports whether a stage's code (its .tf files) requires Tackler's
// provider.
func usesTacklersProvider(dir string) (bool, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.tf"))
	if err != nil {
		return false, err
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return false, err
		}
		if strings.Contains(string(data), `"`+providerbuild.Source+`"`) {
			return true, nil
		}
	}
	return false, nil
}

// tofu runs tofu in dir; the error carries tofu's own message (its diagnostics, which
// `tofu test -json` writes as JSON lines on standard output, reduced to their text).
func (p planner) tofu(dir string, env []string, args ...string) (string, error) {
	res, err := p.r.Run(run.Command{Name: "tofu", Dir: dir, Env: env, Args: args})
	if err != nil {
		return "", fmt.Errorf("tofu %s: %w", args[0], err)
	}
	if res.Code != 0 {
		msg := strings.TrimSpace(strings.Join(append(diagnostics(res.Stdout), res.Stderr), "\n"))
		return "", fmt.Errorf("tofu %s exited %d: %s", args[0], res.Code, msg)
	}
	return res.Stdout, nil
}

// diagnostics is the text of each error OpenTofu's JSON lines in out hold (its summary and
// detail); nothing else of out, which holds the plans.
func diagnostics(out string) []string {
	var msgs []string
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 0, 1<<20), 256<<20)
	for sc.Scan() {
		var line struct {
			Level      string `json:"@level"`
			Diagnostic *struct {
				Summary string `json:"summary"`
				Detail  string `json:"detail"`
			} `json:"diagnostic"`
		}
		if json.Unmarshal(sc.Bytes(), &line) != nil || line.Level != "error" || line.Diagnostic == nil {
			continue
		}
		msgs = append(msgs, strings.TrimSpace("Error: "+line.Diagnostic.Summary+"\n"+line.Diagnostic.Detail))
	}
	return msgs
}

// plansOf reads each run's plan from `tofu test -json -verbose`'s lines.
func plansOf(out string) (runs, error) {
	got := runs{}
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 0, 1<<20), 256<<20)
	for sc.Scan() {
		var line struct {
			Type string          `json:"type"`
			Run  string          `json:"@testrun"`
			Plan json.RawMessage `json:"test_plan"`
		}
		if json.Unmarshal(sc.Bytes(), &line) != nil || line.Type != "test_plan" {
			continue
		}
		objects, err := configuredObjects(line.Plan)
		if err != nil {
			return nil, err
		}
		got[line.Run] = objects
	}
	return got, sc.Err()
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

// configuredObjects is the plan's objects with, of each, only the attributes its block sets
// (design.md, Decision 5): the others are what a stand-in provider makes up.
func configuredObjects(raw json.RawMessage) (map[string]object, error) {
	var plan planDoc
	if err := json.Unmarshal(raw, &plan); err != nil {
		return nil, fmt.Errorf("the plan tofu test printed: %w", err)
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
	objects := map[string]object{}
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
		objects[rc.Address] = object{Actions: rc.Change.Actions, Values: values}
	}
	return objects, nil
}

// copyDir copies the directory src to dst, leaving out .terraform/.
func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			if d.Name() == ".terraform" {
				return filepath.SkipDir
			}
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
