// Behaviour tests for the app-permissions spec (openspec/specs/app-permissions/spec.md), one
// per scenario: the App manifests in config/github/apps/ are read as data.
package apppermissions_test

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// root is the repository, seen from this package's directory.
var root = filepath.Join("..", "..", "..")

// permissions is the default_permissions of config/github/apps/<name> under dir.
func permissions(t *testing.T, dir, name string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "config", "github", "apps", name))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Permissions map[string]string `json:"default_permissions"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return m.Permissions
}

func exactly(t *testing.T, name string, want map[string]string) {
	t.Helper()
	if got := permissions(t, root, name); !maps.Equal(got, want) {
		t.Errorf("%s permissions = %v, want exactly %v", name, got, want)
	}
}

// Requirement: Each App holds exactly what its module needs

// Scenario: The repos App can create a repository from a template
func TestTheReposAppCanCreateARepositoryFromATemplate(t *testing.T) {
	exactly(t, "repos.json", map[string]string{"administration": "write", "contents": "read", "metadata": "read"})
}

// Scenario: The planning App can manage the org's issue fields
func TestThePlanningAppCanManageTheOrgsIssueFields(t *testing.T) {
	exactly(t, "planning.json", map[string]string{"issue_types": "write", "issue_fields": "write", "organization_projects": "write", "metadata": "read"})
}

// Scenario: The labels App is unchanged
func TestTheLabelsAppIsUnchanged(t *testing.T) {
	exactly(t, "labels.json", map[string]string{"issues": "write", "metadata": "read"})
}
