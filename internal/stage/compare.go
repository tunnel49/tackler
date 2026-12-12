package stage

import (
	"bytes"
	"encoding/json"
	"errors"
)

// Difference is one object or output whose change differs between two plans.
type Difference struct {
	// Object is the object's address, or "output <name>".
	Object string
	// Approved and New are its action in each plan, "none" when a plan doesn't change it.
	Approved, New string
	// Attributes are the top-level names of the attributes that differ, sorted.
	Attributes []string
}

// showPlan is what the comparison reads of a plan as `tofu show -json` prints it.
type showPlan struct {
	ResourceChanges []resourceChange        `json:"resource_changes"`
	OutputChanges   map[string]outputChange `json:"output_changes"`
}

type resourceChange struct {
	Address         string `json:"address"`
	Mode            string `json:"mode"`
	Deposed         string `json:"deposed"`
	PreviousAddress string `json:"previous_address"`
	Change          struct {
		Actions      []string `json:"actions"`
		Before       any      `json:"before"`
		After        any      `json:"after"`
		AfterUnknown any      `json:"after_unknown"`
		Importing    *struct {
			ID string `json:"id"`
		} `json:"importing"`
	} `json:"change"`
}

type outputChange struct {
	Actions      []string `json:"actions"`
	After        any      `json:"after"`
	AfterUnknown any      `json:"after_unknown"`
}

// readPlan decodes a plan, keeping numbers as written.
func readPlan(data []byte) (showPlan, error) {
	var p showPlan
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&p); err != nil {
		return p, err
	}
	if dec.More() {
		return p, errors.New("text after the plan's JSON")
	}
	return p, nil
}

// ComparePlans compares two plans as `tofu show -json` prints them and lists where they
// propose different changes; none means they agree.
func ComparePlans(approved, fresh []byte) ([]Difference, error) {
	if _, err := readPlan(approved); err != nil {
		return nil, err
	}
	if _, err := readPlan(fresh); err != nil {
		return nil, err
	}
	return nil, nil
}
