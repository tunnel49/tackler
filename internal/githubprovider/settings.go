package githubprovider

import (
	"context"
	"net/http"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// settingsResource is github_repository_settings: settings of one of the owner's existing
// repositories. It never creates or deletes a repository.
type settingsResource struct{ c *client }

type settingsModel struct {
	ID                  types.String `tfsdk:"id"`
	Repository          types.String `tfsdk:"repository"`
	DeleteBranchOnMerge types.Bool   `tfsdk:"delete_branch_on_merge"`
}

func newSettingsResource() resource.Resource { return &settingsResource{} }

var _ resource.ResourceWithImportState = (*settingsResource)(nil)

// ImportState takes a repository's settings by its name, the resource's id; Read then fills
// them in as GitHub has them.
func (*settingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repository"), req.ID)...)
}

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

// Create sets the settings on the existing repository (set).
func (r *settingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.Append(r.set(ctx, req.Plan, &resp.State)...)
}

// set writes the planned settings to the repository and records them in state: one PATCH
// holding only them, which GitHub answers 404 for a repository that doesn't exist, so no
// repository is ever made.
func (r *settingsResource) set(ctx context.Context, plan tfsdk.Plan, state *tfsdk.State) diag.Diagnostics {
	var m settingsModel
	diags := plan.Get(ctx, &m)
	if diags.HasError() {
		return diags
	}
	repo := m.Repository.ValueString()
	_, _, err := r.c.gh.Repositories.Edit(ctx, r.c.owner, repo, &github.Repository{
		DeleteBranchOnMerge: github.Ptr(m.DeleteBranchOnMerge.ValueBool()),
	})
	if err != nil {
		diags.AddError("Setting repository settings", describe("change the settings of "+r.c.owner+"/"+repo, err))
		return diags
	}
	m.ID = m.Repository
	return append(diags, state.Set(ctx, &m)...)
}

// Read takes the settings from the repository as GitHub has it.
func (r *settingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m settingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repo := m.Repository.ValueString()
	got, res, err := r.c.gh.Repositories.Get(ctx, r.c.owner, repo)
	if res != nil && res.StatusCode == http.StatusNotFound {
		resp.Diagnostics.AddError("Reading repository settings",
			"The repository "+r.c.owner+"/"+repo+" can't be seen: it doesn't exist, was renamed, or the token can't reach it. "+err.Error())
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading repository settings", describe("read the repository "+r.c.owner+"/"+repo, err))
		return
	}
	// GitHub shows merge settings only to a token with the contents permissions, which
	// Tackler's Apps don't hold: a setting left out keeps the value the state records. Only an
	// import records none, and it fails rather than keep a value nobody read.
	switch {
	case got.DeleteBranchOnMerge != nil:
		m.DeleteBranchOnMerge = types.BoolValue(*got.DeleteBranchOnMerge)
	case m.DeleteBranchOnMerge.IsNull():
		resp.Diagnostics.AddError("Importing repository settings",
			"GitHub doesn't show delete_branch_on_merge of "+r.c.owner+"/"+repo+" to this token (it shows merge settings only to a token with the contents permissions), so it can't be imported. The resource creates nothing: declare it without an import and Apply sets it.")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Update sets the changed settings back as configured, with the same one PATCH as Create:
// delete_branch_on_merge is the only setting, and a change of repository replaces the resource.
func (r *settingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.Append(r.set(ctx, req.Plan, &resp.State)...)
}

// Delete writes nothing: the repository keeps its settings, and only the state forgets them
// (design.md of repo-delete-merged-branches, Decision 2).
func (*settingsResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}
