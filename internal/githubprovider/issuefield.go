package githubprovider

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// issueFieldResource is github_issue_field: one single-select issue field of the owner
// organization. It makes the field, or takes over the one of that name, writes only what differs,
// and never deletes it (spec github-provider). Every request is REST: GraphQL's updateIssueField
// takes options without their IDs, so issues would lose their values (design.md).
type issueFieldResource struct{ c *client }

type issueFieldModel struct {
	ID          types.String        `tfsdk:"id"`
	Name        types.String        `tfsdk:"name"`
	Description types.String        `tfsdk:"description"`
	Visibility  types.String        `tfsdk:"visibility"`
	Options     []statusOptionModel `tfsdk:"options"`
}

// issueFieldOption is an option of an issue field as GitHub's REST API has it; Priority is its
// place, counted from 1.
type issueFieldOption struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Color       string `json:"color"`
	Priority    int    `json:"priority"`
}

// issueField is an issue field as GitHub's REST API lists it.
type issueField struct {
	ID          int64              `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	DataType    string             `json:"data_type"`
	Visibility  string             `json:"visibility"`
	Options     []issueFieldOption `json:"options"`
}

// visibilityAll is the one visibility the provider compares with and plans.
const visibilityAll = "all"

func newIssueFieldResource() resource.Resource { return &issueFieldResource{} }

var _ resource.ResourceWithModifyPlan = (*issueFieldResource)(nil)

// plannedAll plans an attribute as "all", whatever the state holds, so a field that only members
// can see shows in a plan and is set back.
type plannedAll struct{}

func (plannedAll) Description(context.Context) string         { return "Always planned as all." }
func (plannedAll) MarkdownDescription(context.Context) string { return "Always planned as `all`." }
func (plannedAll) PlanModifyString(_ context.Context, _ planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	resp.PlanValue = types.StringValue(visibilityAll)
}

func (*issueFieldResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_issue_field"
}

func (*issueFieldResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			// id is GitHub's number of the field, which its REST API takes.
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name":        schema.StringAttribute{Required: true},
			"description": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
			"visibility": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{plannedAll{}},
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

func (r *issueFieldResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

// ModifyPlan fails a plan whose changed options can't be told renamed from removed, from the
// state alone: it makes no request.
func (*issueFieldResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var known, want types.List
	var name types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("options"), &known)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("options"), &want)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() || known.IsNull() || known.IsUnknown() || want.IsNull() || want.IsUnknown() {
		return
	}
	var k, w []statusOptionModel
	resp.Diagnostics.Append(known.ElementsAs(ctx, &k, false)...)
	resp.Diagnostics.Append(want.ElementsAs(ctx, &w, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if problem := renameProblem(k, w); problem != "" {
		resp.Diagnostics.AddAttributeError(path.Root("options"), "Options renamed ambiguously",
			"The options of the issue field "+name.ValueString()+": "+problem)
	}
}

// renameProblem is what is wrong with the change from the options known to want, or "". When it
// both lacks names that known holds and has names that known lacks, the new names are renames
// only if each stands at the place of a missing one and each missing one has a new name at its
// place; otherwise a rename can't be told from a removal.
func renameProblem(known, want []statusOptionModel) string {
	var missing, added []string
	for _, k := range known {
		if !holdsOption(want, k.Name.ValueString()) {
			missing = append(missing, k.Name.ValueString())
		}
	}
	for _, w := range want {
		if !holdsOption(known, w.Name.ValueString()) {
			added = append(added, w.Name.ValueString())
		}
	}
	if len(missing) == 0 || len(added) == 0 {
		return ""
	}
	isRename := true
	for i, k := range known {
		if holdsOption(want, k.Name.ValueString()) {
			continue
		}
		if i >= len(want) || holdsOption(known, want[i].Name.ValueString()) {
			isRename = false
		}
	}
	for i, w := range want {
		if holdsOption(known, w.Name.ValueString()) {
			continue
		}
		if i >= len(known) || holdsOption(want, known[i].Name.ValueString()) {
			isRename = false
		}
	}
	if isRename {
		return ""
	}
	return "the plan can't tell a rename from a removal: it lacks " + strings.Join(missing, ", ") + " and has the new " + strings.Join(added, ", ") +
		". Rename an option at its place, and add, move or remove options in a separate change."
}

// list is the owner organization's issue fields, or a problem when GitHub can't give them.
func (r *issueFieldResource) list(ctx context.Context) ([]issueField, string) {
	var all []issueField
	for page := 1; page != 0; {
		req, err := r.c.gh.NewRequest(ctx, http.MethodGet, fmt.Sprintf("orgs/%s/issue-fields?per_page=100&page=%d", r.c.owner, page), nil)
		if err != nil {
			return nil, err.Error()
		}
		var got []issueField
		resp, err := r.c.gh.Do(req, &got)
		if err != nil {
			return nil, describe("read the issue fields of "+r.c.owner, err)
		}
		all = append(all, got...)
		page = resp.NextPage
	}
	for i := range all {
		slices.SortStableFunc(all[i].Options, func(a, b issueFieldOption) int { return a.Priority - b.Priority })
	}
	return all, ""
}

// find is the field with number id among fields, or nil.
func findIssueField(fields []issueField, id string) *issueField {
	for i, f := range fields {
		if strconv.FormatInt(f.ID, 10) == id {
			return &fields[i]
		}
	}
	return nil
}

// send makes one request with body to the issue fields' path and reads the field it answers.
func (r *issueFieldResource) send(ctx context.Context, method, path, what string, body map[string]any) (*issueField, string) {
	req, err := r.c.gh.NewRequest(ctx, method, path, body)
	if err != nil {
		return nil, err.Error()
	}
	var made issueField
	if _, err := r.c.gh.Do(req, &made); err != nil {
		return nil, describe(what, err)
	}
	return &made, ""
}

// optionsInput is want as the whole list of options of the field whose live options are live,
// each that stays named by its ID so its issues keep their value: the live option of the same
// name, ignoring case, or, for one the plan shows renamed, the one known (the state's options)
// holds at its place. A live option in neither want nor known is one the plan didn't show, so a
// problem is returned rather than remove it.
func optionsInput(name, owner string, live []issueFieldOption, known, want []statusOptionModel) ([]map[string]any, string) {
	var unshown []string
	for _, o := range live {
		if !holdsOption(want, o.Name) && !holdsOption(known, o.Name) {
			unshown = append(unshown, o.Name)
		}
	}
	if len(unshown) > 0 {
		return nil, "The issue field " + name + " of " + owner + " has options the plan didn't show: " + strings.Join(unshown, ", ") +
			". Removing an option clears it on every issue that has it, so nothing was written. Add them to the configuration, or plan again so the plan shows their removal."
	}
	liveNamed := func(n string) *issueFieldOption {
		for i, o := range live {
			if strings.EqualFold(o.Name, n) {
				return &live[i]
			}
		}
		return nil
	}
	used := map[int64]bool{}
	options := make([]map[string]any, len(want))
	for i, w := range want {
		options[i] = map[string]any{
			"name": w.Name.ValueString(), "description": w.Description.ValueString(),
			"color": strings.ToLower(w.Color.ValueString()), "priority": i + 1,
		}
		stays := liveNamed(w.Name.ValueString())
		if stays == nil && i < len(known) && !holdsOption(want, known[i].Name.ValueString()) {
			stays = liveNamed(known[i].Name.ValueString())
		}
		if stays != nil && !used[stays.ID] {
			used[stays.ID] = true
			options[i]["id"] = stays.ID
		}
	}
	return options, ""
}

// sameOptions reports whether live holds exactly want, in its order.
func sameOptions(live []issueFieldOption, want []statusOptionModel) bool {
	return slices.EqualFunc(live, want, func(l issueFieldOption, w statusOptionModel) bool {
		return l.Name == w.Name.ValueString() && l.Description == w.Description.ValueString() && strings.ToLower(l.Color) == strings.ToLower(w.Color.ValueString())
	})
}

// write makes the field live as planned, writing only what differs and nothing when nothing does.
func (r *issueFieldResource) write(ctx context.Context, live *issueField, known []statusOptionModel, plan issueFieldModel) string {
	body := map[string]any{}
	if live.Name != plan.Name.ValueString() {
		body["name"] = plan.Name.ValueString()
	}
	if live.Description != plan.Description.ValueString() {
		body["description"] = plan.Description.ValueString()
	}
	if live.Visibility != visibilityAll {
		body["visibility"] = visibilityAll
	}
	options, problem := optionsInput(live.Name, r.c.owner, live.Options, known, plan.Options)
	if problem != "" {
		return problem
	}
	if !sameOptions(live.Options, plan.Options) {
		body["options"] = options
	}
	if len(body) == 0 {
		return ""
	}
	_, problem = r.send(ctx, http.MethodPatch, fmt.Sprintf("orgs/%s/issue-fields/%d", r.c.owner, live.ID), "update the issue field "+live.Name+" of "+r.c.owner, body)
	return problem
}

// Create makes the field, or takes over the single-select field of that name.
func (r *issueFieldResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m issueFieldModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if problem := r.create(ctx, &m); problem != "" {
		resp.Diagnostics.AddError("Creating issue field", problem)
		return
	}
	m.Visibility = types.StringValue(visibilityAll)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *issueFieldResource) create(ctx context.Context, m *issueFieldModel) string {
	fields, problem := r.list(ctx)
	if problem != "" {
		return problem
	}
	for i, f := range fields {
		if !strings.EqualFold(f.Name, m.Name.ValueString()) {
			continue
		}
		if f.DataType != "single_select" {
			return "The issue field " + f.Name + " of " + r.c.owner + " isn't a single-select field, so it can't be taken over."
		}
		m.ID = types.StringValue(strconv.FormatInt(f.ID, 10))
		return r.write(ctx, &fields[i], nil, *m)
	}
	options, _ := optionsInput(m.Name.ValueString(), r.c.owner, nil, nil, m.Options)
	made, problem := r.send(ctx, http.MethodPost, fmt.Sprintf("orgs/%s/issue-fields", r.c.owner), "make the issue field "+m.Name.ValueString()+" in "+r.c.owner, map[string]any{
		"name": m.Name.ValueString(), "description": m.Description.ValueString(),
		"data_type": "single_select", "visibility": visibilityAll, "options": options,
	})
	if problem != "" {
		return problem
	}
	m.ID = types.StringValue(strconv.FormatInt(made.ID, 10))
	return ""
}

// Read takes the field as GitHub has it, found by its number: colours in lower case, options in
// the order of their priority. A field deleted on GitHub leaves the state, so it is made again.
func (r *issueFieldResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m issueFieldModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	fields, problem := r.list(ctx)
	if problem != "" {
		resp.Diagnostics.AddError("Reading issue field", problem)
		return
	}
	f := findIssueField(fields, m.ID.ValueString())
	if f == nil || f.DataType != "single_select" {
		resp.State.RemoveResource(ctx)
		return
	}
	m.Name = types.StringValue(f.Name)
	m.Description = types.StringValue(f.Description)
	m.Visibility = types.StringValue(f.Visibility)
	m.Options = make([]statusOptionModel, len(f.Options))
	for i, o := range f.Options {
		m.Options[i] = statusOptionModel{
			Name:        types.StringValue(o.Name),
			Color:       types.StringValue(strings.ToLower(o.Color)),
			Description: types.StringValue(o.Description),
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Update writes what differs on GitHub from the plan, in one PATCH.
func (r *issueFieldResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state issueFieldModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	fields, problem := r.list(ctx)
	if problem == "" {
		if f := findIssueField(fields, state.ID.ValueString()); f == nil {
			problem = "The issue field " + state.Name.ValueString() + " of " + r.c.owner + " can't be found: it was deleted since the plan."
		} else {
			problem = r.write(ctx, f, state.Options, plan)
		}
	}
	if problem != "" {
		resp.Diagnostics.AddError("Updating issue field", problem)
		return
	}
	plan.ID = state.ID
	plan.Visibility = types.StringValue(visibilityAll)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete writes nothing: deleting the field would clear its value on every issue, so it stays
// and only the state forgets it.
func (*issueFieldResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}
