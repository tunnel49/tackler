package githubprovider

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// projectRepositoryResource is github_project_repository: one repository of the owner
// organization linked to one of its existing GitHub Projects, which lists the project in the
// repository's Projects tab. It puts no issue on the project.
type projectRepositoryResource struct{ c *client }

type projectRepositoryModel struct {
	ID         types.String `tfsdk:"id"`
	Project    types.Int64  `tfsdk:"project"`
	Repository types.String `tfsdk:"repository"`
}

func newProjectRepositoryResource() resource.Resource { return &projectRepositoryResource{} }

var _ resource.ResourceWithImportState = (*projectRepositoryResource)(nil)

func (*projectRepositoryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_repository"
}

func (*projectRepositoryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			// id is the repository's node ID, by which the link is found and changed
			// (design.md of project-repositories, Decision 3).
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"project": schema.Int64Attribute{
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"repository": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *projectRepositoryResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

// repositoryID is the node ID of the owner's repository name, or a problem when it can't be seen
// or GitHub can't give it.
func (r *projectRepositoryResource) repositoryID(ctx context.Context, name string) (string, string) {
	full := r.c.owner + "/" + name
	repo, res, err := r.c.gh.Repositories.Get(ctx, r.c.owner, name)
	if res != nil && res.StatusCode == http.StatusNotFound {
		return "", "The repository " + full + " can't be seen: it doesn't exist, or the token can't reach it. " + err.Error()
	}
	if err != nil {
		return "", describe("read the repository "+full, err)
	}
	return repo.GetNodeID(), ""
}

// readProjectRepositories asks for a page of the repositories linked to a project, 100 at a
// time, GitHub's largest page.
const readProjectRepositories = `query ProjectRepositories($owner: String!, $number: Int!, $after: String) {
  organization(login: $owner) { projectV2(number: $number) { id
    repositories(first: 100, after: $after) { nodes { id } pageInfo { hasNextPage endCursor } } } }
}`

// linked is the node ID of the owner's project number, and whether the repository with node ID
// repository is linked to it; a problem when the project can't be seen or GitHub can't say.
func (r *projectRepositoryResource) linked(ctx context.Context, number int64, repository string) (string, bool, string) {
	variables := map[string]any{"owner": r.c.owner, "number": number}
	for {
		var data struct {
			Organization struct {
				ProjectV2 struct {
					ID           string `json:"id"`
					Repositories struct {
						Nodes []struct {
							ID string `json:"id"`
						} `json:"nodes"`
						PageInfo struct {
							HasNextPage bool   `json:"hasNextPage"`
							EndCursor   string `json:"endCursor"`
						} `json:"pageInfo"`
					} `json:"repositories"`
				} `json:"projectV2"`
			} `json:"organization"`
		}
		if problem := r.c.graphQL(ctx, "read the repositories linked to the "+r.c.project(number), readProjectRepositories, variables, &data); problem != "" {
			return "", false, problem
		}
		project := data.Organization.ProjectV2
		for _, have := range project.Repositories.Nodes {
			if have.ID == repository {
				return project.ID, true, ""
			}
		}
		if !project.Repositories.PageInfo.HasNextPage {
			return project.ID, false, ""
		}
		variables["after"] = project.Repositories.PageInfo.EndCursor
	}
}

// linkProjectV2ToRepository is the GraphQL mutation that links one repository to a project.
const linkProjectV2ToRepository = `mutation LinkProjectV2ToRepository($input: LinkProjectV2ToRepositoryInput!) {
  linkProjectV2ToRepository(input: $input) { repository { id } }
}`

// link links the repository m names to its project, unless it already is, and returns the
// repository's node ID.
func (r *projectRepositoryResource) link(ctx context.Context, m projectRepositoryModel) (string, string) {
	number, name := m.Project.ValueInt64(), m.Repository.ValueString()
	id, problem := r.repositoryID(ctx, name)
	if problem != "" {
		return "", problem
	}
	project, linked, problem := r.linked(ctx, number, id)
	if problem != "" || linked {
		return id, problem
	}
	what := "link the repository " + r.c.owner + "/" + name + " to the " + r.c.project(number)
	return id, r.c.graphQL(ctx, what, linkProjectV2ToRepository, map[string]any{"input": map[string]any{"projectId": project, "repositoryId": id}}, nil)
}

// Create links the repository; one already linked is taken as it is (design.md of
// project-repositories, Decision 2).
func (r *projectRepositoryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m projectRepositoryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, problem := r.link(ctx, m)
	if problem != "" {
		resp.Diagnostics.AddError("Linking repository to project", problem)
		return
	}
	m.ID = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// recorded is linked for the link m in the state. GitHub leaves a repository the token can't see
// out of a project's list, so a link counts as gone only if its repository can be seen
// (design.md of project-repositories, Decision 4).
func (r *projectRepositoryResource) recorded(ctx context.Context, m projectRepositoryModel) (string, bool, string) {
	project, linked, problem := r.linked(ctx, m.Project.ValueInt64(), m.ID.ValueString())
	if problem == "" && !linked {
		_, problem = r.repositoryID(ctx, m.Repository.ValueString())
	}
	return project, linked, problem
}

// Read keeps the link while GitHub shows it.
func (r *projectRepositoryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m projectRepositoryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, linked, problem := r.recorded(ctx, m)
	if problem != "" {
		resp.Diagnostics.AddError("Reading repository linked to project", problem)
		return
	}
	if !linked {
		resp.State.RemoveResource(ctx)
	}
}

// Update is never called: any change replaces the link.
func (*projectRepositoryResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

// unlinkProjectV2FromRepository is the GraphQL mutation that unlinks one repository from a
// project.
const unlinkProjectV2FromRepository = `mutation UnlinkProjectV2FromRepository($input: UnlinkProjectV2FromRepositoryInput!) {
  unlinkProjectV2FromRepository(input: $input) { repository { id } }
}`

// Delete unlinks the repository, unless it already is: the project keeps its items.
func (r *projectRepositoryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m projectRepositoryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	project, linked, problem := r.recorded(ctx, m)
	if linked {
		what := "unlink the repository " + r.c.owner + "/" + m.Repository.ValueString() + " from the " + r.c.project(m.Project.ValueInt64())
		problem = r.c.graphQL(ctx, what, unlinkProjectV2FromRepository, map[string]any{"input": map[string]any{"projectId": project, "repositoryId": m.ID.ValueString()}}, nil)
	}
	if problem != "" {
		resp.Diagnostics.AddError("Unlinking repository from project", problem)
	}
}

// ImportState takes a link by <project number>/<repository>.
func (r *projectRepositoryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	projectID, name, _ := strings.Cut(req.ID, "/")
	number, noProject := importedProject(projectID)
	if noProject != "" || name == "" || strings.Contains(name, "/") {
		resp.Diagnostics.AddError("Importing repository linked to project", "The import id "+strconv.Quote(req.ID)+" is not a link's: give the project's number and the repository's name, for example 2/tackler.")
		return
	}
	linked := false
	id, problem := r.repositoryID(ctx, name)
	if problem == "" {
		_, linked, problem = r.linked(ctx, number, id)
	}
	if problem == "" && !linked {
		problem = "The repository " + r.c.owner + "/" + name + " is not linked to the " + r.c.project(number) + ": there is nothing to import."
	}
	if problem != "" {
		resp.Diagnostics.AddError("Importing repository linked to project", problem)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &projectRepositoryModel{
		ID: types.StringValue(id), Project: types.Int64Value(number), Repository: types.StringValue(name),
	})...)
}
