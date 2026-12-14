package stage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// untaintSettings reads the Plan run's untaint inputs (UNTAINT_STAGE and UNTAINT, design.md
// Decision 3 of sealed-untaint): the stage to untaint in ("" when empty or none), the addresses
// to untaint, in the order given, and every problem with them.
func untaintSettings(get func(string) string) (string, []string, []string) {
	stage := get("UNTAINT_STAGE")
	if stage == "none" {
		stage = ""
	}
	var problems []string
	if stage != "" && !slices.Contains(stages, stage) {
		problems = append(problems, "unknown stage "+stage+" to untaint in (UNTAINT_STAGE)")
	}
	addresses, bad := untaintAddresses(get)
	problems = append(problems, bad...)
	if (stage == "") != (len(addresses) == 0) {
		problems = append(problems, "an untaint needs both a stage and the addresses to untaint (UNTAINT_STAGE and UNTAINT)")
	}
	return stage, addresses, problems
}

// untaintAddresses reads UNTAINT, the addresses to untaint separated by white space, in the
// order given, and lists every one that is not a literal resource address or is given twice.
func untaintAddresses(get func(string) string) ([]string, []string) {
	var problems []string
	addresses := strings.Fields(get("UNTAINT"))
	for i, a := range addresses {
		if !LiteralAddress(a) {
			problems = append(problems, a+" is not a resource address (UNTAINT), such as google_cloud_run_v2_service.tackler")
		} else if slices.Index(addresses, a) < i && slices.Index(addresses[i+1:], a) < 0 {
			problems = append(problems, a+" is given twice (UNTAINT)")
		}
	}
	return addresses, problems
}

// pulledResource is a resource of a state as `tofu state pull` prints it.
type pulledResource struct {
	Module    string `json:"module"`
	Mode      string `json:"mode"`
	Type      string `json:"type"`
	Name      string `json:"name"`
	Instances []struct {
		IndexKey json.RawMessage `json:"index_key"`
		Status   string          `json:"status"`
	} `json:"instances"`
}

// address is the address of a resource's instance whose index_key is key.
func (r pulledResource) address(key json.RawMessage) string {
	address := r.Type + "." + r.Name
	if r.Module != "" {
		address = r.Module + "." + address
	}
	if k := strings.TrimSpace(string(key)); k != "" && k != "null" {
		address += "[" + k + "]"
	}
	return address
}

// TaintedObjects maps the address of each managed object in a state, as `tofu state pull`
// prints it, to whether it is tainted.
func TaintedObjects(pulled []byte) (map[string]bool, error) {
	var doc *struct {
		Resources []pulledResource `json:"resources"`
	}
	if err := json.Unmarshal(pulled, &doc); err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, errors.New("not a state")
	}
	objects := map[string]bool{}
	for _, r := range doc.Resources {
		if r.Mode != "managed" {
			continue
		}
		for _, in := range r.Instances {
			objects[r.address(in.IndexKey)] = in.Status == "tainted"
		}
	}
	return objects, nil
}

// pullTainted reads stage's state, initialised in its directory, and checks that every address
// is a tainted object in it. It returns the state, which holds values and is never printed
// (design.md Decision 1 of sealed-untaint), or why it stopped.
func (j job) pullTainted(stage string, addresses, tofuEnv []string) ([]byte, string) {
	pulled, objects, msg := j.pullState(stage, tofuEnv)
	if msg != "" {
		return nil, msg
	}
	if msg := refusedUntaint(stage, addresses, objects); msg != "" {
		return nil, msg
	}
	return pulled, ""
}

// pullState reads stage's state, initialised in its directory, never printed, and its managed
// objects with whether each is tainted, or why it can't.
func (j job) pullState(stage string, tofuEnv []string) ([]byte, map[string]bool, string) {
	pulled, err := j.run(run.Command{Name: "tofu", Args: []string{"state", "pull"}, Dir: filepath.Join("tofu", stage), Env: tofuEnv})
	if f := pulled.Failed(err); f != nil {
		return nil, nil, "can't read the state of stage " + stage + ": " + f.Error()
	}
	objects, err := TaintedObjects([]byte(pulled.Stdout))
	if err != nil {
		return nil, nil, "can't read the state of stage " + stage + ": " + err.Error()
	}
	return []byte(pulled.Stdout), objects, ""
}

// refusedUntaint is why Plan won't untaint addresses in stage, given the stage's objects, or ""
// when every address is a tainted object of the state.
func refusedUntaint(stage string, addresses []string, objects map[string]bool) string {
	var refused []string
	for _, a := range addresses {
		tainted, ok := objects[a]
		switch {
		case !ok:
			refused = append(refused, fmt.Sprintf("%s is not in the state of stage %s", a, stage))
		case !tainted:
			refused = append(refused, a+" is not tainted")
		}
	}
	if len(refused) == 0 {
		return ""
	}
	return "can't untaint in stage " + stage + ": " + strings.Join(refused, "; ")
}

// Untaint is a state as `tofu state pull` prints it with the managed objects at addresses no
// longer tainted, and nothing else changed.
func Untaint(pulled []byte, addresses []string) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(pulled))
	dec.UseNumber()
	var doc map[string]any
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	resources, _ := doc["resources"].([]any)
	for _, r := range resources {
		res, ok := r.(map[string]any)
		if !ok {
			return nil, errors.New("a resource of the state is not an object")
		}
		raw, err := json.Marshal(res)
		if err != nil {
			return nil, err
		}
		var named pulledResource
		if err := json.Unmarshal(raw, &named); err != nil {
			return nil, err
		}
		if named.Mode != "managed" {
			continue
		}
		instances, _ := res["instances"].([]any)
		for i, in := range instances {
			inst, ok := in.(map[string]any)
			if !ok || i >= len(named.Instances) {
				return nil, errors.New("an instance of the state is not an object")
			}
			if slices.Contains(addresses, named.address(named.Instances[i].IndexKey)) {
				delete(inst, "status")
			}
		}
	}
	return json.Marshal(doc)
}

// untaintOverride is the file that gives the untainted copy a local backend.
const untaintOverride = "untaint_override.tf"

// planUntainted plans stage against a copy of its state (pulled) with the objects at addresses
// untainted, in a scratch copy of the stage beside it with a local backend, removed before it
// returns, and leaves the saved plan as the stage's own (design.md Decision 1 of
// sealed-untaint). It returns the plan's result, or why it stopped.
func (j job) planUntainted(stage string, pulled []byte, addresses, planArgs, tofuEnv []string, stdout, stderr io.Writer) (run.Result, string) {
	copied, err := Untaint(pulled, addresses)
	if err != nil {
		return run.Result{}, "can't read the state of stage " + stage + ": " + err.Error()
	}
	cantCopy := func(err error) (run.Result, string) {
		return run.Result{}, "can't make an untainted copy of stage " + stage + ": " + err.Error()
	}
	scratch, err := os.MkdirTemp(j.path("tofu"), "."+stage+"-untainted-")
	if err != nil {
		return cantCopy(err)
	}
	defer os.RemoveAll(scratch)
	stageDir := j.path(filepath.Join("tofu", stage))
	if err := copyStage(stageDir, scratch); err != nil {
		return cantCopy(err)
	}
	override := "terraform {\n  backend \"local\" {\n    path = \"untainted.tfstate\"\n  }\n}\n"
	if err := os.WriteFile(filepath.Join(scratch, untaintOverride), []byte(override), 0o644); err != nil {
		return cantCopy(err)
	}
	tofu := func(in io.Reader, args ...string) (run.Result, error) {
		return j.run(run.Command{Name: "tofu", Args: args, Dir: scratch, Env: tofuEnv, Stdin: in, Stdout: stdout, Stderr: stderr})
	}
	if res, err := tofu(nil, "init", "-input=false", "-no-color", "-lock=false", "-reconfigure"); res.Failed(err) != nil {
		return run.Result{}, "can't make an untainted copy of stage " + stage + ": tofu init failed: " + res.Failed(err).Error()
	}
	pushed, err := j.run(run.Command{Name: "tofu", Args: []string{"state", "push", "-lock=false", "-"}, Dir: scratch, Env: tofuEnv, Stdin: bytes.NewReader(copied)})
	if f := pushed.Failed(err); f != nil {
		return run.Result{}, "can't make an untainted copy of stage " + stage + ": tofu state push failed: " + f.Error()
	}
	plan, err := tofu(nil, planArgs...)
	if err != nil || (plan.Code != 0 && plan.Code != 2) {
		return run.Result{}, "tofu plan failed for stage " + stage + ": " + plan.Failed(err).Error()
	}
	if err := os.Rename(filepath.Join(scratch, "plan.tfplan"), filepath.Join(stageDir, "plan.tfplan")); err != nil {
		return run.Result{}, "can't keep the plan of stage " + stage + ": " + err.Error()
	}
	return plan, ""
}

// copyStage copies the stage directory src into dst: regular files with their bytes and mode,
// links as links, a saved plan left out.
func copyStage(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil || rel == "." || rel == "plan.tfplan" {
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
		case d.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case d.Type().IsRegular():
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(target, data, info.Mode().Perm())
		default:
			return fmt.Errorf("%s is not a file, a directory or a link", rel)
		}
	})
}
