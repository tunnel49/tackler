package githubprovider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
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
			"id":                      schema.StringAttribute{Computed: true},
			"repository":              schema.StringAttribute{Required: true},
			"name":                    schema.StringAttribute{Required: true},
			"target":                  schema.StringAttribute{Required: true},
			"enforcement":             schema.StringAttribute{Required: true},
			"include":                 schema.ListAttribute{ElementType: types.StringType, Required: true},
			"exclude":                 schema.ListAttribute{ElementType: types.StringType, Optional: true},
			"deletion":                schema.BoolAttribute{Optional: true},
			"non_fast_forward":        schema.BoolAttribute{Optional: true},
			"required_linear_history": schema.BoolAttribute{Optional: true},
			"update":                  schema.BoolAttribute{Optional: true},
		},
	}
}

func (r *rulesetResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

func (*rulesetResource) Create(context.Context, resource.CreateRequest, *resource.CreateResponse) {}

func (*rulesetResource) Read(context.Context, resource.ReadRequest, *resource.ReadResponse) {}

func (*rulesetResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {}

func (*rulesetResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}
