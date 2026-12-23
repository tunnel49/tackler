package githubprovider

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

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

// projectViewResource is github_project_view: one view of an existing GitHub Project of the
// owner organization. GitHub makes a view with its grouping only through REST, and reads,
// changes and deletes one only through GraphQL (design.md of project-views, Decision 1).
type projectViewResource struct{ c *client }

type projectViewModel struct {
	ID              types.String `tfsdk:"id"`
	Project         types.Int64  `tfsdk:"project"`
	Name            types.String `tfsdk:"name"`
	Layout          types.String `tfsdk:"layout"`
	Filter          types.String `tfsdk:"filter"`
	GroupBy         types.String `tfsdk:"group_by"`
	VerticalGroupBy types.String `tfsdk:"vertical_group_by"`
}

func newProjectViewResource() resource.Resource { return &projectViewResource{} }

var (
	_ resource.ResourceWithValidateConfig = (*projectViewResource)(nil)
	_ resource.ResourceWithImportState    = (*projectViewResource)(nil)
)

func (*projectViewResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_view"
}

func (*projectViewResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	// GitHub has no call that changes a view's grouping, so a new one makes the view again.
	replaces := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			// id is <project number>/<view number>, as the import id, so an import can be described
			// without asking GitHub (design.md of project-ids-from-numbers, Decision 1).
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"project": schema.Int64Attribute{
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"name":              schema.StringAttribute{Required: true},
			"layout":            schema.StringAttribute{Required: true, PlanModifiers: replaces},
			"filter":            schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
			"group_by":          schema.StringAttribute{Optional: true, PlanModifiers: replaces},
			"vertical_group_by": schema.StringAttribute{Optional: true, PlanModifiers: replaces},
		},
	}
}

func (r *projectViewResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

// ValidateConfig requires vertical_group_by, the field a board's columns come from, for a board
// and refuses it for any other layout.
func (*projectViewResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m projectViewModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() || m.Layout.IsUnknown() || m.VerticalGroupBy.IsUnknown() {
		return
	}
	if isBoard, hasColumns := m.Layout.ValueString() == "board", !m.VerticalGroupBy.IsNull(); isBoard != hasColumns {
		resp.Diagnostics.AddAttributeError(path.Root("vertical_group_by"), "Columns belong to a board",
			"vertical_group_by names the field a board's columns come from: a view with the layout board needs it, and no other layout takes it.")
	}
}

// viewID is a view's identity in the state, and its import id: the project's number and the
// view's, which stays when the view is renamed.
func viewID(project, number int64) string { return fmt.Sprintf("%d/%d", project, number) }

// projectView is one view as GraphQL answers it.
type projectView struct {
	ID              string     `json:"id"`
	Number          int64      `json:"number"`
	Name            string     `json:"name"`
	Layout          string     `json:"layout"`
	Filter          string     `json:"filter"`
	GroupBy         namedNodes `json:"groupByFields"`
	VerticalGroupBy namedNodes `json:"verticalGroupByFields"`
}

// namedNodes are the fields of a GraphQL connection that GraphQL can name.
type namedNodes struct {
	Nodes []struct {
		Name string `json:"name"`
	} `json:"nodes"`
}

// projectViews are a project's views, and the fields of the project that GraphQL can name.
type projectViews struct {
	Views struct {
		Nodes []projectView `json:"nodes"`
	} `json:"views"`
	Fields namedNodes `json:"fields"`
}

// view is the project's view with the state's id, or false when it is gone.
func (p projectViews) view(project int64, id types.String) (projectView, bool) {
	for _, v := range p.Views.Nodes {
		if viewID(project, v.Number) == id.ValueString() {
			return v, true
		}
	}
	return projectView{}, false
}

// readProjectViews asks for up to 100 views and 100 fields, GitHub's largest page.
const readProjectViews = `query ProjectViews($owner: String!, $number: Int!) {
  organization(login: $owner) { projectV2(number: $number) {
    views(first: 100) { nodes { id number name layout filter
      groupByFields(first: 5) { nodes { ... on ProjectV2FieldCommon { name } } }
      verticalGroupByFields(first: 5) { nodes { ... on ProjectV2FieldCommon { name } } } } }
    fields(first: 100) { nodes { ... on ProjectV2FieldCommon { name } } } } }
}`

// views are the views of the owner's project number, or a problem when the project can't be
// seen or GitHub can't give them.
func (r *projectViewResource) views(ctx context.Context, number int64) (projectViews, string) {
	var data struct {
		Organization struct {
			ProjectV2 projectViews `json:"projectV2"`
		} `json:"organization"`
	}
	problem := r.c.graphQL(ctx, "read the views of the "+r.c.project(number), readProjectViews, map[string]any{"owner": r.c.owner, "number": number}, &data)
	return data.Organization.ProjectV2, problem
}

// newView is what GitHub's REST API takes to make a view. go-github's own request leaves out
// the grouping.
type newView struct {
	Name            string  `json:"name"`
	Layout          string  `json:"layout"`
	Filter          string  `json:"filter,omitempty"`
	GroupBy         []int64 `json:"group_by,omitempty"`
	VerticalGroupBy []int64 `json:"vertical_group_by,omitempty"`
}

// fieldIDs is the ID of the field called name among fields, as the list GitHub takes: none for
// no name, and a problem when no field has it.
func (r *projectViewResource) fieldIDs(fields []*github.ProjectV2Field, name types.String, number int64) ([]int64, string) {
	if name.IsNull() {
		return nil, ""
	}
	var has []string
	for _, f := range fields {
		if f.GetName() == name.ValueString() {
			return []int64{f.GetID()}, ""
		}
		has = append(has, f.GetName())
	}
	return nil, "The " + r.c.project(number) + " has no field " + name.ValueString() + " to group a view by. Its fields are: " + strings.Join(has, ", ") + "."
}

// make makes the view m and returns its id, unless the project already has a view of that
// name: GitHub may take a second one (design.md of project-views, Decision 5).
func (r *projectViewResource) make(ctx context.Context, m projectViewModel) (string, string) {
	number, name := m.Project.ValueInt64(), m.Name.ValueString()
	have, problem := r.views(ctx, number)
	if problem != "" {
		return "", problem
	}
	for _, v := range have.Views.Nodes {
		if v.Name == name {
			return "", fmt.Sprintf("The %s already has a view %s, so none was made. Import it, by the id %s, or give this one another name.", r.c.project(number), name, viewID(number, v.Number))
		}
	}
	fields, problem := r.c.projectFields(ctx, number)
	if problem != "" {
		return "", problem
	}
	view := newView{Name: name, Layout: m.Layout.ValueString(), Filter: m.Filter.ValueString()}
	if view.GroupBy, problem = r.fieldIDs(fields, m.GroupBy, number); problem != "" {
		return "", problem
	}
	if view.VerticalGroupBy, problem = r.fieldIDs(fields, m.VerticalGroupBy, number); problem != "" {
		return "", problem
	}
	req, err := r.c.gh.NewRequest(ctx, http.MethodPost, fmt.Sprintf("orgs/%s/projectsV2/%d/views", r.c.owner, number), view)
	if err != nil {
		return "", err.Error()
	}
	var made github.ProjectV2View
	if _, err := r.c.gh.Do(req, &made); err != nil {
		return "", describe("make the view "+name+" in the "+r.c.project(number), err)
	}
	return viewID(number, int64(made.Number)), ""
}

// Create makes the view as configured.
func (r *projectViewResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m projectViewModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, problem := r.make(ctx, m)
	if problem != "" {
		resp.Diagnostics.AddError("Creating project view", problem)
		return
	}
	m.ID = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// name is the first field's name; "" when the connection has none GraphQL can name.
func (n namedNodes) name() string {
	for _, f := range n.Nodes {
		if f.Name != "" {
			return f.Name
		}
	}
	return ""
}

// grouping is the field a view is grouped by as the state records it: the one GitHub shows. When
// it shows none, a recorded field that GraphQL names among the project's is gone, and one it
// can't name, as the issue Type field, stays as recorded (design.md of project-views,
// Decision 4).
func (p projectViews) grouping(shown namedNodes, recorded types.String) types.String {
	if name := shown.name(); name != "" {
		return types.StringValue(name)
	}
	for _, f := range p.Fields.Nodes {
		if f.Name == recorded.ValueString() {
			return types.StringNull()
		}
	}
	return recorded
}

// Read takes the view, found by its number, as GitHub shows it. A project that can't be seen
// fails the read rather than take its views out of the state.
func (r *projectViewResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m projectViewModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	have, problem := r.views(ctx, m.Project.ValueInt64())
	if problem != "" {
		resp.Diagnostics.AddError("Reading project view", problem)
		return
	}
	v, ok := have.view(m.Project.ValueInt64(), m.ID)
	if !ok {
		resp.State.RemoveResource(ctx)
		return
	}
	m.Name = types.StringValue(v.Name)
	// GraphQL's layouts are REST's in capitals, as TABLE_LAYOUT.
	m.Layout = types.StringValue(strings.ToLower(strings.TrimSuffix(v.Layout, "_LAYOUT")))
	m.Filter = types.StringValue(v.Filter)
	m.GroupBy = have.grouping(v.GroupBy, m.GroupBy)
	if m.Layout.ValueString() == "board" {
		m.VerticalGroupBy = have.grouping(v.VerticalGroupBy, m.VerticalGroupBy)
	} else {
		m.VerticalGroupBy = types.StringNull()
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// updateProjectV2View is the GraphQL mutation that changes the settings its input holds.
const updateProjectV2View = `mutation UpdateProjectV2View($input: UpdateProjectV2ViewInput!) {
  updateProjectV2View(input: $input) { projectV2View { id } }
}`

// deleteProjectV2View is the GraphQL mutation that deletes one view.
const deleteProjectV2View = `mutation DeleteProjectV2View($input: DeleteProjectV2ViewInput!) {
  deleteProjectV2View(input: $input) { projectV2View { id } }
}`

// Update writes the name and the filter, whichever changed; any other change replaces the view.
func (r *projectViewResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state projectViewModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	number, name := state.Project.ValueInt64(), state.Name.ValueString()
	have, problem := r.views(ctx, number)
	v, ok := have.view(number, state.ID)
	if problem == "" && !ok {
		problem = "The view " + name + " of the " + r.c.project(number) + " is gone, so nothing was written. Plan again to make it anew."
	}
	if problem != "" {
		resp.Diagnostics.AddError("Updating project view", problem)
		return
	}
	input := map[string]any{"viewId": v.ID}
	if !plan.Name.Equal(state.Name) {
		input["name"] = plan.Name.ValueString()
	}
	if !plan.Filter.Equal(state.Filter) {
		input["filter"] = plan.Filter.ValueString()
	}
	what := "update the view " + name + " of the " + r.c.project(number)
	if problem := r.c.graphQL(ctx, what, updateProjectV2View, map[string]any{"input": input}, nil); problem != "" {
		resp.Diagnostics.AddError("Updating project view", problem)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete deletes the view, unless it is already gone: a view holds no items, only how they are
// shown (design.md of project-views, Decision 3).
func (r *projectViewResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m projectViewModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	number := m.Project.ValueInt64()
	have, problem := r.views(ctx, number)
	if v, ok := have.view(number, m.ID); ok {
		what := "delete the view " + m.Name.ValueString() + " of the " + r.c.project(number)
		problem = r.c.graphQL(ctx, what, deleteProjectV2View, map[string]any{"input": map[string]any{"viewId": v.ID}}, nil)
	}
	if problem != "" {
		resp.Diagnostics.AddError("Deleting project view", problem)
	}
}

// ImportState takes a view by <project number>/<view number>, as in its address on GitHub; Read
// then fills it in as GitHub shows it.
func (r *projectViewResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	projectID, viewNumber, _ := strings.Cut(req.ID, "/")
	project, noProject := importedProject(projectID)
	number, err := strconv.ParseInt(viewNumber, 10, 64)
	if noProject != "" || err != nil {
		resp.Diagnostics.AddError("Importing project view", "The import id "+strconv.Quote(req.ID)+" is not a view's: give the project's number and the view's number, for example 2/1.")
		return
	}
	have, problem := r.views(ctx, project)
	if problem != "" {
		resp.Diagnostics.AddError("Importing project view", problem)
		return
	}
	id := types.StringValue(viewID(project, number))
	if _, ok := have.view(project, id); ok {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project"), project)...)
		return
	}
	resp.Diagnostics.AddError("Importing project view", fmt.Sprintf("The %s has no view %d: there is nothing to import.", r.c.project(project), number))
}
