package stage

import (
	"encoding/json"
	"errors"
)

// stateModule is a module of `tofu show -json` of a state.
type stateModule struct {
	Resources []struct {
		Address string `json:"address"`
		Mode    string `json:"mode"`
	} `json:"resources"`
	ChildModules []stateModule `json:"child_modules"`
}

// StateAddresses is the set of managed resource addresses in `tofu show -json` of a state
// (design.md Decision 4 of plan-refuses-adoption). A state without values has none.
func StateAddresses(show []byte) (map[string]bool, error) {
	var doc *struct {
		Values *struct {
			RootModule stateModule `json:"root_module"`
		} `json:"values"`
	}
	if err := json.Unmarshal(show, &doc); err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, errors.New("not a state")
	}
	addresses := map[string]bool{}
	if doc.Values != nil {
		collect(doc.Values.RootModule, addresses)
	}
	return addresses, nil
}

func collect(m stateModule, addresses map[string]bool) {
	for _, r := range m.Resources {
		if r.Mode == "managed" {
			addresses[r.Address] = true
		}
	}
	for _, c := range m.ChildModules {
		collect(c, addresses)
	}
}
