package githubprovider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// github_label: one issue label on one repo. The pattern for every resource: read the live
// object, write only differences, and treat a 404 on read as "gone" so OpenTofu plans a create,
// but only once the repository itself answers: a 404 also comes from a repository the App can't
// see (not installed, renamed), and then nothing may be dropped from the state.
//
// Replace only what GitHub can't change in place. A label can be renamed in place (issues keep
// it), so a new name is an update; deleting and recreating it would strip it from every issue.
// Only moving it to another repository replaces it.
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
			"id":          schema.StringAttribute{Computed: true, Description: "<repository>/<name>; changes on rename."},
			"repository":  schema.StringAttribute{Required: true, PlanModifiers: replace},
			"name":        schema.StringAttribute{Required: true, Description: "Renamed in place when changed."},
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
		if _, rres, rerr := r.c.gh.Repositories.Get(ctx, r.c.owner, m.Repository.ValueString()); rerr != nil {
			if rres != nil && rres.StatusCode == http.StatusNotFound {
				resp.Diagnostics.AddError("Repository not visible", fmt.Sprintf(
					"%s/%s answers 404, so the label can't be read: the module's App isn't installed on it, "+
						"or it was renamed or deleted. Nothing was taken out of the state; fix the install or the "+
						"repository name in the config.", r.c.owner, m.Repository.ValueString()))
			} else {
				resp.Diagnostics.AddError("Reading repository", explain(rerr))
			}
			return
		}
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading label", explain(err))
		return
	}
	m.Name = types.StringValue(l.GetName())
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
	_, _, err := r.c.gh.Issues.CreateLabel(ctx, r.c.owner, m.Repository.ValueString(), github.CreateIssueLabelRequest{
		Name: m.Name.ValueString(), Color: github.Ptr(m.Color.ValueString()),
		Description: github.Ptr(m.Description.ValueString()),
	})
	if err != nil {
		resp.Diagnostics.AddError("Creating label", explain(err))
		return
	}
	m.ID = types.StringValue(m.Repository.ValueString() + "/" + m.Name.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// ModifyPlan keeps the id known when the name doesn't change, so an update shows only what
// changes.
func (r *labelResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state labelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !plan.Name.Equal(state.Name) || !plan.Repository.Equal(state.Repository) {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("id"), state.ID)...)
}

func (r *labelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, old labelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := map[string]string{}
	if !m.Color.Equal(old.Color) {
		body["color"] = m.Color.ValueString()
	}
	if !m.Description.Equal(old.Description) {
		body["description"] = m.Description.ValueString()
	}
	if m.Name.ValueString() != old.Name.ValueString() {
		body["new_name"] = m.Name.ValueString() // renames in place, so issues keep the label
	}
	u := fmt.Sprintf("repos/%s/%s/labels/%s", r.c.owner, m.Repository.ValueString(), url.PathEscape(old.Name.ValueString()))
	ghReq, err := r.c.gh.NewRequest(ctx, http.MethodPatch, u, body)
	if err == nil {
		_, err = r.c.gh.Do(ghReq, nil)
	}
	if err != nil {
		resp.Diagnostics.AddError("Updating label", explain(err))
		return
	}
	m.ID = types.StringValue(m.Repository.ValueString() + "/" + m.Name.ValueString())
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
