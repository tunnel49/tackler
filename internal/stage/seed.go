package stage

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"

	"github.com/tunnel49/tackler/internal/importdesc"
)

// addressParts splits a literal resource address into its module path, type, name and index
// key (the key as JSON: a quoted string or a number), as planid.LiteralAddress reads it.
var addressParts = func() *regexp.Regexp {
	id := `[A-Za-z_][A-Za-z0-9_-]*`
	key := `\[(?:[0-9]+|"[^"\\]*")\]`
	return regexp.MustCompile(`^((?:module\.` + id + `(?:` + key + `)?\.)*)(` + id + `)\.(` + id + `)(?:\[([0-9]+|"[^"\\]*")\])?$`)
}()

// Seed is a state as `tofu state pull` prints it (pulled) with each described object added as
// an instance (design.md Decision 2 of import-declared-state): it joins its resource when the
// state has it, else a new resource is appended. The lineage is kept and the serial raised by
// one; nothing else changes.
func Seed(pulled []byte, descs []importdesc.Description) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(pulled))
	dec.UseNumber()
	var doc map[string]any
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, errors.New("not a state")
	}
	serial, ok := doc["serial"].(json.Number)
	n, err := strconv.ParseUint(string(serial), 10, 64)
	if !ok || err != nil {
		return nil, errors.New("the state's serial is not a number")
	}
	doc["serial"] = json.Number(strconv.FormatUint(n+1, 10))
	resources, _ := doc["resources"].([]any)
	for _, d := range descs {
		m := addressParts.FindStringSubmatch(d.To)
		if m == nil {
			return nil, errors.New(d.To + " is not a resource address")
		}
		module, typ, name, key := "", m[2], m[3], m[4]
		if m[1] != "" {
			module = m[1][:len(m[1])-1]
		}
		attributes := map[string]json.RawMessage{}
		for k, v := range d.Attributes {
			attributes[k] = v
		}
		instance := map[string]any{"schema_version": d.SchemaVersion, "attributes": attributes, "sensitive_attributes": []any{}}
		if key != "" {
			instance["index_key"] = json.RawMessage(key)
		}
		joined := false
		for _, r := range resources {
			res, ok := r.(map[string]any)
			if !ok {
				return nil, errors.New("a resource of the state is not an object")
			}
			mod, _ := res["module"].(string)
			if res["mode"] == "managed" && res["type"] == typ && res["name"] == name && mod == module {
				instances, _ := res["instances"].([]any)
				res["instances"] = append(instances, instance)
				joined = true
				break
			}
		}
		if !joined {
			res := map[string]any{"mode": "managed", "type": typ, "name": name, "provider": d.Provider, "instances": []any{instance}}
			if module != "" {
				res["module"] = module
			}
			resources = append(resources, res)
		}
	}
	if len(descs) > 0 {
		doc["resources"] = resources
	}
	return json.Marshal(doc)
}
