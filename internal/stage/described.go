package stage

import (
	"bytes"
	"encoding/json"
	"math/big"
	"slices"

	"github.com/tunnel49/tackler/internal/importdesc"
)

// LiveDifference is an object to import that the new plan reads otherwise than its
// description says (design.md Decision 5 of import-declared-state).
type LiveDifference struct {
	Object, Description string // the object's address and its description's path
	// Attributes are the top-level names that differ, sorted, "provider" for the provider.
	Attributes []string
}

// LiveDifferences compares each description's object, as the new plan (`tofu show -json` of
// it) reads it while importing, with the description: the plan's provider_name with the
// description's provider source, the keys of change.before with the description's attribute
// keys, and each attribute's value as JSON values (null differs from {}, [] and ""). An
// object the plan doesn't import is left out.
func LiveDifferences(fresh []byte, descs []importdesc.Description) ([]LiveDifference, error) {
	p, err := readPlan(fresh)
	if err != nil {
		return nil, err
	}
	var out []LiveDifference
	for _, d := range descs {
		i := slices.IndexFunc(p.ResourceChanges, func(rc resourceChange) bool {
			return rc.Address == d.To && rc.Change.Importing != nil
		})
		if i < 0 {
			continue
		}
		rc := p.ResourceChanges[i]
		var names []string
		if rc.ProviderName != providerSource(d.Provider) {
			names = append(names, "provider")
		}
		live, _ := rc.Change.Before.(map[string]any)
		for name, raw := range d.Attributes {
			v, ok := live[name]
			if !ok {
				names = append(names, name)
				continue
			}
			described, err := decodeNumbers(raw)
			if err != nil {
				return nil, err
			}
			if !sameJSON(v, described) {
				names = append(names, name)
			}
		}
		for name := range live {
			if _, ok := d.Attributes[name]; !ok {
				names = append(names, name)
			}
		}
		if len(names) > 0 {
			slices.Sort(names)
			out = append(out, LiveDifference{Object: d.To, Description: d.Path, Attributes: names})
		}
	}
	return out, nil
}

// decodeNumbers decodes a JSON value, keeping numbers as written.
func decodeNumbers(raw json.RawMessage) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	err := dec.Decode(&v)
	return v, err
}

// sameJSON reports whether two decoded JSON values are equal: objects by key, lists in order,
// numbers by value, and null only equal to null.
func sameJSON(a, b any) bool {
	switch x := a.(type) {
	case nil:
		return b == nil
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k, v := range x {
			w, ok := y[k]
			if !ok || !sameJSON(v, w) {
				return false
			}
		}
		return true
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !sameJSON(x[i], y[i]) {
				return false
			}
		}
		return true
	case json.Number:
		y, ok := b.(json.Number)
		if !ok {
			return false
		}
		r, ok1 := new(big.Rat).SetString(string(x))
		s, ok2 := new(big.Rat).SetString(string(y))
		return ok1 && ok2 && r.Cmp(s) == 0
	default:
		return a == b
	}
}
