package stage

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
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
	addresses := strings.Fields(get("UNTAINT"))
	for i, a := range addresses {
		if !LiteralAddress(a) {
			problems = append(problems, a+" is not a resource address (UNTAINT), such as google_cloud_run_v2_service.tackler")
		} else if slices.Index(addresses, a) < i && slices.Index(addresses[i+1:], a) < 0 {
			problems = append(problems, a+" is given twice (UNTAINT)")
		}
	}
	if (stage == "") != (len(addresses) == 0) {
		problems = append(problems, "an untaint needs both a stage and the addresses to untaint (UNTAINT_STAGE and UNTAINT)")
	}
	return stage, addresses, problems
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
		base := r.Type + "." + r.Name
		if r.Module != "" {
			base = r.Module + "." + base
		}
		for _, in := range r.Instances {
			address := base
			if key := strings.TrimSpace(string(in.IndexKey)); key != "" && key != "null" {
				address += "[" + key + "]"
			}
			objects[address] = in.Status == "tainted"
		}
	}
	return objects, nil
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
