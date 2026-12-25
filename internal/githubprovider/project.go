package githubprovider

import (
	"context"
	"net/http"
	"strconv"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// projectResource is github_project: the title and short description of an existing GitHub
// Project of the owner organization, named by its number. It never creates or deletes a
// project (design.md of github-project, Decision 2).
type projectResource struct{ c *client }

type projectModel struct {
	ID               types.String `tfsdk:"id"`
	Number           types.Int64  `tfsdk:"number"`
	Title            types.String `tfsdk:"title"`
	ShortDescription types.String `tfsdk:"short_description"`
}

func newProjectResource() resource.Resource { return &projectResource{} }

var _ resource.ResourceWithImportState = (*projectResource)(nil)

func (*projectResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project"
}

func (*projectResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			// id is the project's node ID, which GraphQL's updateProjectV2 takes.
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"number": schema.Int64Attribute{
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"title":             schema.StringAttribute{Required: true},
			"short_description": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
		},
	}
}

func (r *projectResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

// project names the owner's project number in a message.
func (c *client) project(number int64) string {
	return "project " + strconv.FormatInt(number, 10) + " of " + c.owner
}

// projectFields are the fields of the owner's project number, or a problem when the project
// doesn't exist or GitHub can't give them.
func (c *client) projectFields(ctx context.Context, number int64) ([]*github.ProjectV2Field, string) {
	opts := &github.ListProjectsOptions{ListProjectsPaginationOptions: github.ListProjectsPaginationOptions{PerPage: 100}}
	var all []*github.ProjectV2Field
	for {
		fields, res, err := c.gh.Projects.ListOrganizationProjectFields(ctx, c.owner, int(number), opts)
		if res != nil && res.StatusCode == http.StatusNotFound {
			return nil, "The " + c.project(number) + " can't be seen: it doesn't exist, or the token can't reach it. " + err.Error()
		}
		if err != nil {
			return nil, describe("read the fields of the "+c.project(number), err)
		}
		all = append(all, fields...)
		if res.After == "" {
			return all, ""
		}
		opts.After = res.After
	}
}

// get is the owner's project number, or a problem when it doesn't exist or GitHub can't give it.
func (r *projectResource) get(ctx context.Context, number int64) (*github.ProjectV2, string) {
	return r.c.getProject(ctx, number)
}

// getProject is the owner's project number, or a problem when it doesn't exist or GitHub can't
// give it.
func (c *client) getProject(ctx context.Context, number int64) (*github.ProjectV2, string) {
	p, res, err := c.gh.Projects.GetOrganizationProject(ctx, c.owner, int(number))
	name := c.project(number)
	if res != nil && res.StatusCode == http.StatusNotFound {
		return nil, "The " + name + " can't be seen: it doesn't exist, or the token can't reach it. " + err.Error()
	}
	if err != nil {
		return nil, describe("read the "+name, err)
	}
	return p, ""
}

// write sets on the project the fields of want that differ from have, in one GraphQL
// updateProjectV2, and nothing when none differs: GitHub's REST API has no call that changes a
// project's title or description (design.md of github-project, Decision 1).
func (r *projectResource) write(ctx context.Context, id string, number int64, have, want projectModel) string {
	input := map[string]any{"projectId": id}
	if !want.Title.Equal(have.Title) {
		input["title"] = want.Title.ValueString()
	}
	if !want.ShortDescription.Equal(have.ShortDescription) {
		input["shortDescription"] = want.ShortDescription.ValueString()
	}
	if len(input) == 1 {
		return ""
	}
	return r.c.graphQL(ctx, "update the "+r.c.project(number), updateProjectV2, map[string]any{"input": input}, nil)
}

// updateProjectV2 is the GraphQL mutation that changes the fields its input holds.
const updateProjectV2 = `mutation UpdateProjectV2($input: UpdateProjectV2Input!) {
  updateProjectV2(input: $input) { projectV2 { id } }
}`

// fromGitHub is p as the resource records it.
func fromGitHub(p *github.ProjectV2) projectModel {
	return projectModel{
		ID:               types.StringValue(p.GetNodeID()),
		Number:           types.Int64Value(int64(p.GetNumber())),
		Title:            types.StringValue(p.GetTitle()),
		ShortDescription: types.StringValue(p.GetShortDescription()),
	}
}

// Create sets the configured fields that differ on the existing project.
func (r *projectResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m projectModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	p, problem := r.get(ctx, m.Number.ValueInt64())
	if problem == "" {
		problem = r.write(ctx, p.GetNodeID(), m.Number.ValueInt64(), fromGitHub(p), m)
	}
	if problem != "" {
		resp.Diagnostics.AddError("Setting project", problem)
		return
	}
	m.ID = types.StringValue(p.GetNodeID())
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Read takes the project as GitHub has it. A project that can't be seen fails the read rather
// than leave the state, since the resource never creates one.
func (r *projectResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m projectModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	p, problem := r.get(ctx, m.Number.ValueInt64())
	if problem != "" {
		resp.Diagnostics.AddError("Reading project", problem)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, fromGitHub(p))...)
}

// Update writes only the changed fields; a new number replaces the resource.
func (r *projectResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state projectModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if problem := r.write(ctx, state.ID.ValueString(), state.Number.ValueInt64(), state, plan); problem != "" {
		resp.Diagnostics.AddError("Updating project", problem)
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete writes nothing: the project stays, with its items, views and history, and only the
// state forgets it.
func (*projectResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

// importedProject is the project's number an import id gives, or a problem when it gives none.
func importedProject(id string) (int64, string) {
	number, err := strconv.ParseInt(id, 10, 64)
	if err != nil || number <= 0 {
		return 0, "The import id " + strconv.Quote(id) + " is not a project's: give the project's number, for example 2."
	}
	return number, ""
}

// ImportState takes a project by its number; Read then fills it in as GitHub has it.
func (r *projectResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	number, problem := importedProject(req.ID)
	if problem != "" {
		resp.Diagnostics.AddError("Importing project", problem)
		return
	}
	p, problem := r.get(ctx, number)
	if problem != "" {
		resp.Diagnostics.AddError("Importing project", problem)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), p.GetNodeID())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("number"), number)...)
}
