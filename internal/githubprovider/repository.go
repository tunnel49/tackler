package githubprovider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// repositoryResource is github_repository: one of the owner's repositories. It creates a
// repository but never deletes or re-creates one (design.md of github-provider-repository,
// Decision 1).
type repositoryResource struct{ c *client }

type repositoryModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Visibility types.String `tfsdk:"visibility"`
	Template   types.String `tfsdk:"template"`
}

func newRepositoryResource() resource.Resource { return &repositoryResource{} }

func (*repositoryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository"
}

func (*repositoryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true},
			"name":       schema.StringAttribute{Required: true},
			"visibility": schema.StringAttribute{Required: true},
			"template":   schema.StringAttribute{Optional: true, Computed: true},
		},
	}
}

func (r *repositoryResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

func (*repositoryResource) Create(context.Context, resource.CreateRequest, *resource.CreateResponse) {}

func (*repositoryResource) Read(context.Context, resource.ReadRequest, *resource.ReadResponse) {}

func (*repositoryResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {}

func (*repositoryResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}
