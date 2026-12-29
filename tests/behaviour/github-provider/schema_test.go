package githubprovider_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
)

// providerSchema is one provider's part of `tofu providers schema -json`.
type providerSchema struct {
	ResourceSchemas map[string]struct {
		Block struct {
			Attributes map[string]json.RawMessage `json:"attributes"`
		} `json:"block"`
	} `json:"resource_schemas"`
	DataSourceSchemas map[string]json.RawMessage `json:"data_source_schemas"`
}

// Scenario: The provider offers only the resources listed
func TestTheProviderOffersOnlyTheResourcesListed(t *testing.T) {
	w := newWorkDir(t, labelConfiguration)
	if out, code := w.tofu("init", "-input=false"); code != 0 {
		t.Fatalf("tofu init exited %d, want 0:\n%s", code, out)
	}
	out, code := w.tofu("providers", "schema", "-json")
	if code != 0 {
		t.Fatalf("tofu providers schema exited %d, want 0:\n%s", code, out)
	}

	var doc struct {
		ProviderSchemas map[string]providerSchema `json:"provider_schemas"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("tofu providers schema -json isn't JSON: %v\n%s", err, out)
	}
	schema, ok := doc.ProviderSchemas[source]
	if !ok {
		t.Fatalf("the schema holds no provider %s, only %v", source, slices.Sorted(maps.Keys(doc.ProviderSchemas)))
	}

	if got, want := slices.Sorted(maps.Keys(schema.ResourceSchemas)), []string{"github_issue_field", "github_issue_type", "github_label", "github_project", "github_project_field", "github_project_repository", "github_project_status_options", "github_project_view", "github_repository", "github_repository_environment", "github_repository_ruleset", "github_repository_settings"}; !slices.Equal(got, want) {
		t.Errorf("resource types %v, want exactly %v", got, want)
	}
	for resource, want := range map[string][]string{
		"github_label":                  {"color", "description", "id", "name", "repository"},
		"github_repository_settings":    {"allow_auto_merge", "allow_merge_commit", "allow_rebase_merge", "allow_squash_merge", "delete_branch_on_merge", "has_wiki", "id", "issue_creation_policy", "merge_commit_message", "merge_commit_title", "pull_request_creation_policy", "repository", "squash_merge_commit_message", "squash_merge_commit_title", "topics"},
		"github_repository":             {"id", "name", "template", "visibility"},
		"github_issue_field":            {"description", "id", "name", "options", "visibility"},
		"github_issue_type":             {"color", "description", "enabled", "id", "name"},
		"github_project":                {"id", "number", "short_description", "title"},
		"github_project_status_options": {"id", "options", "project"},
		"github_project_field":          {"id", "name", "options", "project"},
		"github_project_repository":     {"id", "project", "repository"},
		"github_repository_environment": {"admins_can_bypass", "branches", "id", "name", "prevent_self_review", "repository", "reviewers"},
		"github_repository_ruleset":     {"enforcement", "exclude", "id", "include", "merge_queue", "name", "repository", "require_up_to_date", "required_checks", "rules"},
		"github_project_view":           {"filter", "group_by", "id", "layout", "name", "project", "vertical_group_by", "visible_fields"},
	} {
		if r, ok := schema.ResourceSchemas[resource]; ok {
			if got := slices.Sorted(maps.Keys(r.Block.Attributes)); !slices.Equal(got, want) {
				t.Errorf("%s's attributes %v, want %v", resource, got, want)
			}
		}
	}
	if len(schema.DataSourceSchemas) != 0 {
		t.Errorf("the provider offers data sources %v, want none", slices.Sorted(maps.Keys(schema.DataSourceSchemas)))
	}
}
