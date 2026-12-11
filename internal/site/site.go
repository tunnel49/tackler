// Package site renders the App bootstrap page (site/apps/index.html) from the App manifests in
// config/github/apps. The manifests are built into the page: it is served from a public mirror
// (tunnel49/tackler-pages, docs/design.md) and can't read this private repo, and a page that
// only knows Tackler's own manifests can't be handed another one through a link.
package site

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
)

// Manifest is one App: its module name and the manifest as committed.
type Manifest struct {
	Module string
	JSON   json.RawMessage
}

// Manifests reads config/github/apps/<module>.json, readonly first (plans need it before any
// write App), then the rest by name.
func Manifests(dir string) ([]Manifest, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var out []Manifest
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		module := strings.TrimSuffix(filepath.Base(f), ".json")
		var m struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		if m.Name != "tunnel49-tackler-"+module {
			return nil, fmt.Errorf("%s: name is %q, want %q", f, m.Name, "tunnel49-tackler-"+module)
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, b); err != nil {
			return nil, err
		}
		out = append(out, Manifest{Module: module, JSON: compact.Bytes()})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no manifests in %s", dir)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if (out[i].Module == "readonly") != (out[j].Module == "readonly") {
			return out[i].Module == "readonly"
		}
		return out[i].Module < out[j].Module
	})
	return out, nil
}

// Apps renders the page. The manifests go in as one JSON object; encoding/json escapes <, > and
// &, so no manifest text can end the script element it sits in.
func Apps(ms []Manifest) ([]byte, error) {
	all := map[string]json.RawMessage{}
	order := []string{}
	for _, m := range ms {
		all[m.Module] = m.JSON
		order = append(order, m.Module)
	}
	data, err := json.Marshal(struct {
		Order []string                   `json:"order"`
		Apps  map[string]json.RawMessage `json:"apps"`
	}{order, all})
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := page.Execute(&b, string(data)); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

var page = template.Must(template.New("apps").Delims("[[", "]]").Parse(pageHTML))
