package githubprovider

import (
	"context"
	"strings"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// projectFieldResource is github_project_field: one single-select field of an existing GitHub
// Project of the owner organization, named by the project's number. It makes the field, or takes
// over the one of that name, and never deletes it (spec github-provider).
type projectFieldResource struct{ c *client }

type projectFieldModel struct {
	ID      types.String        `tfsdk:"id"`
	Project types.Int64         `tfsdk:"project"`
	Name    types.String        `tfsdk:"name"`
	Options []statusOptionModel `tfsdk:"options"`
}

func newProjectFieldResource() resource.Resource { return &projectFieldResource{} }

func (*projectFieldResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_field"
}

func (*projectFieldResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			// id is the field's node ID, which GraphQL's updateProjectV2Field takes.
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"project": schema.Int64Attribute{
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{Required: true},
			"options": schema.ListNestedAttribute{
				Required: true,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"name":        schema.StringAttribute{Required: true},
					"color":       schema.StringAttribute{Required: true},
					"description": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
				}},
			},
		},
	}
}

func (r *projectFieldResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

// createProjectV2Field is the GraphQL mutation that makes a field.
const createProjectV2Field = `mutation CreateProjectV2Field($input: CreateProjectV2FieldInput!) {
  createProjectV2Field(input: $input) { projectV2Field { ... on ProjectV2SingleSelectField { id } } }
}`

// create makes the field in the project, or takes over the single-select field of that name.
func (r *projectFieldResource) create(ctx context.Context, m *projectFieldModel) string {
	number := m.Project.ValueInt64()
	p, problem := r.c.getProject(ctx, number)
	if problem != "" {
		return problem
	}
	fields, problem := r.c.projectFields(ctx, number)
	if problem != "" {
		return problem
	}
	for _, f := range fields {
		if f.GetName() != m.Name.ValueString() {
			continue
		}
		if f.GetDataType() != "single_select" {
			return "The field " + f.GetName() + " of the " + r.c.project(number) + " isn't a single-select field, so it can't be taken over."
		}
		m.ID = types.StringValue(f.GetNodeID())
		return r.write(ctx, number, f, nil, m.Name.ValueString(), m.Options)
	}
	input := map[string]any{
		"projectId": p.GetNodeID(), "dataType": "SINGLE_SELECT", "name": m.Name.ValueString(),
		"singleSelectOptions": newOptionsInput(m.Options),
	}
	var data struct {
		CreateProjectV2Field struct {
			ProjectV2Field struct {
				ID string `json:"id"`
			} `json:"projectV2Field"`
		} `json:"createProjectV2Field"`
	}
	problem = r.c.graphQL(ctx, "make the field "+m.Name.ValueString()+" of the "+r.c.project(number), createProjectV2Field, map[string]any{"input": input}, &data)
	if problem != "" {
		return problem
	}
	m.ID = types.StringValue(data.CreateProjectV2Field.ProjectV2Field.ID)
	return ""
}

// write sets the name and options of the field f to the planned ones.
func (r *projectFieldResource) write(ctx context.Context, number int64, f *github.ProjectV2Field, known []statusOptionModel, name string, want []statusOptionModel) string {
	input, problem := r.c.optionsInput(number, f, known, want)
	if problem != "" {
		return problem
	}
	input["name"] = name
	return r.c.graphQL(ctx, "update the field "+f.GetName()+" of the "+r.c.project(number), updateProjectV2Field, map[string]any{"input": input}, nil)
}

// find is the field with node ID id of the project, or nil when it has none.
func (r *projectFieldResource) find(ctx context.Context, number int64, id string) (*github.ProjectV2Field, string) {
	fields, problem := r.c.projectFields(ctx, number)
	if problem != "" {
		return nil, problem
	}
	for _, f := range fields {
		if f.GetNodeID() == id && f.GetDataType() == "single_select" {
			return f, ""
		}
	}
	return nil, ""
}

func (r *projectFieldResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m projectFieldModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if problem := r.create(ctx, &m); problem != "" {
		resp.Diagnostics.AddError("Setting project field", problem)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Read takes the field as GitHub has it, colours in lower case. A field deleted on GitHub leaves
// the state, so it is made again; a project that can't be seen fails the read.
func (r *projectFieldResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m projectFieldModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f, problem := r.find(ctx, m.Project.ValueInt64(), m.ID.ValueString())
	if problem != "" {
		resp.Diagnostics.AddError("Reading project field", problem)
		return
	}
	if f == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.Name = types.StringValue(f.GetName())
	m.Options = make([]statusOptionModel, len(f.Options))
	for i, o := range f.Options {
		m.Options[i] = statusOptionModel{
			Name:        types.StringValue(o.GetName().GetRaw()),
			Color:       types.StringValue(strings.ToLower(o.GetColor())),
			Description: types.StringValue(o.GetDescription().GetRaw()),
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Update writes the changed name and options; a new project replaces the resource.
func (r *projectFieldResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state projectFieldModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	number := state.Project.ValueInt64()
	f, problem := r.find(ctx, number, state.ID.ValueString())
	if problem == "" && f == nil {
		problem = "The field " + state.Name.ValueString() + " of the " + r.c.project(number) + " can't be found: it was deleted since the plan."
	}
	if problem == "" {
		problem = r.write(ctx, number, f, state.Options, plan.Name.ValueString(), plan.Options)
	}
	if problem != "" {
		resp.Diagnostics.AddError("Updating project field", problem)
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete writes nothing: deleting the field would clear its value on every item, so it stays and
// only the state forgets it.
func (*projectFieldResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}
