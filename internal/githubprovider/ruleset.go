package githubprovider

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// rulesetResource is github_repository_ruleset: one branch ruleset of one of the owner's
// repositories, with its required checks, its merge queue and the rules deletion and update. It
// leaves the ruleset's bypass list as it is (design.md of repository-rulesets, Decision 4).
type rulesetResource struct{ c *client }

type rulesetModel struct {
	ID          types.String `tfsdk:"id"`
	Repository  types.String `tfsdk:"repository"`
	Name        types.String `tfsdk:"name"`
	Enforcement types.String `tfsdk:"enforcement"`
	Include     types.Set    `tfsdk:"include"`
	Exclude     types.Set    `tfsdk:"exclude"`
	// Rules are the types of the ruleset's rules but the required checks and the merge queue, those Tackler can't
	// write included, so that a plan shows what it removes.
	Rules types.Set `tfsdk:"rules"`
	// RequiredChecks are the checks' names with the ID of the App that must report each.
	RequiredChecks types.Map `tfsdk:"required_checks"`
	// RequireUpToDate is whether the checks count only on a branch that is up to date with the one
	// it merges into. Not set is off.
	RequireUpToDate types.Bool `tfsdk:"require_up_to_date"`
	// MergeQueue is the merge queue on the ruleset's branches, nil without one.
	MergeQueue *mergeQueue `tfsdk:"merge_queue"`
}

// mergeQueue is a merge queue's settings, all of which GitHub requires.
type mergeQueue struct {
	MergeMethod                  string `tfsdk:"merge_method" json:"merge_method"`
	GroupingStrategy             string `tfsdk:"grouping_strategy" json:"grouping_strategy"`
	MaxEntriesToBuild            int    `tfsdk:"max_entries_to_build" json:"max_entries_to_build"`
	MaxEntriesToMerge            int    `tfsdk:"max_entries_to_merge" json:"max_entries_to_merge"`
	MinEntriesToMerge            int    `tfsdk:"min_entries_to_merge" json:"min_entries_to_merge"`
	MinEntriesToMergeWaitMinutes int    `tfsdk:"min_entries_to_merge_wait_minutes" json:"min_entries_to_merge_wait_minutes"`
	CheckResponseTimeoutMinutes  int    `tfsdk:"check_response_timeout_minutes" json:"check_response_timeout_minutes"`
}

func newRulesetResource() resource.Resource { return &rulesetResource{} }

var (
	_ resource.ResourceWithImportState    = (*rulesetResource)(nil)
	_ resource.ResourceWithValidateConfig = (*rulesetResource)(nil)
)

func (*rulesetResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_ruleset"
}

func (*rulesetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	noStrings := setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{}))
	noChecks := mapdefault.StaticValue(types.MapValueMust(types.Int64Type, map[string]attr.Value{}))
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			// id is <repository>/<ruleset ID>, as the import id.
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"repository": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name":            schema.StringAttribute{Required: true},
			"enforcement":     schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("active")},
			"include":         schema.SetAttribute{ElementType: types.StringType, Required: true},
			"exclude":         schema.SetAttribute{ElementType: types.StringType, Optional: true, Computed: true, Default: noStrings},
			"rules":           schema.SetAttribute{ElementType: types.StringType, Optional: true, Computed: true, Default: noStrings},
			"required_checks": schema.MapAttribute{ElementType: types.Int64Type, Optional: true, Computed: true, Default: noChecks},
			// No default: a state from before this attribute would then differ from the configuration.
			"require_up_to_date": schema.BoolAttribute{Optional: true},
			"merge_queue": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"merge_method":                      schema.StringAttribute{Required: true},
					"grouping_strategy":                 schema.StringAttribute{Required: true},
					"max_entries_to_build":              schema.Int64Attribute{Required: true},
					"max_entries_to_merge":              schema.Int64Attribute{Required: true},
					"min_entries_to_merge":              schema.Int64Attribute{Required: true},
					"min_entries_to_merge_wait_minutes": schema.Int64Attribute{Required: true},
					"check_response_timeout_minutes":    schema.Int64Attribute{Required: true},
				},
			},
		},
	}
}

func (r *rulesetResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

// writable are the rules a configuration may hold in rules.
var writable = []string{"deletion", "update"}

// ValidateConfig refuses a rule Tackler can't write: many take parameters, which rules can't hold.
func (*rulesetResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var rules types.Set
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("rules"), &rules)...)
	for _, v := range rules.Elements() {
		if rule, ok := v.(types.String); ok && !rule.IsUnknown() && !slices.Contains(writable, rule.ValueString()) {
			resp.Diagnostics.AddAttributeError(path.Root("rules"), "Unknown rule",
				"The rule "+strconv.Quote(rule.ValueString())+" can't be set: rules takes only "+strings.Join(writable, " and ")+", required_checks the checks and merge_queue the merge queue.")
		}
	}
}

// rulesetNumber is the ruleset's ID on GitHub, from the resource's id.
func rulesetNumber(id string) (repository string, number int64, ok bool) {
	repository, digits, _ := strings.Cut(id, "/")
	number, err := strconv.ParseInt(digits, 10, 64)
	return repository, number, repository != "" && err == nil && number > 0
}

// ImportState takes a ruleset by its id, <repository>/<ruleset ID>; Read then fills it in as
// GitHub has it.
func (r *rulesetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repository, number, ok := rulesetNumber(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Importing ruleset", "The import id "+strconv.Quote(req.ID)+" is not a ruleset's: give it as <repository>/<ruleset ID>, with GitHub's number for the ruleset, for example tackler/42.")
		return
	}
	got, problem := r.lookup(ctx, repository, number)
	switch {
	case problem != "":
	case got == nil:
		problem = "The ruleset " + strconv.FormatInt(number, 10) + " doesn't exist in " + r.c.owner + "/" + repository + ": there is nothing to import."
	case got.Target != "branch":
		problem = "The ruleset " + got.Name + " of " + r.c.owner + "/" + repository + " can't be imported: its target is " + got.Target + ", and Tackler manages only branch rulesets."
	}
	if problem != "" {
		resp.Diagnostics.AddError("Importing ruleset", problem)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repository"), repository)...)
}

// ruleset is a ruleset as GitHub's API answers it, reduced to what the resource reads.
// go-github's own type leaves out rules of types it doesn't know, which must be seen.
type ruleset struct {
	Name        string `json:"name"`
	Target      string `json:"target"`
	Enforcement string `json:"enforcement"`
	Conditions  struct {
		RefName struct {
			Include []string `json:"include"`
			Exclude []string `json:"exclude"`
		} `json:"ref_name"`
	} `json:"conditions"`
	Rules []struct {
		Type       string `json:"type"`
		Parameters struct {
			Checks []github.RuleStatusCheck `json:"required_status_checks"`
			Strict bool                     `json:"strict_required_status_checks_policy"`
			mergeQueue
		} `json:"parameters"`
	} `json:"rules"`
}

// lookup gets repository's ruleset number: nil when it doesn't exist, and a problem when GitHub
// can't say. A ruleset not found counts as gone only if its repository answers, so a repository
// the token can't see never empties the state.
func (r *rulesetResource) lookup(ctx context.Context, repository string, number int64) (*ruleset, string) {
	full := r.c.owner + "/" + repository
	req, err := r.c.gh.NewRequest(ctx, http.MethodGet, "repos/"+full+"/rulesets/"+strconv.FormatInt(number, 10), nil)
	if err != nil {
		return nil, err.Error()
	}
	var got ruleset
	res, err := r.c.gh.Do(req, &got)
	if err == nil {
		return &got, ""
	}
	if res == nil || res.StatusCode != http.StatusNotFound {
		return nil, describe("read the ruleset "+strconv.FormatInt(number, 10)+" of "+full, err)
	}
	_, res, err = r.c.gh.Repositories.Get(ctx, r.c.owner, repository)
	if res != nil && res.StatusCode == http.StatusNotFound {
		return nil, "The repository " + full + " can't be seen: it doesn't exist, was renamed, or the token can't reach it. " + err.Error()
	}
	if err != nil {
		return nil, describe("read the repository "+full, err)
	}
	return nil, ""
}

// Create makes a branch ruleset as configured, with no bypass list.
func (r *rulesetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m rulesetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, diags := m.body(ctx, r.c.owner)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	branch := github.RulesetTargetBranch
	body.Target = &branch
	repository := m.Repository.ValueString()
	made, _, err := r.c.gh.Repositories.CreateRuleset(ctx, r.c.owner, repository, body)
	if err != nil {
		resp.Diagnostics.AddError("Creating ruleset", describe("create the ruleset "+body.Name+" in "+r.c.owner+"/"+repository, err))
		return
	}
	m.ID = types.StringValue(repository + "/" + strconv.FormatInt(made.GetID(), 10))
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Read takes the ruleset from GitHub, by the ID its id names.
func (r *rulesetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m rulesetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, number, _ := rulesetNumber(m.ID.ValueString())
	got, problem := r.lookup(ctx, m.Repository.ValueString(), number)
	if problem != "" {
		resp.Diagnostics.AddError("Reading ruleset", problem)
		return
	}
	if got == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(m.take(ctx, got)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// take sets m to what GitHub has.
func (m *rulesetModel) take(ctx context.Context, got *ruleset) diag.Diagnostics {
	rules, checks, strict := []string{}, map[string]*int64{}, false
	var queue *mergeQueue
	for _, rule := range got.Rules {
		switch rule.Type {
		case "required_status_checks":
		case "merge_queue":
			queue = &rule.Parameters.mergeQueue
		default:
			rules = append(rules, rule.Type)
		}
		strict = strict || rule.Parameters.Strict
		for _, c := range rule.Parameters.Checks {
			checks[c.Context] = c.IntegrationID
		}
	}
	m.Name, m.Enforcement = types.StringValue(got.Name), types.StringValue(got.Enforcement)
	if strict || !m.RequireUpToDate.IsNull() {
		m.RequireUpToDate = types.BoolValue(strict)
	}
	m.MergeQueue = queue
	var diags diag.Diagnostics
	set := func(to *types.Set, values []string) {
		v, d := types.SetValueFrom(ctx, types.StringType, append([]string{}, values...))
		*to = v
		diags.Append(d...)
	}
	set(&m.Include, got.Conditions.RefName.Include)
	set(&m.Exclude, got.Conditions.RefName.Exclude)
	set(&m.Rules, rules)
	v, d := types.MapValueFrom(ctx, types.Int64Type, checks)
	m.RequiredChecks = v
	return append(diags, d...)
}

// body is the ruleset m describes, as GitHub takes it. Its bypass list and its target are left
// out, so GitHub keeps them.
func (m rulesetModel) body(ctx context.Context, owner string) (github.RepositoryRuleset, diag.Diagnostics) {
	var refs github.RepositoryRulesetRefConditionParameters
	var names []string
	var checks map[string]*int64
	diags := m.Include.ElementsAs(ctx, &refs.Include, false)
	diags.Append(m.Exclude.ElementsAs(ctx, &refs.Exclude, false)...)
	diags.Append(m.Rules.ElementsAs(ctx, &names, false)...)
	diags.Append(m.RequiredChecks.ElementsAs(ctx, &checks, false)...)
	var rules github.RepositoryRulesetRules
	if slices.Contains(names, "deletion") {
		rules.Deletion = &github.EmptyRuleParameters{}
	}
	if slices.Contains(names, "update") {
		rules.Update = &github.UpdateRuleParameters{}
	}
	if len(checks) > 0 {
		rules.RequiredStatusChecks = &github.RequiredStatusChecksRuleParameters{
			StrictRequiredStatusChecksPolicy: m.RequireUpToDate.ValueBool(),
		}
		for _, name := range slices.Sorted(maps.Keys(checks)) {
			rules.RequiredStatusChecks.RequiredStatusChecks = append(rules.RequiredStatusChecks.RequiredStatusChecks,
				&github.RuleStatusCheck{Context: name, IntegrationID: checks[name]})
		}
	}
	if q := m.MergeQueue; q != nil {
		rules.MergeQueue = &github.MergeQueueRuleParameters{
			MergeMethod:                  github.MergeQueueMergeMethod(q.MergeMethod),
			GroupingStrategy:             github.MergeGroupingStrategy(q.GroupingStrategy),
			MaxEntriesToBuild:            q.MaxEntriesToBuild,
			MaxEntriesToMerge:            q.MaxEntriesToMerge,
			MinEntriesToMerge:            q.MinEntriesToMerge,
			MinEntriesToMergeWaitMinutes: q.MinEntriesToMergeWaitMinutes,
			CheckResponseTimeoutMinutes:  q.CheckResponseTimeoutMinutes,
		}
	}
	return github.RepositoryRuleset{
		Name:        m.Name.ValueString(),
		Source:      owner + "/" + m.Repository.ValueString(),
		Enforcement: github.RulesetEnforcement(m.Enforcement.ValueString()),
		Conditions:  &github.RepositoryRulesetConditions{RefName: &refs},
		Rules:       &rules,
	}, diags
}

// Update sets the ruleset to what is configured, with GitHub's one call for it, which holds all
// its rules.
func (r *rulesetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m rulesetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, diags := m.body(ctx, r.c.owner)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	repository := m.Repository.ValueString()
	_, number, _ := rulesetNumber(m.ID.ValueString())
	if _, _, err := r.c.gh.Repositories.UpdateRuleset(ctx, r.c.owner, repository, number, body); err != nil {
		resp.Diagnostics.AddError("Updating ruleset", describe("change the ruleset "+m.Name.ValueString()+" of "+r.c.owner+"/"+repository, err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Delete deletes the ruleset, unless it is already gone.
func (r *rulesetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m rulesetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repository := m.Repository.ValueString()
	_, number, _ := rulesetNumber(m.ID.ValueString())
	res, err := r.c.gh.Repositories.DeleteRuleset(ctx, r.c.owner, repository, number)
	if err != nil && res != nil && res.StatusCode == http.StatusNotFound {
		// Not found is gone only if the repository answers.
		got, problem := r.lookup(ctx, repository, number)
		if got == nil && problem == "" {
			return
		}
	}
	if err != nil {
		resp.Diagnostics.AddError("Deleting ruleset", describe("delete the ruleset "+m.Name.ValueString()+" of "+r.c.owner+"/"+repository, err))
	}
}
