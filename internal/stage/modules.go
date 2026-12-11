package stage

import (
	"encoding/json"
	"slices"
	"strings"
)

// Modules lists the top-level modules a plan (`tofu show -json`) changes: sorted, unique,
// comma-separated. Entries that only read or change nothing, and entries outside any module,
// add no name.
func Modules(showJSON []byte) (string, error) {
	var p struct {
		ResourceChanges []struct {
			ModuleAddress string `json:"module_address"`
			Change        struct {
				Actions []string `json:"actions"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(showJSON, &p); err != nil {
		return "", err
	}
	var names []string
	for _, rc := range p.ResourceChanges {
		if a := strings.Join(rc.Change.Actions, ","); a == "no-op" || a == "read" || rc.ModuleAddress == "" {
			continue
		}
		name := strings.TrimPrefix(rc.ModuleAddress, "module.")
		name, _, _ = strings.Cut(name, ".")
		name, _, _ = strings.Cut(name, "[")
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return strings.Join(names, ","), nil
}
