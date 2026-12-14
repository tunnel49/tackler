package githubprovider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// settingsResource is github_repository_settings: settings of one of the owner's existing
// repositories. It never creates or deletes a repository.
type settingsResource struct{ c *client }

func newSettingsResource() resource.Resource { return &settingsResource{} }

func (*settingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_settings"
}

func (*settingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"repository": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"delete_branch_on_merge": schema.BoolAttribute{Required: true},
		},
	}
}

func (r *settingsResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

func (*settingsResource) Create(context.Context, resource.CreateRequest, *resource.CreateResponse) {}
func (*settingsResource) Read(context.Context, resource.ReadRequest, *resource.ReadResponse)       {}
func (*settingsResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {}
func (*settingsResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}
