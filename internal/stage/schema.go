package stage

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/tunnel49/tackler/internal/importdesc"
)

// Schemas are the providers' schemas of a stage, as `tofu providers schema -json` shows them,
// read offline (design.md Decision 3 of import-declared-state).
type Schemas struct {
	providers map[string]providerSchema
}

type providerSchema struct {
	ResourceSchemas map[string]resourceSchema `json:"resource_schemas"`
}

type resourceSchema struct {
	Version *int         `json:"version"`
	Block   *schemaBlock `json:"block"`
}

type schemaBlock struct {
	Attributes map[string]schemaAttribute `json:"attributes"`
	BlockTypes map[string]struct {
		Block *schemaBlock `json:"block"`
	} `json:"block_types"`
}

type schemaAttribute struct {
	Sensitive  bool `json:"sensitive"`
	NestedType *struct {
		Attributes map[string]schemaAttribute `json:"attributes"`
	} `json:"nested_type"`
}

// ParseSchemas reads `tofu providers schema -json`.
func ParseSchemas(data []byte) (Schemas, error) {
	var doc *struct {
		ProviderSchemas map[string]providerSchema `json:"provider_schemas"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return Schemas{}, err
	}
	if doc == nil || doc.ProviderSchemas == nil {
		return Schemas{}, errors.New("it holds no provider_schemas")
	}
	return Schemas{providers: doc.ProviderSchemas}, nil
}

// providerSource is the source of a provider configuration address as the state writes it
// (provider["<source>"], with .<alias>).
func providerSource(address string) string {
	rest := strings.TrimPrefix(address, `provider["`)
	source, _, _ := strings.Cut(rest, `"]`)
	return source
}

// resourceType is the type of the resource an object's address names: the type of its last
// resource step.
func resourceType(address string) string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(address); i++ {
		switch address[i] {
		case '[':
			depth++
		case ']':
			depth--
		case '.':
			if depth == 0 {
				parts = append(parts, address[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, address[start:])
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-2]
}

// Check checks a description against the schema of its provider: the type is the provider's,
// none of its attributes (nested ones included) is sensitive, its schema_version is the type's, and its attributes are exactly the type's attributes and
// nested block types. The error names the file, the object and attribute names, never a value.
func (s Schemas) Check(d importdesc.Description) error {
	source := providerSource(d.Provider)
	typ := resourceType(d.To)
	prefix := d.Path + ": the description of " + d.To
	provider, ok := s.providers[source]
	if !ok {
		return fmt.Errorf("%s names the provider %s, which the stage's providers don't include", prefix, source)
	}
	rs, ok := provider.ResourceSchemas[typ]
	if !ok || rs.Block == nil || rs.Version == nil {
		return fmt.Errorf("%s is of the type %s, which the provider %s doesn't have", prefix, typ, source)
	}
	if sensitive := sensitiveIn(*rs.Block, ""); len(sensitive) > 0 {
		return fmt.Errorf("%s: the type %s has sensitive attributes (%s), and a description is public: an object of this type can't be imported with a description",
			prefix, typ, strings.Join(sensitive, ", "))
	}
	var problems []string
	if d.SchemaVersion != *rs.Version {
		problems = append(problems, fmt.Sprintf("its schema_version is %d, and the provider's schema of %s is version %d", d.SchemaVersion, typ, *rs.Version))
	}
	var missing, unknown []string
	for name := range rs.Block.Attributes {
		if _, ok := d.Attributes[name]; !ok {
			missing = append(missing, name)
		}
	}
	for name := range rs.Block.BlockTypes {
		if _, ok := d.Attributes[name]; !ok {
			missing = append(missing, name)
		}
	}
	for name := range d.Attributes {
		_, attr := rs.Block.Attributes[name]
		_, block := rs.Block.BlockTypes[name]
		if !attr && !block {
			unknown = append(unknown, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		problems = append(problems, "it misses the attributes "+strings.Join(missing, ", ")+" of "+typ)
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		problems = append(problems, "it has attributes "+typ+" doesn't have: "+strings.Join(unknown, ", "))
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s is not complete for its type: %s; a description holds every attribute and block of the type, as OpenTofu's state does", prefix, strings.Join(problems, "; "))
	}
	return nil
}

// sensitiveIn lists, sorted, the dotted names of the sensitive attributes in b, those of
// nested attributes and blocks included, each under prefix.
func sensitiveIn(b schemaBlock, prefix string) []string {
	var out []string
	var attrs func(map[string]schemaAttribute, string)
	attrs = func(m map[string]schemaAttribute, prefix string) {
		for name, a := range m {
			if a.Sensitive {
				out = append(out, prefix+name)
			}
			if a.NestedType != nil {
				attrs(a.NestedType.Attributes, prefix+name+".")
			}
		}
	}
	attrs(b.Attributes, prefix)
	for name, bt := range b.BlockTypes {
		if bt.Block != nil {
			out = append(out, sensitiveIn(*bt.Block, prefix+name+".")...)
		}
	}
	slices.Sort(out)
	return out
}
