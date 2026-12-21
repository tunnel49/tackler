package githubprovider

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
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

var _ resource.ResourceWithImportState = (*repositoryResource)(nil)

// ImportState takes a repository by its name, the resource's id; Read then fills in its name
// and visibility as GitHub has them, and fails for a repository that can't be seen.
func (*repositoryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (*repositoryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository"
}

func (*repositoryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{idIsName{}}},
			"name":       schema.StringAttribute{Required: true},
			"visibility": schema.StringAttribute{Required: true},
			// template is used only at creation; a change of it later writes nothing.
			"template": schema.StringAttribute{Optional: true},
		},
	}
}

// idIsName plans the id as the configured name: a repository's id is its name, also after a
// rename.
type idIsName struct{}

func (idIsName) Description(context.Context) string               { return "The id is the repository's name." }
func (m idIsName) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (idIsName) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	var name types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("name"), &name)...)
	if !name.IsUnknown() {
		resp.PlanValue = name
	}
}

func (r *repositoryResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

// Create makes the repository in the owner: generated from its template, or else with a README
// so it has a default branch.
func (r *repositoryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m repositoryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	name, vis := m.Name.ValueString(), m.Visibility.ValueString()
	full := r.c.owner + "/" + name
	if template := m.Template.ValueString(); template != "" {
		_, res, err := r.c.gh.Repositories.CreateFromTemplate(ctx, r.c.owner, template, github.TemplateRepoRequest{
			Name:    name,
			Owner:   github.Ptr(r.c.owner),
			Private: github.Ptr(vis == "private"),
		})
		if res != nil && res.StatusCode == http.StatusNotFound {
			resp.Diagnostics.AddError("Creating repository",
				"The template "+r.c.owner+"/"+template+" doesn't exist, can't be seen, or isn't a template repository, so "+full+" can't be generated from it. "+err.Error())
			return
		}
		if err != nil {
			resp.Diagnostics.AddError("Creating repository", created(full, err))
			return
		}
	} else {
		_, _, err := r.c.gh.Repositories.Create(ctx, r.c.owner, github.CreateRepositoryRequest{
			Name:       name,
			Visibility: github.Ptr(vis),
			AutoInit:   github.Ptr(true),
		})
		if err != nil {
			resp.Diagnostics.AddError("Creating repository", created(full, err))
			return
		}
	}
	m.ID = m.Name
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// created is the message for a failed creation of full: a name already taken says to import
// the repository instead, since Tackler never takes over a repository it didn't create or import.
func created(full string, err error) string {
	msg := describe("create the repository "+full, err)
	if strings.Contains(err.Error(), "already exists") {
		_, name, _ := strings.Cut(full, "/")
		msg = full + " already exists: import it instead (an import block with the id " + strconv.Quote(name) + "). " + msg
	}
	return msg
}

// Read takes the repository's name and visibility as GitHub has them; template stays as
// recorded, since it matters only at creation.
func (r *repositoryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m repositoryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	full := r.c.owner + "/" + m.ID.ValueString()
	got, res, err := r.c.gh.Repositories.Get(ctx, r.c.owner, m.ID.ValueString())
	if res != nil && res.StatusCode == http.StatusNotFound {
		// Never taken as gone: a hidden or renamed repository answers the same, and Tackler never
		// re-creates a repository (design.md of github-provider-repository, Decision 1).
		resp.Diagnostics.AddError("Reading repository",
			"The repository "+full+" can't be seen: it was deleted, renamed outside Tackler, or the token can't reach it. "+err.Error())
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading repository", describe("read the repository "+full, err))
		return
	}
	m.Name = types.StringValue(got.GetName())
	m.Visibility = types.StringValue(got.GetVisibility())
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Update writes the planned name (a rename in place) and visibility that differ from the
// recorded ones, in one PATCH holding only them; a change of template alone writes nothing.
func (r *repositoryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state repositoryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	full := r.c.owner + "/" + state.ID.ValueString()
	edit, changed := &github.Repository{}, false
	if !plan.Visibility.Equal(state.Visibility) {
		edit.Visibility, changed = github.Ptr(plan.Visibility.ValueString()), true
	}
	if !plan.Name.Equal(state.Name) {
		edit.Name, changed = github.Ptr(plan.Name.ValueString()), true
	}
	if changed {
		if _, _, err := r.c.gh.Repositories.Edit(ctx, r.c.owner, state.ID.ValueString(), edit); err != nil {
			resp.Diagnostics.AddError("Changing repository", describe("change the repository "+full, err))
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (*repositoryResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}
