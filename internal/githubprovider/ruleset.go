package githubprovider

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"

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

// rulesetResource is github_repository_ruleset: one existing branch ruleset of one of the
// owner's repositories, with its required checks and the rules deletion and update. It leaves
// the ruleset's bypass list as it is (design.md of repository-rulesets, Decision 4).
type rulesetResource struct{ c *client }

type rulesetModel struct {
	ID          types.String `tfsdk:"id"`
	Repository  types.String `tfsdk:"repository"`
	Name        types.String `tfsdk:"name"`
	Enforcement types.String `tfsdk:"enforcement"`
	Include     types.Set    `tfsdk:"include"`
	Exclude     types.Set    `tfsdk:"exclude"`
	// Rules are the types of the ruleset's rules but the required checks, those Tackler can't
	// write included, so that a plan shows what it removes.
	Rules types.Set `tfsdk:"rules"`
	// RequiredChecks are the checks' names with the ID of the App that must report each.
	RequiredChecks types.Map `tfsdk:"required_checks"`
}

func newRulesetResource() resource.Resource { return &rulesetResource{} }

var (
	_ resource.ResourceWithImportState    = (*rulesetResource)(nil)
	_ resource.ResourceWithModifyPlan     = (*rulesetResource)(nil)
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
				"The rule "+strconv.Quote(rule.ValueString())+" can't be set: rules takes only "+strings.Join(writable, " and ")+", and required_checks the checks.")
		}
	}
}

// ModifyPlan refuses to create or delete a ruleset, before anything is applied (design.md of
// repository-rulesets, Decision 6).
func (*rulesetResource) ModifyPlan(_ context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		resp.Diagnostics.AddError("Creating or deleting a ruleset",
			"Rulesets aren't created or deleted yet: Tackler's GitHub provider only imports and changes them. Import this one, or, to leave it on GitHub, take it out of the state with a removed block.")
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

// ruleset is a ruleset as GitHub's API spells it, reduced to what the resource reads and
// writes. go-github's own type drops the types of rules it doesn't know.
type ruleset struct {
	Name        string            `json:"name"`
	Target      string            `json:"target,omitempty"` // read only
	Enforcement string            `json:"enforcement"`
	Conditions  rulesetConditions `json:"conditions"`
	Rules       []rulesetRule     `json:"rules"`
}

type rulesetConditions struct {
	RefName struct {
		Include []string `json:"include"`
		Exclude []string `json:"exclude"`
	} `json:"ref_name"`
}

// rulesetRule is one rule; only the required checks' parameters are kept.
type rulesetRule struct {
	Type       string            `json:"type"`
	Parameters *checksParameters `json:"parameters,omitempty"`
}

// checksRule is the type of the rule that holds the required checks.
const checksRule = "required_status_checks"

// checksParameters are that rule's parameters. Strict (the branch must be up to date) is always
// written false (design.md of repository-rulesets, Decision 3).
type checksParameters struct {
	Strict bool            `json:"strict_required_status_checks_policy"`
	Checks []requiredCheck `json:"required_status_checks"`
}

// requiredCheck is a check and the App that must report it, nil for any.
type requiredCheck struct {
	Context       string `json:"context"`
	IntegrationID *int64 `json:"integration_id,omitempty"`
}

// rulesetPath is the API path of repository's ruleset number.
func (r *rulesetResource) rulesetPath(repository string, number int64) string {
	return "repos/" + r.c.owner + "/" + repository + "/rulesets/" + strconv.FormatInt(number, 10)
}

// lookup gets repository's ruleset number: nil when it doesn't exist, and a problem when GitHub
// can't say. A ruleset not found counts as gone only if its repository answers, so a repository
// the token can't see never empties the state.
func (r *rulesetResource) lookup(ctx context.Context, repository string, number int64) (*ruleset, string) {
	full := r.c.owner + "/" + repository
	req, err := r.c.gh.NewRequest(ctx, http.MethodGet, r.rulesetPath(repository, number), nil)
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

// Create is never reached: ModifyPlan refuses it.
func (*rulesetResource) Create(_ context.Context, _ resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError("Creating ruleset", "Rulesets aren't created or deleted yet.")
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
	rules, checks := []string{}, map[string]*int64{}
	for _, rule := range got.Rules {
		if rule.Type != checksRule {
			rules = append(rules, rule.Type)
			continue
		}
		if rule.Parameters != nil {
			for _, c := range rule.Parameters.Checks {
				checks[c.Context] = c.IntegrationID
			}
		}
	}
	m.Name, m.Enforcement = types.StringValue(got.Name), types.StringValue(got.Enforcement)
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

// body is the ruleset m describes, as GitHub takes it.
func (m rulesetModel) body(ctx context.Context) (ruleset, diag.Diagnostics) {
	b := ruleset{Name: m.Name.ValueString(), Enforcement: m.Enforcement.ValueString(), Rules: []rulesetRule{}}
	var rules []string
	var checks map[string]*int64
	diags := m.Include.ElementsAs(ctx, &b.Conditions.RefName.Include, false)
	diags.Append(m.Exclude.ElementsAs(ctx, &b.Conditions.RefName.Exclude, false)...)
	diags.Append(m.Rules.ElementsAs(ctx, &rules, false)...)
	diags.Append(m.RequiredChecks.ElementsAs(ctx, &checks, false)...)
	for _, rule := range rules {
		b.Rules = append(b.Rules, rulesetRule{Type: rule})
	}
	if len(checks) > 0 {
		p := &checksParameters{}
		for _, name := range slices.Sorted(maps.Keys(checks)) {
			p.Checks = append(p.Checks, requiredCheck{Context: name, IntegrationID: checks[name]})
		}
		b.Rules = append(b.Rules, rulesetRule{Type: checksRule, Parameters: p})
	}
	return b, diags
}

// Update sets the ruleset to what is configured, with GitHub's one call for it, which holds all
// its rules. What the body leaves out, its bypass list and its target, GitHub keeps.
func (r *rulesetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m rulesetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, diags := m.body(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	repository := m.Repository.ValueString()
	_, number, _ := rulesetNumber(m.ID.ValueString())
	put, err := r.c.gh.NewRequest(ctx, http.MethodPut, r.rulesetPath(repository, number), body)
	if err == nil {
		_, err = r.c.gh.Do(put, nil)
	}
	if err != nil {
		resp.Diagnostics.AddError("Updating ruleset", describe("change the ruleset "+body.Name+" of "+r.c.owner+"/"+repository, err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Delete is never reached: ModifyPlan refuses it.
func (*rulesetResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddError("Deleting ruleset", "Rulesets aren't created or deleted yet.")
}
