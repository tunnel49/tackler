package githubprovider

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// The import descriptions of views must name every attribute of github_project_view, as the
// imported state holds visible_fields as null: stage.LiveDifferences compares both ways.
func TestViewDescriptionsNameEveryAttribute(t *testing.T) {
	root, err := fakecli.ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	var schemaResp resource.SchemaResponse
	newProjectViewResource().Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	files, err := filepath.Glob(filepath.Join(root, "tofu", "2-github", "imports", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var d struct {
			To         string                     `json:"to"`
			Attributes map[string]json.RawMessage `json:"attributes"`
		}
		if err := json.Unmarshal(data, &d); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(d.To, ".github_project_view.") {
			continue
		}
		seen++
		for name := range schemaResp.Schema.Attributes {
			if _, ok := d.Attributes[name]; !ok {
				t.Errorf("%s doesn't describe the attribute %s", filepath.Base(f), name)
			}
		}
	}
	if seen == 0 {
		t.Error("no description of a view found")
	}
}
