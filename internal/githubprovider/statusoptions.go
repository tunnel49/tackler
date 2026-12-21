package githubprovider

import (
	"context"
	"net/http"
	"strconv"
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

func newStatusOptionsResource() resource.Resource { return &statusOptionsResource{} }

func (*statusOptionsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_status_options"
}

func (*statusOptionsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			// id is the Status field's node ID, which GraphQL's updateProjectV2Field takes.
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

// project names the owner's project number in a message.
func (r *statusOptionsResource) project(number int64) string {
	return "project " + strconv.FormatInt(number, 10) + " of " + r.c.owner
}

// field is the Status field of the owner's project number, or a problem when the project or the
// field doesn't exist or GitHub can't give it.
func (r *statusOptionsResource) field(ctx context.Context, number int64) (*github.ProjectV2Field, string) {
	opts := &github.ListProjectsOptions{ListProjectsPaginationOptions: github.ListProjectsPaginationOptions{PerPage: 100}}
	for {
		fields, res, err := r.c.gh.Projects.ListOrganizationProjectFields(ctx, r.c.owner, int(number), opts)
		if res != nil && res.StatusCode == http.StatusNotFound {
			return nil, "The " + r.project(number) + " can't be seen: it doesn't exist, or the token can't reach it. " + err.Error()
		}
		if err != nil {
			return nil, describe("read the fields of the "+r.project(number), err)
		}
		for _, f := range fields {
			if f.GetName() == "Status" && f.GetDataType() == "single_select" {
				return f, ""
			}
		}
		if res.After == "" {
			return nil, "The " + r.project(number) + " has no Status field to set options on."
		}
		opts.After = res.After
	}
}

// updateProjectV2Field is the GraphQL mutation that replaces a field's options, GitHub's only
// call that changes one (spec object-writes).
const updateProjectV2Field = `mutation UpdateProjectV2Field($input: UpdateProjectV2FieldInput!) {
  updateProjectV2Field(input: $input) { projectV2Field { ... on ProjectV2SingleSelectField { id } } }
}`

// write makes want's options the Status field's whole list, each that stays named by its ID so
// its items keep it, and returns the field's node ID.
func (r *statusOptionsResource) write(ctx context.Context, want []statusOptionModel, number int64) (string, string) {
	f, problem := r.field(ctx, number)
	if problem != "" {
		return "", problem
	}
	var options []map[string]any
	for _, w := range want {
		o := map[string]any{
			"name": w.Name.ValueString(), "description": w.Description.ValueString(),
			// GitHub's GraphQL colours are in capitals, as its REST answer has them.
			"color": strings.ToUpper(w.Color.ValueString()),
		}
		for _, have := range f.Options {
			if strings.EqualFold(have.GetName().GetRaw(), w.Name.ValueString()) {
				o["id"] = have.GetID()
			}
		}
		options = append(options, o)
	}
	input := map[string]any{"fieldId": f.GetNodeID(), "singleSelectOptions": options}
	return f.GetNodeID(), r.c.graphQL(ctx, "update the Status options of the "+r.project(number), updateProjectV2Field, map[string]any{"input": input})
}

// Create sets the configured options on the project's existing Status field.
func (r *statusOptionsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m statusOptionsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, problem := r.write(ctx, m.Options, m.Project.ValueInt64())
	if problem != "" {
		resp.Diagnostics.AddError("Setting Status options", problem)
		return
	}
	m.ID = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *statusOptionsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
}

func (r *statusOptionsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
}

func (*statusOptionsResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}
