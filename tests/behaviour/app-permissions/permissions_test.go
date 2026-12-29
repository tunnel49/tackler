// Behaviour tests for the app-permissions spec (openspec/specs/app-permissions/spec.md), one
// per scenario: the App manifests in config/github/apps/ are read as data.
package apppermissions_test

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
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

// Scenario: The planning App is unchanged
func TestThePlanningAppIsUnchanged(t *testing.T) {
	exactly(t, "planning.json", map[string]string{"issue_types": "write", "organization_projects": "write", "metadata": "read"})
}

// Scenario: The labels App is unchanged
func TestTheLabelsAppIsUnchanged(t *testing.T) {
	exactly(t, "labels.json", map[string]string{"issues": "write", "metadata": "read"})
}

// Requirement: The readonly App reads all that a module App can but files

// modules are the module Apps' manifests.
var modules = []string{"repos.json", "labels.json", "planning.json"}

// Scenario: A module permission missing from the readonly App is named
func TestAModulePermissionMissingFromTheReadonlyAppIsNamed(t *testing.T) {
	dir := t.TempDir()
	apps := filepath.Join(dir, "config", "github", "apps")
	if err := os.MkdirAll(apps, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, perms := range map[string]string{
		"repos.json":    `{"administration": "write", "contents": "read", "metadata": "read"}`,
		"labels.json":   `{"issues": "write", "metadata": "read"}`,
		"planning.json": `{"issue_types": "write", "metadata": "read"}`,
		"readonly.json": `{"administration": "read", "issue_types": "read", "metadata": "read"}`,
	} {
		if err := os.WriteFile(filepath.Join(apps, name), []byte(`{"default_permissions": `+perms+`}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := missingFromReadonly(t, dir)
	want := []string{"readonly.json lacks issues, which labels.json holds"}
	if !slices.Equal(got, want) {
		t.Errorf("problems = %q, want %q", got, want)
	}
}

// missingFromReadonly names each module App permission that the readonly App under dir lacks,
// but contents, which it never holds.
func missingFromReadonly(t *testing.T, dir string) []string {
	t.Helper()
	readonly := permissions(t, dir, "readonly.json")
	var problems []string
	for _, module := range modules {
		for _, name := range slices.Sorted(maps.Keys(permissions(t, dir, module))) {
			if _, ok := readonly[name]; !ok && name != "contents" {
				problems = append(problems, "readonly.json lacks "+name+", which "+module+" holds")
			}
		}
	}
	return problems
}

// Scenario: Every module permission but contents is on the readonly App
func TestEveryModulePermissionButContentsIsOnTheReadonlyApp(t *testing.T) {
	if _, ok := permissions(t, root, "readonly.json")["contents"]; ok {
		t.Error("readonly.json holds contents")
	}
	for _, problem := range missingFromReadonly(t, root) {
		t.Error(problem)
	}
}

// Scenario: The readonly App holds nothing else
func TestTheReadonlyAppHoldsNothingElse(t *testing.T) {
	held := map[string]bool{}
	for _, module := range modules {
		for name := range permissions(t, root, module) {
			held[name] = true
		}
	}
	for name, level := range permissions(t, root, "readonly.json") {
		if !held[name] {
			t.Errorf("readonly.json holds %s, which no module App holds", name)
		}
		if level != "read" {
			t.Errorf("readonly.json holds %s at %s, not read", name, level)
		}
	}
}
