package bootstrap

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// The rehearsal (design.md Decision 2 of cutover-takes-over-main): stage 0's state is pulled
// into a local copy encrypted with a one-time passphrase, main's entries are moved and removed
// there with OpenTofu's state commands, and stage 0 is planned as Plan does, to find what the
// first Plan would create. The copy is deleted afterwards.

// Import is an object stage 0 declares that is live but in no state: its address and the ID
// to import it with.
type Import struct{ Address, ID string }

// Kinds of a planned change.
const (
	Create  = "create"
	Update  = "update"
	Replace = "replace"
	Destroy = "delete"
)

// PlannedChange is a change in the rehearsal's plan: its kind (Create, Update, Replace or
// Destroy) and, for a create, the object's values known at plan time.
type PlannedChange struct {
	Address string
	Type    string
	Kind    string
	After   map[string]any
}

// PlannedChanges are the changes in `tofu show -json` of a saved plan, in order; no-ops and
// reads are left out.
func PlannedChanges(show []byte) ([]PlannedChange, error) {
	var doc struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Type    string `json:"type"`
			Change  struct {
				Actions []string       `json:"actions"`
				After   map[string]any `json:"after"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(show, &doc); err != nil {
		return nil, err
	}
	var out []PlannedChange
	for _, rc := range doc.ResourceChanges {
		kind := ""
		switch a := rc.Change.Actions; {
		case len(a) == 2:
			kind = Replace
		case len(a) == 1 && (a[0] == Create || a[0] == Update || a[0] == Destroy):
			kind = a[0]
		default:
			continue
		}
		out = append(out, PlannedChange{Address: rc.Address, Type: rc.Type, Kind: kind, After: rc.Change.After})
	}
	return out, nil
}

// rehearse runs the rehearsal of stage 0 and finds the imports.
func (c *cutover) rehearse() error {
	const stage = "0-bootstrap"
	if c.held[stage] == nil {
		return nil
	}
	dir := filepath.Join(c.work, "rehearsal")
	defer os.RemoveAll(dir)
	code := filepath.Join(dir, "code", "tofu", stage)
	for _, rel := range []string{"tofu/" + stage, "config"} {
		if err := copyDir(filepath.Join(c.clone, filepath.FromSlash(rel)), filepath.Join(dir, "code", filepath.FromSlash(rel))); err != nil {
			return fmt.Errorf("copying %s: %v", rel, err)
		}
	}
	override := fmt.Sprintf("terraform {\n  backend \"local\" {\n    path = %q\n  }\n}\n", filepath.Join(dir, "terraform.tfstate"))
	if err := os.WriteFile(filepath.Join(code, "cutover_override.tf"), []byte(override), 0o600); err != nil {
		return err
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	local := LocalEncryption(hex.EncodeToString(b))
	inputs := Stage0Inputs(c.s, c.number, c.names)

	pulled, err := c.tofu0(filepath.Join(c.work, "read", stage), TakeOverEncryption(StateKeyPath(c.s.Project, c.names, stage)), nil, "",
		"pulling main's state", "state", "pull")
	if err != nil {
		return err
	}
	steps := [][]string{{"init", "-input=false", "-no-color"}, {"state", "push", "-"}}
	for _, a := range c.held[stage] {
		switch p, _ := Place(stage, a); p.Placing {
		case Moved:
			steps = append(steps, []string{"state", "mv", a, p.To})
		case Removed:
			steps = append(steps, []string{"state", "rm", a})
		}
	}
	plan := filepath.Join(dir, "rehearsal.tfplan")
	steps = append(steps, []string{"plan", "-input=false", "-no-color", "-refresh=false", "-out=" + plan})
	for _, args := range steps {
		stdin := ""
		if args[0] == "state" && args[1] == "push" {
			stdin = pulled
		}
		if _, err := c.tofu0(code, local, inputs, stdin, "tofu "+strings.Join(args[:min(2, len(args))], " "), args...); err != nil {
			return err
		}
	}
	rewritten, err := c.tofu0(code, local, inputs, "", "tofu state pull", "state", "pull")
	if err != nil {
		return err
	}
	if rewritten, err = LiftDeletionProtection(stage, rewritten); err != nil {
		return fmt.Errorf("rehearsing stage 0: lifting deletion protection: %v", err)
	}
	c.rewritten = map[string]string{stage: rewritten}
	shown, err := c.tofu0(code, local, inputs, "", "tofu show", "show", "-json", plan)
	if err != nil {
		return err
	}
	changes, err := PlannedChanges([]byte(shown))
	if err != nil {
		return fmt.Errorf("rehearsing stage 0: reading its plan: %v", err)
	}
	var refused []string
	for _, pc := range changes {
		grant := strings.HasSuffix(pc.Type, "_iam_member")
		p, _ := Place(stage, pc.Address)
		if pc.Kind == Destroy && p.Placing == Deleted {
			continue
		}
		if (pc.Kind == Replace || pc.Kind == Destroy) && !grant {
			refused = append(refused, fmt.Sprintf("%s (%s)", pc.Address, map[string]string{Replace: "replaced", Destroy: "destroyed"}[pc.Kind]))
			continue
		}
		switch pc.Kind {
		case Update:
			c.updates = append(c.updates, pc.Address)
		case Replace:
			c.replaces = append(c.replaces, pc.Address)
		}
		if pc.Kind != Create {
			continue
		}
		id, live, err := c.liveID(pc)
		if err != nil {
			return err
		}
		if live {
			c.imports = append(c.imports, Import{Address: pc.Address, ID: id})
		} else {
			c.creates = append(c.creates, pc.Address)
		}
	}
	if len(refused) > 0 {
		return fmt.Errorf("stage 0's first Plan after the rewrite would replace or destroy %s: only a grant may be; nothing was changed (docs/bootstrap.md)",
			strings.Join(refused, ", "))
	}
	return nil
}

// tofu0 runs the pinned tofu in dir with enc and inputs, stdin on its standard input when not
// empty, and returns its output; a failure names step and stage 0's rehearsal.
func (c *cutover) tofu0(dir, enc string, inputs []string, stdin, step string, args ...string) (string, error) {
	cmd := run.Command{Name: c.tofu, Args: args, Dir: dir, Env: TofuEnvironment(c.environ, c.token, c.s.Project, enc, inputs), Stderr: c.stderr}
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	res, err := c.runner.Run(cmd)
	if err != nil {
		return "", fmt.Errorf("rehearsing on a copy of the state of 0-bootstrap: %s: %v", step, err)
	}
	if res.Code != 0 {
		return "", fmt.Errorf("rehearsing on a copy of the state of 0-bootstrap: %s failed (tofu exited %d); nothing was changed", step, res.Code)
	}
	return res.Stdout, nil
}

// LiftDeletionProtection sets, in the plain state of stage, the settings that let the first
// Apply delete each entry the rebuild doesn't manage (design.md Decision 3).
func LiftDeletionProtection(stage, plain string) (string, error) {
	dec := json.NewDecoder(strings.NewReader(plain))
	dec.UseNumber()
	var state map[string]any
	if err := dec.Decode(&state); err != nil {
		return "", err
	}
	resources, _ := state["resources"].([]any)
	changed := false
	for _, r := range resources {
		res, _ := r.(map[string]any)
		typ, _ := res["type"].(string)
		name, _ := res["name"].(string)
		lift, ok := deletionProtection[typ]
		if !ok || res["mode"] != "managed" {
			continue
		}
		instances, _ := res["instances"].([]any)
		for _, i := range instances {
			inst, _ := i.(map[string]any)
			address := typ + "." + name
			if k, ok := inst["index_key"].(string); ok {
				address = instance(address, k)
			}
			attrs, _ := inst["attributes"].(map[string]any)
			if p, _ := Place(stage, address); p.Placing != Deleted || attrs == nil {
				continue
			}
			for k, v := range lift {
				attrs[k] = v
			}
			changed = true
		}
	}
	if !changed {
		return plain, nil
	}
	out, err := json.Marshal(state)
	if err != nil {
		return "", err
	}
	return string(out) + "\n", nil
}
