package githubprovider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// labelResource is github_label: one label in one of the owner's repositories.
type labelResource struct{}

func newLabelResource() resource.Resource { return labelResource{} }

func (labelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_label"
}

func (labelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Computed: true},
			"repository":  schema.StringAttribute{Required: true},
			"name":        schema.StringAttribute{Required: true},
			"color":       schema.StringAttribute{Required: true},
			"description": schema.StringAttribute{Optional: true},
		},
	}
}

func (labelResource) Create(context.Context, resource.CreateRequest, *resource.CreateResponse) {}

func (labelResource) Read(context.Context, resource.ReadRequest, *resource.ReadResponse) {}

func (labelResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {}

func (labelResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}
