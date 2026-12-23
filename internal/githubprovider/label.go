package githubprovider

import (
	"context"
	"errors"
	"net/http"
	"strconv"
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

// labelResource is github_label: one label in one of the owner's repositories.
type labelResource struct{ c *client }

type labelModel struct {
	ID          types.String `tfsdk:"id"`
	Repository  types.String `tfsdk:"repository"`
	Name        types.String `tfsdk:"name"`
	Color       types.String `tfsdk:"color"`
	Description types.String `tfsdk:"description"`
}

// labelID is a label's id: its repository and name, as <repository>/<name>.
func labelID(m labelModel) types.String {
	return types.StringValue(m.Repository.ValueString() + "/" + m.Name.ValueString())
}

// describe is the message for an error from GitHub while attempting what: a refused token
// and a refused permission say so, any other error is given as it is.
func describe(what string, err error) string {
	var e *github.ErrorResponse
	if errors.As(err, &e) && e.Response != nil {
		switch e.Response.StatusCode {
		case http.StatusUnauthorized:
			return "The token was refused (GitHub answered 401): it is wrong, expired or revoked. " + err.Error()
		case http.StatusForbidden:
			return "A permission was refused (GitHub answered 403): the token may not " + what + ". " + err.Error()
		}
	}
	return err.Error()
}

func newLabelResource() resource.Resource { return &labelResource{} }

var _ resource.ResourceWithImportState = (*labelResource)(nil)

// ImportState takes a label by its id, <repository>/<name>, split at the first "/" since a
// repository's name holds none; Read then fills in the label as GitHub has it.
func (r *labelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repository, name, ok := strings.Cut(req.ID, "/")
	if !ok || repository == "" || name == "" {
		resp.Diagnostics.AddError("Importing label", "The id "+strconv.Quote(req.ID)+" is not a label's: give it as <repository>/<name>, for example tackler/bug.")
		return
	}
	l, problem := r.lookup(ctx, repository, name)
	if problem != "" {
		resp.Diagnostics.AddError("Importing label", problem)
		return
	}
	if l == nil {
		resp.Diagnostics.AddError("Importing label", "The label "+name+" doesn't exist in "+r.c.owner+"/"+repository+": there is nothing to import.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repository"), repository)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
}

func (*labelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_label"
}

func (*labelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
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
			"name":        schema.StringAttribute{Required: true},
			"color":       schema.StringAttribute{Required: true},
			"description": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
		},
	}
}

func (r *labelResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

func (r *labelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m labelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, _, err := r.c.gh.Issues.CreateLabel(ctx, r.c.owner, m.Repository.ValueString(), github.CreateIssueLabelRequest{
		Name:        m.Name.ValueString(),
		Color:       github.Ptr(m.Color.ValueString()),
		Description: github.Ptr(m.Description.ValueString()),
	})
	if err != nil {
		resp.Diagnostics.AddError("Creating label", describe("create the label "+m.Name.ValueString()+" in "+r.c.owner+"/"+m.Repository.ValueString(), err))
		return
	}
	m.ID = labelID(m)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *labelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m labelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	l, problem := r.lookup(ctx, m.Repository.ValueString(), m.Name.ValueString())
	if problem != "" {
		resp.Diagnostics.AddError("Reading label", problem)
		return
	}
	if l == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.Name = types.StringValue(l.GetName())
	m.Color = types.StringValue(l.GetColor())
	m.Description = types.StringValue(l.GetDescription())
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// lookup gets the label name in repository: nil when it doesn't exist, and a problem when
// GitHub can't say. A label not found counts as gone only if its repository answers, so a
// repository the token can't see never empties the state.
func (r *labelResource) lookup(ctx context.Context, repository, name string) (*github.Label, string) {
	l, res, err := r.c.gh.Issues.GetLabel(ctx, r.c.owner, repository, name)
	if res != nil && res.StatusCode == http.StatusNotFound {
		_, repoRes, repoErr := r.c.gh.Repositories.Get(ctx, r.c.owner, repository)
		if repoRes != nil && repoRes.StatusCode == http.StatusNotFound {
			return nil, "The repository " + r.c.owner + "/" + repository + " can't be seen: it doesn't exist, was renamed, or the token can't reach it."
		}
		if repoErr != nil {
			return nil, describe("read the repository "+r.c.owner+"/"+repository, repoErr)
		}
		return nil, ""
	}
	if err != nil {
		return nil, describe("read the label "+name+" in "+r.c.owner+"/"+repository, err)
	}
	return l, ""
}

// ModifyPlan makes a planned rename change the id with the name, since the id names the label.
func (*labelResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state labelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || plan.Name.Equal(state.Name) {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("id"), types.StringUnknown())...)
}

func (r *labelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state labelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var edit github.UpdateIssueLabelRequest
	if !plan.Name.Equal(state.Name) {
		edit.NewName = github.Ptr(plan.Name.ValueString())
	}
	if !plan.Color.Equal(state.Color) {
		edit.Color = github.Ptr(plan.Color.ValueString())
	}
	if !plan.Description.Equal(state.Description) {
		edit.Description = github.Ptr(plan.Description.ValueString())
	}
	_, _, err := r.c.gh.Issues.UpdateLabel(ctx, r.c.owner, state.Repository.ValueString(), state.Name.ValueString(), edit)
	if err != nil {
		resp.Diagnostics.AddError("Updating label", describe("update the label "+state.Name.ValueString()+" in "+r.c.owner+"/"+state.Repository.ValueString(), err))
		return
	}
	plan.ID = labelID(plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *labelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m labelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	res, err := r.c.gh.Issues.DeleteLabel(ctx, r.c.owner, m.Repository.ValueString(), m.Name.ValueString())
	if err != nil && (res == nil || res.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Deleting label", describe("delete the label "+m.Name.ValueString()+" in "+r.c.owner+"/"+m.Repository.ValueString(), err))
	}
}
