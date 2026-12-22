package githubprovider

import (
	"context"
	"strconv"
	"strings"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// issueTypeResource is github_issue_type: one issue type of the owner organization.
type issueTypeResource struct{ c *client }

type issueTypeModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Color       types.String `tfsdk:"color"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

func newIssueTypeResource() resource.Resource { return &issueTypeResource{} }

var _ resource.ResourceWithImportState = (*issueTypeResource)(nil)

// ImportState takes a type by its name, compared without case as GitHub's names are; the
// state's id becomes its node ID, and Read then fills it in as GitHub has it (design.md of
// github-issue-types, Decision 3).
func (r *issueTypeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	list, problem := r.list(ctx)
	if problem != "" {
		resp.Diagnostics.AddError("Importing issue type", problem)
		return
	}
	for _, t := range list {
		if strings.EqualFold(t.GetName(), req.ID) {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), t.GetNodeID())...)
			return
		}
	}
	resp.Diagnostics.AddError("Importing issue type", "The organization "+r.c.owner+" has no issue type "+strconv.Quote(req.ID)+": there is nothing to import.")
}

// list is the owner organization's issue types, or a problem when GitHub can't give them.
func (r *issueTypeResource) list(ctx context.Context) ([]*github.IssueType, string) {
	list, _, err := r.c.gh.Organizations.ListIssueTypes(ctx, r.c.owner)
	if err != nil {
		return nil, describe("read the issue types of "+r.c.owner, err)
	}
	return list, ""
}

func (*issueTypeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_issue_type"
}

func (*issueTypeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			// id is GitHub's node ID of the type, which both its REST and GraphQL APIs take.
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name":        schema.StringAttribute{Required: true},
			"description": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
			"color":       schema.StringAttribute{Required: true},
			"enabled":     schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		},
	}
}

func (r *issueTypeResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

// Create makes the type with exactly the configured fields, in one POST.
func (r *issueTypeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m issueTypeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	made, _, err := r.c.gh.Organizations.CreateIssueType(ctx, r.c.owner, &github.CreateOrUpdateIssueTypesOptions{
		Name:        m.Name.ValueString(),
		IsEnabled:   m.Enabled.ValueBool(),
		Description: github.Ptr(m.Description.ValueString()),
		Color:       github.Ptr(m.Color.ValueString()),
	})
	if err != nil {
		resp.Diagnostics.AddError("Creating issue type", describe("create the issue type "+m.Name.ValueString()+" in "+r.c.owner, err))
		return
	}
	m.ID = types.StringValue(made.GetNodeID())
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Read takes the type from the organization's list, found by its node ID.
func (r *issueTypeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m issueTypeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	list, problem := r.list(ctx)
	if problem != "" {
		resp.Diagnostics.AddError("Reading issue type", problem)
		return
	}
	for _, t := range list {
		if t.GetNodeID() == m.ID.ValueString() {
			m.Name = types.StringValue(t.GetName())
			m.Description = types.StringValue(t.GetDescription())
			m.Color = types.StringValue(t.GetColor())
			m.Enabled = types.BoolValue(t.GetIsEnabled())
			resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

// Update writes only the attributes that differ, in one GraphQL updateIssueType: GitHub's REST
// API updates a type only with a PUT of the whole type, which spec object-writes forbids
// (design.md of github-issue-types, Decision 1).
func (r *issueTypeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state issueTypeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	input := map[string]any{"issueTypeId": state.ID.ValueString()}
	if !plan.Name.Equal(state.Name) {
		input["name"] = plan.Name.ValueString()
	}
	if !plan.Description.Equal(state.Description) {
		input["description"] = plan.Description.ValueString()
	}
	if !plan.Color.Equal(state.Color) {
		// GitHub's GraphQL colours are its REST colours in capitals (IssueTypeColor).
		input["color"] = strings.ToUpper(plan.Color.ValueString())
	}
	if !plan.Enabled.Equal(state.Enabled) {
		input["isEnabled"] = plan.Enabled.ValueBool()
	}
	if problem := r.c.graphQL(ctx, "update the issue type "+state.Name.ValueString()+" in "+r.c.owner, updateIssueType, map[string]any{"input": input}, nil); problem != "" {
		resp.Diagnostics.AddError("Updating issue type", problem)
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// updateIssueType is the GraphQL mutation that changes the fields its input holds.
const updateIssueType = `mutation UpdateIssueType($input: UpdateIssueTypeInput!) {
  updateIssueType(input: $input) { issueType { id } }
}`

// Delete writes nothing: the type stays, since issues may have it, and only the state forgets
// it (design.md of github-issue-types, Decision 2).
func (*issueTypeResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}
