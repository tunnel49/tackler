package githubprovider

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// rulesetResource is github_repository_ruleset: one ruleset of one of the owner's existing
// repositories, with the four on/off rules it manages.
type rulesetResource struct{ c *client }

type rulesetModel struct {
	ID                    types.String `tfsdk:"id"`
	Repository            types.String `tfsdk:"repository"`
	Name                  types.String `tfsdk:"name"`
	Target                types.String `tfsdk:"target"`
	Enforcement           types.String `tfsdk:"enforcement"`
	Include               types.List   `tfsdk:"include"`
	Exclude               types.List   `tfsdk:"exclude"`
	Deletion              types.Bool   `tfsdk:"deletion"`
	NonFastForward        types.Bool   `tfsdk:"non_fast_forward"`
	RequiredLinearHistory types.Bool   `tfsdk:"required_linear_history"`
	Update                types.Bool   `tfsdk:"update"`
}

func newRulesetResource() resource.Resource { return &rulesetResource{} }

func (*rulesetResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_ruleset"
}

func (*rulesetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"repository":  schema.StringAttribute{Required: true},
			"name":        schema.StringAttribute{Required: true},
			"target":      schema.StringAttribute{Required: true},
			"enforcement": schema.StringAttribute{Required: true},
			"include":     schema.ListAttribute{ElementType: types.StringType, Required: true},
			"exclude": schema.ListAttribute{ElementType: types.StringType, Optional: true, Computed: true,
				Default: listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{}))},
			"deletion":                offByDefault(),
			"non_fast_forward":        offByDefault(),
			"required_linear_history": offByDefault(),
			"update":                  offByDefault(),
		},
	}
}

// managedRules are the rule types the resource holds, each as an on/off attribute.
var managedRules = map[string]bool{"deletion": true, "non_fast_forward": true, "required_linear_history": true, "update": true}

// offByDefault is an on/off rule, off unless configured.
func offByDefault() schema.BoolAttribute {
	return schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)}
}

var _ resource.ResourceWithImportState = (*rulesetResource)(nil)

// ImportState takes a ruleset by its id, <repository>/<ruleset ID>; Read then fills it in as
// GitHub has it.
func (r *rulesetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repository, number, ok := strings.Cut(req.ID, "/")
	id, err := strconv.ParseInt(number, 10, 64)
	if !ok || repository == "" || err != nil || id <= 0 {
		resp.Diagnostics.AddError("Importing ruleset", "The id "+strconv.Quote(req.ID)+" is not a ruleset's: give it as <repository>/<ruleset ID>, GitHub's number for the ruleset, for example tackler/42.")
		return
	}
	got, problem := r.lookup(ctx, repository, id)
	if problem != "" {
		resp.Diagnostics.AddError("Importing ruleset", problem)
		return
	}
	if got == nil {
		resp.Diagnostics.AddError("Importing ruleset", "The ruleset "+number+" doesn't exist in "+r.c.owner+"/"+repository+": there is nothing to import.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repository"), repository)...)
}

func (r *rulesetResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

var _ resource.ResourceWithModifyPlan = (*rulesetResource)(nil)

// ModifyPlan refuses any planned create, update or delete: the resource only imports and reads
// rulesets so far (design.md, Decision 3). An import that matches, and no change, pass.
func (*rulesetResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if !req.State.Raw.IsNull() && !req.Plan.Raw.IsNull() && req.Plan.Raw.Equal(req.State.Raw) {
		return
	}
	if req.State.Raw.IsNull() && req.Plan.Raw.IsNull() {
		return
	}
	resp.Diagnostics.AddError("Changing ruleset",
		"The plan would create, change or delete this ruleset, but rulesets aren't changed yet. Tackler's GitHub provider only imports and reads them so far; make the configuration match the ruleset as GitHub has it.")
}

func (*rulesetResource) Create(context.Context, resource.CreateRequest, *resource.CreateResponse) {}

// Read takes the ruleset from GitHub, by the ID its id names.
func (r *rulesetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m rulesetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repo := m.Repository.ValueString()
	_, number, _ := strings.Cut(m.ID.ValueString(), "/")
	id, _ := strconv.ParseInt(number, 10, 64)
	got, problem := r.lookup(ctx, repo, id)
	if problem != "" {
		resp.Diagnostics.AddError("Reading ruleset", problem)
		return
	}
	if got == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.Name = types.StringValue(got.Name)
	m.Target = types.StringValue(got.Target)
	m.Enforcement = types.StringValue(got.Enforcement)
	m.Include = stringList(got.Conditions.RefName.Include)
	m.Exclude = stringList(got.Conditions.RefName.Exclude)
	on := map[string]bool{}
	var unmanaged []string
	for _, rule := range got.Rules {
		if !managedRules[rule.Type] {
			unmanaged = append(unmanaged, rule.Type)
		}
		on[rule.Type] = true
	}
	if len(unmanaged) > 0 {
		// GitHub's update replaces a ruleset's whole list of rules: managing this ruleset
		// would drop the rules the resource can't hold (design.md, Decision 2).
		resp.Diagnostics.AddError("Reading ruleset", "The ruleset "+got.Name+" ("+number+") of "+r.c.owner+"/"+repo+" holds rules Tackler doesn't manage: "+strings.Join(unmanaged, ", ")+". It manages only deletion, non_fast_forward, required_linear_history and update, so it leaves this ruleset as it is.")
		return
	}
	m.Deletion = types.BoolValue(on["deletion"])
	m.NonFastForward = types.BoolValue(on["non_fast_forward"])
	m.RequiredLinearHistory = types.BoolValue(on["required_linear_history"])
	m.Update = types.BoolValue(on["update"])
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// stringList is a list attribute holding ss, empty for none.
func stringList(ss []string) types.List {
	values := make([]attr.Value, len(ss))
	for i, v := range ss {
		values[i] = types.StringValue(v)
	}
	return types.ListValueMust(types.StringType, values)
}

// liveRuleset is a ruleset as GitHub's API answers it, reduced to what the resource reads. Its
// rules are kept by type, so a rule the resource doesn't manage is seen.
type liveRuleset struct {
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
		Type string `json:"type"`
	} `json:"rules"`
}

// lookup gets repo's ruleset id: nil when it doesn't exist, and a problem when GitHub can't
// say. A ruleset not found counts as gone only if its repository answers, so a repository the
// token can't see never empties the state.
func (r *rulesetResource) lookup(ctx context.Context, repo string, id int64) (*liveRuleset, string) {
	got, res, err := r.get(ctx, repo, id)
	if res != nil && res.StatusCode == http.StatusNotFound {
		_, repoRes, repoErr := r.c.gh.Repositories.Get(ctx, r.c.owner, repo)
		if repoRes != nil && repoRes.StatusCode == http.StatusNotFound {
			return nil, "The repository " + r.c.owner + "/" + repo + " can't be seen: it doesn't exist, was renamed, or the token can't reach it."
		}
		if repoErr != nil {
			return nil, describe("read the repository "+r.c.owner+"/"+repo, repoErr)
		}
		return nil, ""
	}
	if err != nil {
		return nil, describe("read the ruleset "+strconv.FormatInt(id, 10)+" of "+r.c.owner+"/"+repo, err)
	}
	return got, ""
}

// get reads repo's ruleset id from GitHub.
func (r *rulesetResource) get(ctx context.Context, repo string, id int64) (*liveRuleset, *github.Response, error) {
	req, err := r.c.gh.NewRequest(ctx, http.MethodGet, "repos/"+r.c.owner+"/"+repo+"/rulesets/"+strconv.FormatInt(id, 10), nil)
	if err != nil {
		return nil, nil, err
	}
	var got liveRuleset
	res, err := r.c.gh.Do(req, &got)
	return &got, res, err
}

func (*rulesetResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {}

func (*rulesetResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}
