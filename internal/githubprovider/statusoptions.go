package githubprovider

import (
	"context"
	"slices"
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

// statusOptionsResource is github_project_status_options: the options of the Status field of an
// existing GitHub Project of the owner organization, named by the project's number. It never
// creates or deletes a project or a field.
type statusOptionsResource struct{ c *client }

type statusOptionsModel struct {
	ID      types.String        `tfsdk:"id"`
	Project types.Int64         `tfsdk:"project"`
	Options []statusOptionModel `tfsdk:"options"`
}

type statusOptionModel struct {
	Name        types.String `tfsdk:"name"`
	Color       types.String `tfsdk:"color"`
	Description types.String `tfsdk:"description"`
}

// id is the options' identity in the state: the project's number.
func (m statusOptionsModel) id() types.String {
	return types.StringValue(strconv.FormatInt(m.Project.ValueInt64(), 10))
}

func newStatusOptionsResource() resource.Resource { return &statusOptionsResource{} }

var _ resource.ResourceWithImportState = (*statusOptionsResource)(nil)

func (*statusOptionsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_status_options"
}

func (*statusOptionsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			// id is the project's number, as the import id, so an import can be described without
			// asking GitHub (design.md of project-ids-from-numbers, Decision 1).
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"project": schema.Int64Attribute{
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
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

func (r *statusOptionsResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

// field is the Status field of the owner's project number, or a problem when the project or the
// field doesn't exist or GitHub can't give it.
func (r *statusOptionsResource) field(ctx context.Context, number int64) (*github.ProjectV2Field, string) {
	fields, problem := r.c.projectFields(ctx, number)
	if problem != "" {
		return nil, problem
	}
	for _, f := range fields {
		if f.GetName() == "Status" && f.GetDataType() == "single_select" {
			return f, ""
		}
	}
	return nil, "The " + r.c.project(number) + " has no Status field to set options on."
}

// updateProjectV2Field is the GraphQL mutation that replaces a field's options, GitHub's only
// call that changes one (spec object-writes).
const updateProjectV2Field = `mutation UpdateProjectV2Field($input: UpdateProjectV2FieldInput!) {
  updateProjectV2Field(input: $input) { projectV2Field { ... on ProjectV2SingleSelectField { id } } }
}`

// optionNamed is the option called name, ignoring case as GitHub's status sync does, or nil.
func optionNamed(options []*github.ProjectV2FieldOption, name string) *github.ProjectV2FieldOption {
	for _, o := range options {
		if strings.EqualFold(o.GetName().GetRaw(), name) {
			return o
		}
	}
	return nil
}

// holdsOption reports whether options hold one called name, ignoring case.
func holdsOption(options []statusOptionModel, name string) bool {
	return slices.ContainsFunc(options, func(o statusOptionModel) bool { return strings.EqualFold(o.Name.ValueString(), name) })
}

// write makes want the whole list of options of the Status field f; see writeOptions.
func (r *statusOptionsResource) write(ctx context.Context, number int64, f *github.ProjectV2Field, known, want []statusOptionModel) string {
	input, problem := r.c.optionsInput(number, f, known, want)
	if problem != "" {
		return problem
	}
	return r.c.graphQL(ctx, "update the Status options of the "+r.c.project(number), updateProjectV2Field, map[string]any{"input": input}, nil)
}

// optionsInput is the input of updateProjectV2Field that makes want the whole list of options of
// the single-select field f, each that stays named by its ID so its items keep it: the live
// option of the same name, or, for one the plan shows renamed, the one known (the state's
// options) holds at its place. A live option in neither want nor known is one the plan didn't
// show, so a problem is returned rather than remove it (design.md of project-status-options,
// Decisions 1 and 2). It serves every single-select field (spec object-writes).
func (c *client) optionsInput(number int64, f *github.ProjectV2Field, known, want []statusOptionModel) (map[string]any, string) {
	var unshown []string
	for _, o := range f.Options {
		if name := o.GetName().GetRaw(); !holdsOption(want, name) && !holdsOption(known, name) {
			unshown = append(unshown, name)
		}
	}
	if len(unshown) > 0 {
		return nil, "The " + f.GetName() + " field of the " + c.project(number) + " has options the plan didn't show: " + strings.Join(unshown, ", ") +
			". Removing an option clears the " + f.GetName() + " of every item that has it, so nothing was written. Add them to the configuration, or import the options so the plan shows their removal."
	}
	options := newOptionsInput(want)
	for i, w := range want {
		stays := optionNamed(f.Options, w.Name.ValueString())
		if stays == nil && i < len(known) && !holdsOption(want, known[i].Name.ValueString()) {
			stays = optionNamed(f.Options, known[i].Name.ValueString())
		}
		if stays != nil {
			options[i]["id"] = stays.GetID()
		}
	}
	return map[string]any{"fieldId": f.GetNodeID(), "singleSelectOptions": options}, ""
}

// newOptionsInput is want as GraphQL's options, without IDs.
func newOptionsInput(want []statusOptionModel) []map[string]any {
	options := make([]map[string]any, len(want))
	for i, w := range want {
		options[i] = map[string]any{
			"name": w.Name.ValueString(), "description": w.Description.ValueString(),
			// GitHub's colours are in capitals.
			"color": strings.ToUpper(w.Color.ValueString()),
		}
	}
	return options
}

// Create sets the configured options on the project's existing Status field.
func (r *statusOptionsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m statusOptionsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f, problem := r.field(ctx, m.Project.ValueInt64())
	if problem == "" {
		problem = r.write(ctx, m.Project.ValueInt64(), f, nil, m.Options)
	}
	if problem != "" {
		resp.Diagnostics.AddError("Setting Status options", problem)
		return
	}
	m.ID = m.id()
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Read takes the options as GitHub has them, colours in lower case. A project or field that can't
// be seen fails the read rather than leave the state, since the resource never creates one.
func (r *statusOptionsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m statusOptionsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f, problem := r.field(ctx, m.Project.ValueInt64())
	if problem != "" {
		resp.Diagnostics.AddError("Reading Status options", problem)
		return
	}
	m.ID = m.id()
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

// Update writes the changed options; a new project replaces the resource.
func (r *statusOptionsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state statusOptionsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f, problem := r.field(ctx, state.Project.ValueInt64())
	if problem == "" {
		problem = r.write(ctx, state.Project.ValueInt64(), f, state.Options, plan.Options)
	}
	if problem != "" {
		resp.Diagnostics.AddError("Updating Status options", problem)
		return
	}
	plan.ID = plan.id()
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete writes nothing: the field keeps its options, and only the state forgets them.
func (*statusOptionsResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}

// ImportState takes the options by the project's number; Read then fills them in as GitHub has
// them.
func (*statusOptionsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	number, problem := importedProject(req.ID)
	if problem != "" {
		resp.Diagnostics.AddError("Importing Status options", problem)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project"), number)...)
}
