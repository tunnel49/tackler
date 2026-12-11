package githubprovider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/go-github/v76/github"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// github_label: one issue label on one repo. The pattern for every resource: read the live
// object, write only differences, and treat a 404 on read as "gone" so OpenTofu plans a create.
type labelResource struct{ c *client }

type labelModel struct {
	ID          types.String `tfsdk:"id"`
	Repository  types.String `tfsdk:"repository"`
	Name        types.String `tfsdk:"name"`
	Color       types.String `tfsdk:"color"`
	Description types.String `tfsdk:"description"`
}

func newLabelResource() resource.Resource { return &labelResource{} }

func (r *labelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_label"
}

func (r *labelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Description: "An issue label on a repository.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"repository":  schema.StringAttribute{Required: true, PlanModifiers: replace},
			"name":        schema.StringAttribute{Required: true, PlanModifiers: replace},
			"color":       schema.StringAttribute{Required: true, Description: "Hex, no #."},
			"description": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
		},
	}
}

func (r *labelResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

func (r *labelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repo, name, ok := strings.Cut(req.ID, "/")
	if !ok {
		resp.Diagnostics.AddError("Bad import id", "Use <repo>/<label name>.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repository"), repo)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
}

func (r *labelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m labelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	l, res, err := r.c.gh.Issues.GetLabel(ctx, r.c.owner, m.Repository.ValueString(), m.Name.ValueString())
	if res != nil && res.StatusCode == http.StatusNotFound {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading label", explain(err))
		return
	}
	m.Color = types.StringValue(l.GetColor())
	m.Description = types.StringValue(l.GetDescription())
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *labelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m labelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, _, err := r.c.gh.Issues.CreateLabel(ctx, r.c.owner, m.Repository.ValueString(), &github.Label{
		Name: github.Ptr(m.Name.ValueString()), Color: github.Ptr(m.Color.ValueString()),
		Description: github.Ptr(m.Description.ValueString()),
	})
	if err != nil {
		resp.Diagnostics.AddError("Creating label", explain(err))
		return
	}
	m.ID = types.StringValue(m.Repository.ValueString() + "/" + m.Name.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *labelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m labelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, _, err := r.c.gh.Issues.EditLabel(ctx, r.c.owner, m.Repository.ValueString(), m.Name.ValueString(), &github.Label{
		Color: github.Ptr(m.Color.ValueString()), Description: github.Ptr(m.Description.ValueString()),
	})
	if err != nil {
		resp.Diagnostics.AddError("Updating label", explain(err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *labelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m labelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	res, err := r.c.gh.Issues.DeleteLabel(ctx, r.c.owner, m.Repository.ValueString(), m.Name.ValueString())
	if err != nil && (res == nil || res.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Deleting label", explain(err))
	}
}

// explain turns the API's refusals into what to do, like loom's plan library (ADR 0012).
func explain(err error) string {
	var e *github.ErrorResponse
	if errors.As(err, &e) && e.Response != nil {
		switch e.Response.StatusCode {
		case http.StatusUnauthorized:
			return "The token was refused (expired or wrong App key). " + err.Error()
		case http.StatusForbidden:
			return fmt.Sprintf("Permission refused: this module's App lacks a permission, or isn't installed on the repo. %v", err)
		}
	}
	return err.Error()
}
