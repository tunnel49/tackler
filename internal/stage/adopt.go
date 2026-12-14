package stage

import (
	"encoding/json"
	"slices"
)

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

// ImportIDs maps the address of each object a plan imports to its import ID.
func ImportIDs(plan []byte) (map[string]string, error) {
	p, err := readPlan(plan)
	if err != nil {
		return nil, err
	}
	ids := map[string]string{}
	for _, rc := range p.ResourceChanges {
		if rc.Change.Importing != nil {
			ids[rc.Address] = rc.Change.Importing.ID
		}
	}
	return ids, nil
}
