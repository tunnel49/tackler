// Package tofuplan builds the JSON documents `tofu show -json <plan>` prints, so that the fake
// tofu can answer for a saved plan. Only what Tackler reads is modelled: resource changes,
// resource drift and output changes, with OpenTofu's field names
// (https://opentofu.org/docs/internals/json-format/).
package tofuplan

import (
	"encoding/json"
	"strconv"
	"strings"
)

// FormatVersion and TofuVersion are the versions the documents claim.
const (
	FormatVersion = "1.2"
	TofuVersion   = "1.10.6"
)

// Plan is one saved plan as `tofu show -json` shows it.
type Plan struct {
	// Changes are resource_changes, in order.
	Changes []Change
	// Outputs are output_changes, by name.
	Outputs map[string]Output
	// Drift is resource_drift: what OpenTofu saw changed outside it while refreshing. Left out
	// of the document when empty.
	Drift []Change
	// Prior, when set, is prior_state: the state the plan was made against.
	Prior *State
}

// State is a state as `tofu show -json` shows it with no plan file, and as a plan's
// prior_state: its managed resources.
type State struct {
	Resources []Resource
}

// Resource is one managed resource instance in a state; its module, type, name and index are
// derived from Address.
type Resource struct {
	Address string
	Tainted bool
}

type stateResourceJSON struct {
	Address         string         `json:"address"`
	Mode            string         `json:"mode"`
	Type            string         `json:"type"`
	Name            string         `json:"name"`
	Index           any            `json:"index,omitempty"`
	ProviderName    string         `json:"provider_name"`
	Values          map[string]any `json:"values"`
	SensitiveValues map[string]any `json:"sensitive_values"`
	Tainted         bool           `json:"tainted,omitempty"`
}

type stateModuleJSON struct {
	Address      string              `json:"address,omitempty"`
	Resources    []stateResourceJSON `json:"resources,omitempty"`
	ChildModules []*stateModuleJSON  `json:"child_modules,omitempty"`
}

type stateJSON struct {
	FormatVersion string `json:"format_version"`
	TofuVersion   string `json:"terraform_version"`
	Values        struct {
		RootModule *stateModuleJSON `json:"root_module"`
	} `json:"values"`
}

func (s State) doc() stateJSON {
	doc := stateJSON{FormatVersion: "1.0", TofuVersion: TofuVersion}
	root := &stateModuleJSON{}
	for _, r := range s.Resources {
		module, mode, typ, name, index := parse(r.Address)
		m := root
		path := ""
		for _, part := range split(module) {
			if part == "module" || part == "" {
				continue
			}
			if path != "" {
				path += "."
			}
			path += "module." + part
			var child *stateModuleJSON
			for _, c := range m.ChildModules {
				if c.Address == path {
					child = c
				}
			}
			if child == nil {
				child = &stateModuleJSON{Address: path}
				m.ChildModules = append(m.ChildModules, child)
			}
			m = child
		}
		m.Resources = append(m.Resources, stateResourceJSON{Address: r.Address, Mode: mode, Type: typ, Name: name,
			Index: index, ProviderName: provider(typ), Values: map[string]any{}, SensitiveValues: map[string]any{}, Tainted: r.Tainted})
	}
	doc.Values.RootModule = root
	return doc
}

// JSON is the state's document, on one line, ending with a newline.
func (s State) JSON() string {
	data, err := json.Marshal(s.doc())
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

// Change is one resource_changes (or resource_drift) entry.
type Change struct {
	// Address is the resource instance's address, such as google_folder.units,
	// module.repos.github_repository.repo["a"] or data.google_project.seed. The module address,
	// mode, type, name, index and provider are derived from it.
	Address string
	// Deposed, when set, is the deposed object's key.
	Deposed string
	// Actions are change.actions, such as ["update"] or ["delete","create"].
	Actions []string
	// Before and After are the object before and after the change; nil is JSON null.
	Before, After any
	// AfterUnknown marks the values known only after apply (true at a path); nil is {}.
	AfterUnknown any
	// BeforeSensitive and AfterSensitive mark sensitive values; nil is false for a null object
	// and {} otherwise.
	BeforeSensitive, AfterSensitive any
	// Importing, when set, is change.importing.
	Importing *Importing
	// PreviousAddress, when set, is the address the object moved from.
	PreviousAddress string
}

// Importing is change.importing.
type Importing struct {
	ID string `json:"id"`
}

// Output is one output_changes entry.
type Output struct {
	Actions       []string
	Before, After any
	// AfterUnknown is true when the value is known only after apply.
	AfterUnknown bool
	// Sensitive marks the output sensitive before and after.
	Sensitive bool
}

type changeJSON struct {
	Actions         []string   `json:"actions"`
	Before          any        `json:"before"`
	After           any        `json:"after"`
	AfterUnknown    any        `json:"after_unknown"`
	BeforeSensitive any        `json:"before_sensitive"`
	AfterSensitive  any        `json:"after_sensitive"`
	Importing       *Importing `json:"importing,omitempty"`
}

type resourceJSON struct {
	Address         string     `json:"address"`
	ModuleAddress   string     `json:"module_address,omitempty"`
	Mode            string     `json:"mode"`
	Type            string     `json:"type"`
	Name            string     `json:"name"`
	Index           any        `json:"index,omitempty"`
	ProviderName    string     `json:"provider_name"`
	Deposed         string     `json:"deposed,omitempty"`
	PreviousAddress string     `json:"previous_address,omitempty"`
	Change          changeJSON `json:"change"`
}

type outputJSON struct {
	Actions         []string `json:"actions"`
	Before          any      `json:"before"`
	After           any      `json:"after"`
	AfterUnknown    bool     `json:"after_unknown"`
	BeforeSensitive bool     `json:"before_sensitive"`
	AfterSensitive  bool     `json:"after_sensitive"`
}

type planJSON struct {
	FormatVersion   string                `json:"format_version"`
	TofuVersion     string                `json:"terraform_version"`
	PriorState      *stateJSON            `json:"prior_state,omitempty"`
	ResourceDrift   []resourceJSON        `json:"resource_drift,omitempty"`
	ResourceChanges []resourceJSON        `json:"resource_changes"`
	OutputChanges   map[string]outputJSON `json:"output_changes"`
	Errored         bool                  `json:"errored"`
}

// JSON is the document, on one line, ending with a newline.
func (p Plan) JSON() string {
	doc := planJSON{
		FormatVersion:   FormatVersion,
		TofuVersion:     TofuVersion,
		ResourceChanges: []resourceJSON{},
		OutputChanges:   map[string]outputJSON{},
	}
	if p.Prior != nil {
		prior := p.Prior.doc()
		doc.PriorState = &prior
	}
	for _, c := range p.Drift {
		doc.ResourceDrift = append(doc.ResourceDrift, c.json())
	}
	for _, c := range p.Changes {
		doc.ResourceChanges = append(doc.ResourceChanges, c.json())
	}
	for name, o := range p.Outputs {
		doc.OutputChanges[name] = outputJSON{
			Actions: actions(o.Actions), Before: o.Before, After: o.After,
			AfterUnknown: o.AfterUnknown, BeforeSensitive: o.Sensitive, AfterSensitive: o.Sensitive,
		}
	}
	data, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

func (c Change) json() resourceJSON {
	module, mode, typ, name, index := parse(c.Address)
	unknown := c.AfterUnknown
	if unknown == nil {
		unknown = map[string]any{}
	}
	return resourceJSON{
		Address:         c.Address,
		ModuleAddress:   module,
		Mode:            mode,
		Type:            typ,
		Name:            name,
		Index:           index,
		ProviderName:    provider(typ),
		Deposed:         c.Deposed,
		PreviousAddress: c.PreviousAddress,
		Change: changeJSON{
			Actions:         actions(c.Actions),
			Before:          c.Before,
			After:           c.After,
			AfterUnknown:    unknown,
			BeforeSensitive: sensitive(c.BeforeSensitive, c.Before),
			AfterSensitive:  sensitive(c.AfterSensitive, c.After),
			Importing:       c.Importing,
		},
	}
}

func actions(a []string) []string {
	if a == nil {
		return []string{}
	}
	return a
}

func sensitive(marks, value any) any {
	if marks != nil {
		return marks
	}
	if value == nil {
		return false
	}
	return map[string]any{}
}

// provider is the provider of a resource type, by its prefix.
func provider(typ string) string {
	prefix, _, _ := strings.Cut(typ, "_")
	switch prefix {
	case "github":
		return "registry.opentofu.org/integrations/github"
	default:
		return "registry.opentofu.org/hashicorp/" + prefix
	}
}

// parse splits an address into module address, mode, type, name and index (nil, a string or
// an int).
func parse(address string) (module, mode, typ, name string, index any) {
	parts := split(address)
	i := 0
	var mods []string
	for i+1 < len(parts) && parts[i] == "module" {
		mods = append(mods, parts[i]+"."+parts[i+1])
		i += 2
	}
	module = strings.Join(mods, ".")
	mode = "managed"
	if i < len(parts) && parts[i] == "data" {
		mode = "data"
		i++
	}
	if i < len(parts) {
		typ = parts[i]
		i++
	}
	if i < len(parts) {
		name = parts[i]
	}
	if open := strings.IndexByte(name, '['); open >= 0 && strings.HasSuffix(name, "]") {
		key := name[open+1 : len(name)-1]
		name = name[:open]
		if s, err := strconv.Unquote(key); err == nil {
			index = s
		} else if n, err := strconv.Atoi(key); err == nil {
			index = n
		} else {
			index = key
		}
	}
	return module, mode, typ, name, index
}

// split splits an address at the dots that are not inside brackets.
func split(address string) []string {
	var parts []string
	depth, inQuote, start := 0, false, 0
	for i := 0; i < len(address); i++ {
		switch ch := address[i]; {
		case ch == '\\' && inQuote:
			i++
		case ch == '"':
			inQuote = !inQuote
		case ch == '[' && !inQuote:
			depth++
		case ch == ']' && !inQuote:
			depth--
		case ch == '.' && depth == 0 && !inQuote:
			parts = append(parts, address[start:i])
			start = i + 1
		}
	}
	return append(parts, address[start:])
}
