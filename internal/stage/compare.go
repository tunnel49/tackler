package stage

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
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
	ProviderName    string `json:"provider_name"`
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
	return CompareImporting(approved, fresh, nil)
}

// CompareImporting is ComparePlans for a new plan that imports the sealed objects, sealed
// mapping each address to its import ID: the new plan's import of a sealed object with its ID
// is not a difference, and its change is compared as any other (spec stage-import).
func CompareImporting(approved, fresh []byte, sealed map[string]string) ([]Difference, error) {
	a, err := readPlan(approved)
	if err != nil {
		return nil, err
	}
	f, err := readPlan(fresh)
	if err != nil {
		return nil, err
	}
	ac, fc := a.changes(nil), f.changes(sealed)
	var keys []string
	for k := range ac {
		keys = append(keys, k)
	}
	for k := range fc {
		if _, ok := ac[k]; !ok {
			keys = append(keys, k)
		}
	}
	// Objects by address, then outputs by name.
	slices.SortFunc(keys, func(a, b string) int {
		ao, bo := strings.HasPrefix(a, "output "), strings.HasPrefix(b, "output ")
		if ao != bo {
			if ao {
				return 1
			}
			return -1
		}
		return strings.Compare(a, b)
	})
	var diffs []Difference
	for _, k := range keys {
		x, y := ac[k], fc[k]
		attrs := differingAttributes(x.changed, y.changed)
		if x.actions == y.actions && x.importing == y.importing && x.from == y.from && x.output == y.output && len(attrs) == 0 {
			continue
		}
		diffs = append(diffs, Difference{Object: k, Approved: x.label(), New: y.label(), Attributes: attrs})
	}
	return diffs, nil
}

// described is one change as the comparison sees it: its action and its changed attributes,
// each path with its planned value.
type described struct {
	actions   string // change.actions, exactly
	importing string // the import ID, with a marker so that an empty ID still counts
	from      string // previous_address
	changed   map[string]string
	output    string // an output's value after, its leaves as JSON; not shown
}

// label names a change's action for people: import and move first, then the action, replace
// for either order; none for no change.
func (d described) label() string {
	var parts []string
	if d.importing != "" {
		parts = append(parts, "import")
	}
	if d.from != "" {
		parts = append(parts, "move")
	}
	switch d.actions {
	case "", "no-op":
	case "delete,create", "create,delete":
		parts = append(parts, "replace")
	default:
		parts = append(parts, strings.ReplaceAll(d.actions, ",", "+"))
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, "+")
}

// changes are a plan's changes by key; a key not there has action "none". The import of a
// sealed object (address to import ID) with its ID is not counted as an import.
func (p showPlan) changes(sealed map[string]string) map[string]described {
	out := map[string]described{}
	for _, rc := range p.ResourceChanges {
		if rc.Mode == "data" {
			continue
		}
		d := described{actions: strings.Join(rc.Change.Actions, ","), from: rc.PreviousAddress}
		if id, ok := sealed[rc.Address]; rc.Change.Importing != nil && !(ok && id == rc.Change.Importing.ID) {
			d.importing = "id:" + rc.Change.Importing.ID
		}
		if (d.actions == "no-op" || d.actions == "read") && d.importing == "" && d.from == "" {
			continue
		}
		d.changed = changedPaths(rc.Change.Before, rc.Change.After, rc.Change.AfterUnknown)
		// An update of nothing but values the provider fills in is no change: the state lacks
		// them because the object was never read back (stage-apply, "An update that only fills
		// in computed values is no change").
		if d.actions == "update" && d.importing == "" && d.from == "" && onlyUnknown(d.changed) {
			continue
		}
		key := rc.Address
		if rc.Deposed != "" {
			key += " (deposed " + rc.Deposed + ")"
		}
		out[key] = d
	}
	for name, oc := range p.OutputChanges {
		d := described{actions: strings.Join(oc.Actions, ",")}
		if d.actions == "no-op" {
			continue
		}
		value, _ := json.Marshal(withUnknown(leaves(oc.After), oc.AfterUnknown))
		d.output = string(value)
		out["output "+name] = d
	}
	return out
}

// differingAttributes are the top-level names of the paths changed in one description and not
// the other, or changed to another value.
func differingAttributes(x, y map[string]string) []string {
	var names []string
	add := func(path string) {
		name, _, _ := strings.Cut(path, pathSep)
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for path, v := range x {
		if w, ok := y[path]; !ok || w != v {
			add(path)
		}
	}
	for path := range y {
		if _, ok := x[path]; !ok {
			add(path)
		}
	}
	slices.Sort(names)
	return names
}

// pathSep joins the segments of a path; it can't occur in an attribute name.
const pathSep = "\x00"

// changedPaths are the leaf paths whose value differs between before and after, or is known
// only after apply, with the value after (absent or unknown when so).
func changedPaths(before, after, afterUnknown any) map[string]string {
	b, a := leaves(before), withUnknown(leaves(after), afterUnknown)
	out := map[string]string{}
	for path, v := range a {
		if w, ok := b[path]; !ok || w != v || v == unknown {
			out[path] = v
		}
	}
	for path := range b {
		if _, ok := a[path]; !ok {
			out[path] = absent
		}
	}
	return out
}

// absent and unknown mark a path with no value after, and one known only after apply.
const (
	absent  = "\x00absent"
	unknown = "\x00unknown"
)

// withUnknown overlays after_unknown on after's leaves: a true at a path makes that path one
// leaf, unknown, hiding the leaves below it.
func withUnknown(after map[string]string, afterUnknown any) map[string]string {
	var walk func(prefix string, v any)
	walk = func(prefix string, v any) {
		switch x := v.(type) {
		case bool:
			if !x {
				return
			}
			for path := range after {
				if path == prefix || prefix == "" || strings.HasPrefix(path, prefix+pathSep) {
					delete(after, path)
				}
			}
			after[prefix] = unknown
		case map[string]any:
			for k, e := range x {
				walk(join(prefix, k), e)
			}
		case []any:
			for i, e := range x {
				walk(join(prefix, strconv.Itoa(i)), e)
			}
		}
	}
	walk("", afterUnknown)
	return after
}

// join adds a segment to a path.
func join(prefix, seg string) string {
	if prefix == "" {
		return seg
	}
	return prefix + pathSep + seg
}

// leaves flattens a JSON value into its leaf paths and their values, as JSON. A null, an
// empty object and an empty list have no leaf, so they are the same as an absent value.
func leaves(v any) map[string]string {
	out := map[string]string{}
	var walk func(prefix string, v any)
	walk = func(prefix string, v any) {
		switch x := v.(type) {
		case nil:
		case map[string]any:
			for k, e := range x {
				walk(join(prefix, k), e)
			}
		case []any:
			for i, e := range x {
				walk(join(prefix, strconv.Itoa(i)), e)
			}
		default:
			data, _ := json.Marshal(x)
			out[prefix] = string(data)
		}
	}
	walk("", v)
	return out
}

// onlyUnknown reports whether every changed path is known only after apply.
func onlyUnknown(changed map[string]string) bool {
	for _, v := range changed {
		if v != unknown {
			return false
		}
	}
	return true
}
