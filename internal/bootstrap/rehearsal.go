package bootstrap

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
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

// PlannedCreate is a create in the rehearsal's plan.
type PlannedCreate struct {
	Address string         `json:"address"`
	Type    string         `json:"type"`
	After   map[string]any `json:"after"`
}

// PlannedCreates are the creates in `tofu show -json` of a saved plan, in order.
func PlannedCreates(show []byte) ([]PlannedCreate, error) {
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
	var out []PlannedCreate
	for _, rc := range doc.ResourceChanges {
		if len(rc.Change.Actions) == 1 && rc.Change.Actions[0] == "create" {
			out = append(out, PlannedCreate{Address: rc.Address, Type: rc.Type, After: rc.Change.After})
		}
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
	clone, err := os.Getwd()
	if err != nil {
		return err
	}
	for _, rel := range []string{"tofu/" + stage, "config"} {
		if err := copyDir(filepath.Join(clone, filepath.FromSlash(rel)), filepath.Join(dir, "code", filepath.FromSlash(rel))); err != nil {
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
	shown, err := c.tofu0(code, local, inputs, "", "tofu show", "show", "-json", plan)
	if err != nil {
		return err
	}
	creates, err := PlannedCreates([]byte(shown))
	if err != nil {
		return fmt.Errorf("rehearsing stage 0: reading its plan: %v", err)
	}
	for _, pc := range creates {
		id, live, err := c.liveID(pc)
		if err != nil {
			return err
		}
		if live {
			c.imports = append(c.imports, Import{Address: pc.Address, ID: id})
		}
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
	res, err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("rehearsing on a copy of the state of 0-bootstrap: %s: %v", step, err)
	}
	if res.Code != 0 {
		return "", fmt.Errorf("rehearsing on a copy of the state of 0-bootstrap: %s failed (tofu exited %d); nothing was changed", step, res.Code)
	}
	return res.Stdout, nil
}

// liveID finds the live object a planned create would make, and the ID OpenTofu imports it
// with (mapping §1, Import ID).
func (c *cutover) liveID(pc PlannedCreate) (string, bool, error) {
	str := func(k string) string { s, _ := pc.After[k].(string); return s }
	switch pc.Type {
	case "google_folder":
		out, err := c.g.call("resource-manager", "folders", "list", "--organization="+c.s.Org,
			"--filter=displayName="+str("display_name"), "--format=value(name)")
		if err != nil {
			return "", false, fmt.Errorf("reading the folders of organization %s: %v", c.s.Org, err)
		}
		found := strings.Fields(out)
		if len(found) == 0 {
			return "", false, nil
		}
		id, err := exactlyOne("folder named "+str("display_name"), found, "")
		return id, err == nil, err
	case "google_billing_account_iam_member":
		account := str("billing_account_id")
		out, err := c.g.call("billing", "accounts", "get-iam-policy", account, "--format=json")
		var ge gcloudError
		if errors.As(err, &ge) && IsNotFound(ge.stderr) {
			return "", false, nil
		}
		if err != nil {
			return "", false, fmt.Errorf("reading the policy of billing account %s: %v", account, err)
		}
		held, err := parsePolicy(out)
		if err != nil {
			return "", false, fmt.Errorf("reading the policy of billing account %s: %v", account, err)
		}
		if contains(held, Binding{Role: str("role"), Member: str("member")}) {
			return account + " " + str("role") + " " + str("member"), true, nil
		}
	}
	return "", false, nil
}
