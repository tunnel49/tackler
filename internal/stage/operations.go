package stage

import (
	"encoding/json"

	"github.com/tunnel49/tackler/internal/operations"
)

// checkOperations says why one of ops can't be done in stage, judged from the stage's plan
// without them (`tofu show -json` of it), or "" (design.md Decision 2 of
// sealed-maintenance-operations).
func checkOperations(stage string, ops []operations.Op, plan []byte) string {
	var doc struct {
		PriorState json.RawMessage `json:"prior_state"`
	}
	if err := json.Unmarshal(plan, &doc); err != nil {
		return "can't read the plan of stage " + stage + ": " + err.Error()
	}
	objects := map[string]bool{}
	if len(doc.PriorState) > 0 && string(doc.PriorState) != "null" {
		var err error
		if objects, err = StateObjects(doc.PriorState); err != nil {
			return "can't read the plan of stage " + stage + ": " + err.Error()
		}
	}
	for _, op := range ops {
		tainted, ok := objects[op.Address]
		switch {
		case op.Verb == "untaint" && !ok:
			return "operation " + op.String() + ": " + op.Address + " is not in the state of stage " + stage
		case op.Verb == "untaint" && !tainted:
			return "operation " + op.String() + ": " + op.Address + " is not tainted in stage " + stage
		}
	}
	return ""
}
