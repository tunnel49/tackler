package stage

import (
	"encoding/json"
	"errors"
	"slices"
)

// stateModule is a module of `tofu show -json` of a state.
type stateModule struct {
	Resources []struct {
		Address string `json:"address"`
		Mode    string `json:"mode"`
		Tainted bool   `json:"tainted"`
	} `json:"resources"`
	ChildModules []stateModule `json:"child_modules"`
}

// StateAddresses is the set of managed resource addresses in `tofu show -json` of a state
// (design.md Decision 4 of plan-refuses-adoption). A state without values has none.
func StateAddresses(show []byte) (map[string]bool, error) {
	objects, err := StateObjects(show)
	if err != nil {
		return nil, err
	}
	addresses := map[string]bool{}
	for a := range objects {
		addresses[a] = true
	}
	return addresses, nil
}

// StateObjects maps each managed resource address in `tofu show -json` of a state to whether
// the object is tainted. A state without values has none.
func StateObjects(show []byte) (map[string]bool, error) {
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
	objects := map[string]bool{}
	if doc.Values != nil {
		collect(doc.Values.RootModule, objects)
	}
	return objects, nil
}

func collect(m stateModule, objects map[string]bool) {
	for _, r := range m.Resources {
		if r.Mode == "managed" {
			objects[r.Address] = r.Tainted
		}
	}
	for _, c := range m.ChildModules {
		collect(c, objects)
	}
}

// Importing lists, sorted, the addresses of the objects a plan (`tofu show -json` of a saved
// plan) imports: those whose change has a non-null importing (design.md Decision 5).
func Importing(plan []byte) ([]string, error) {
	var doc struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Change  struct {
				Importing json.RawMessage `json:"importing"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(plan, &doc); err != nil {
		return nil, err
	}
	var addresses []string
	for _, rc := range doc.ResourceChanges {
		if len(rc.Change.Importing) > 0 && string(rc.Change.Importing) != "null" {
			addresses = append(addresses, rc.Address)
		}
	}
	slices.Sort(addresses)
	return addresses, nil
}

// importedBy lists, sorted and once each, the objects any of the plans imports.
func importedBy(plans ...[]byte) ([]string, error) {
	var all []string
	for _, p := range plans {
		addresses, err := Importing(p)
		if err != nil {
			return nil, err
		}
		all = append(all, addresses...)
	}
	slices.Sort(all)
	return slices.Compact(all), nil
}
