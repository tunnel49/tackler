package stage

import (
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/operations"
	"github.com/tunnel49/tackler/internal/run"
)

// Run-only files (design.md Decisions 3 and 6 of sealed-maintenance-operations): the operations' blocks, and in Plan's copy the
// local backend that holds the copy of the state.
const (
	operationsFile = "sealed-operations.tf"
	backendFile    = "operations_override.tf"
	localBackend   = "terraform {\n  backend \"local\" {\n    path = \"operations.tfstate\"\n  }\n}\n"
)

// copyOf is the directory, beside the stage's, where Plan plans a stage with its operations.
func copyOf(stage string) string { return filepath.Join("tofu", ".operations-"+stage) }

// planOperations plans stage with ops in a copy of its directory whose state is a local copy of
// the stage's, so that nothing is written to the bucket, and returns OpenTofu's plan, or why it
// stopped. The copy is removed when it returns.
func (j job) planOperations(stage string, ops []operations.Op, tofuEnv []string, stdout, stderr io.Writer) (plan run.Result, shown []byte, msg string) {
	cp := copyOf(stage)
	_ = os.RemoveAll(j.path(cp))
	defer os.RemoveAll(j.path(cp))
	cant := "can't plan the operations of stage " + stage + ": "
	if err := copyDir(j.path(filepath.Join("tofu", stage)), j.path(cp)); err != nil {
		return run.Result{}, nil, cant + err.Error()
	}
	if err := os.WriteFile(j.path(filepath.Join(cp, backendFile)), []byte(localBackend), 0o644); err != nil {
		return run.Result{}, nil, cant + err.Error()
	}
	if code := operations.Code(ops); code != "" {
		if err := os.WriteFile(j.path(filepath.Join(cp, operationsFile)), []byte(code), 0o644); err != nil {
			return run.Result{}, nil, cant + err.Error()
		}
	}
	tofu := func(args ...string) (run.Result, error) {
		return j.run(run.Command{Name: "tofu", Args: args, Dir: cp, Env: tofuEnv, Stdout: stdout, Stderr: stderr})
	}
	if res, err := tofu("init", "-input=false", "-no-color", "-lock=false", "-migrate-state", "-force-copy"); res.Failed(err) != nil {
		return run.Result{}, nil, "tofu init failed for the copy of stage " + stage + ": " + res.Failed(err).Error()
	}
	for _, op := range ops {
		if op.Verb != "untaint" {
			continue
		}
		if res, err := tofu("untaint", "-no-color", "-lock=false", op.Address); res.Failed(err) != nil {
			return run.Result{}, nil, "tofu untaint failed in the copy of stage " + stage + ": " + res.Failed(err).Error()
		}
	}
	plan, err := tofu("plan", "-input=false", "-no-color", "-lock=false", "-refresh=false", "-detailed-exitcode", "-out=plan.tfplan")
	if err != nil || (plan.Code != 0 && plan.Code != 2) {
		return run.Result{}, nil, "tofu plan failed for stage " + stage + " with its operations: " + plan.Failed(err).Error()
	}
	// The state and plans hold values: the plan is read, never printed.
	res, err := j.run(run.Command{Name: "tofu", Args: []string{"show", "-json", "plan.tfplan"}, Dir: cp, Env: tofuEnv})
	if f := res.Failed(err); f != nil {
		return run.Result{}, nil, "can't read the plan of stage " + stage + " with its operations: " + f.Error()
	}
	// The plan with the operations takes the place of the stage's own saved plan.
	data, err := os.ReadFile(j.path(filepath.Join(cp, "plan.tfplan")))
	if err == nil {
		err = os.WriteFile(j.path(savedPlan(stage)), data, 0o644)
	}
	if err != nil {
		return run.Result{}, nil, cant + err.Error()
	}
	return plan, []byte(res.Stdout), ""
}

// copyDir copies the directory src to dst: files with their modes, links as links, and no
// saved plan at its top.
func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		case rel == "plan.tfplan":
			return nil
		case d.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		default:
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(target, data, info.Mode().Perm())
		}
	})
}

// checkOperations says why one of ops can't be done in stage, judged from the stage's plan
// without them (`tofu show -json` of it), or "" (design.md Decision 2 of
// sealed-maintenance-operations).
func checkOperations(stage string, ops []operations.Op, plan []byte) string {
	var doc struct {
		PriorState      json.RawMessage `json:"prior_state"`
		ResourceChanges []struct {
			Address string `json:"address"`
			Change  struct {
				Actions []string `json:"actions"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(plan, &doc); err != nil {
		return "can't read the plan of stage " + stage + ": " + err.Error()
	}
	// The code has an object the state doesn't when the plan would create it, and no longer has
	// one the state does when the plan would destroy it.
	f := facts{objects: map[string]bool{}, created: map[string]bool{}, destroyed: map[string]bool{}, code: true}
	for _, rc := range doc.ResourceChanges {
		switch strings.Join(rc.Change.Actions, ",") {
		case "create":
			f.created[rc.Address] = true
		case "delete":
			f.destroyed[rc.Address] = true
		}
	}
	if len(doc.PriorState) > 0 && string(doc.PriorState) != "null" {
		var err error
		if f.objects, err = StateObjects(doc.PriorState); err != nil {
			return "can't read the plan of stage " + stage + ": " + err.Error()
		}
	}
	return f.check(stage, ops)
}

// facts are what the operations are checked against: the state's objects (address -> tainted)
// and, when code is set, what the code would create and destroy.
type facts struct {
	objects            map[string]bool
	created, destroyed map[string]bool
	code               bool
}

// check says why one of ops can't be done in stage, or "".
func (f facts) check(stage string, ops []operations.Op) string {
	// Each check says what is wrong, or "".
	inState := func(a string) string {
		if _, ok := f.objects[a]; !ok {
			return a + " is not in the state of stage " + stage
		}
		return ""
	}
	notInState := func(a string) string {
		if _, ok := f.objects[a]; ok {
			return a + " is already in the state of stage " + stage
		}
		return ""
	}
	inCode := func(a string) string {
		if f.code && !f.created[a] {
			return a + " is not in the code of stage " + stage
		}
		return ""
	}
	notInCode := func(a string) string {
		if f.code && !f.destroyed[a] {
			return a + " is still in the code of stage " + stage + "; remove it from the code first"
		}
		return ""
	}
	tainted := func(a string) string {
		if !f.objects[a] {
			return a + " is not tainted in stage " + stage
		}
		return ""
	}
	for _, op := range ops {
		var checks []string
		switch op.Verb {
		case "untaint":
			checks = []string{inState(op.Address), tainted(op.Address)}
		case "import":
			checks = []string{notInState(op.Address), inCode(op.Address)}
		case "forget":
			checks = []string{inState(op.Address), notInCode(op.Address)}
		case "move":
			checks = []string{inState(op.Address), notInCode(op.Address), notInState(op.To), inCode(op.To)}
		}
		for _, problem := range checks {
			if problem != "" {
				return "operation " + op.String() + ": " + problem
			}
		}
	}
	return ""
}

// lines are ops in their canonical form, or nil when there are none.
func lines(ops []operations.Op) []string {
	var out []string
	for _, op := range ops {
		out = append(out, op.String())
	}
	return out
}

// notImported are the addresses that no import operation of ops names.
func notImported(addresses []string, ops []operations.Op) []string {
	var out []string
	for _, a := range addresses {
		if !slices.ContainsFunc(ops, func(op operations.Op) bool { return op.Verb == "import" && op.Address == a }) {
			out = append(out, a)
		}
	}
	return out
}
