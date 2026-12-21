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

// offByDefault is an on/off rule, off unless configured.
func offByDefault() schema.BoolAttribute {
	return schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)}
}

var _ resource.ResourceWithImportState = (*rulesetResource)(nil)

// ImportState takes a ruleset by its id, <repository>/<ruleset ID>; Read then fills it in as
// GitHub has it.
func (*rulesetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repository, _, _ := strings.Cut(req.ID, "/")
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repository"), repository)...)
}

func (r *rulesetResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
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
	got, _, err := r.get(ctx, repo, id)
	if err != nil {
		resp.Diagnostics.AddError("Reading ruleset", describe("read the ruleset "+number+" of "+r.c.owner+"/"+repo, err))
		return
	}
	m.Name = types.StringValue(got.Name)
	m.Target = types.StringValue(got.Target)
	m.Enforcement = types.StringValue(got.Enforcement)
	m.Include = stringList(got.Conditions.RefName.Include)
	m.Exclude = stringList(got.Conditions.RefName.Exclude)
	on := map[string]bool{}
	for _, rule := range got.Rules {
		on[rule.Type] = true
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
