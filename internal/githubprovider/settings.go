package githubprovider

import (
	"context"
	"net/http"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/attr"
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
	ID                        types.String `tfsdk:"id"`
	Repository                types.String `tfsdk:"repository"`
	DeleteBranchOnMerge       types.Bool   `tfsdk:"delete_branch_on_merge"`
	PullRequestCreationPolicy types.String `tfsdk:"pull_request_creation_policy"`
	SquashMergeCommitTitle    types.String `tfsdk:"squash_merge_commit_title"`
	SquashMergeCommitMessage  types.String `tfsdk:"squash_merge_commit_message"`
	MergeCommitTitle          types.String `tfsdk:"merge_commit_title"`
	MergeCommitMessage        types.String `tfsdk:"merge_commit_message"`
	HasWiki                   types.Bool   `tfsdk:"has_wiki"`
	AllowSquashMerge          types.Bool   `tfsdk:"allow_squash_merge"`
	AllowMergeCommit          types.Bool   `tfsdk:"allow_merge_commit"`
	AllowRebaseMerge          types.Bool   `tfsdk:"allow_rebase_merge"`
	AllowAutoMerge            types.Bool   `tfsdk:"allow_auto_merge"`
	IssueCreationPolicy       types.String `tfsdk:"issue_creation_policy"`
	Topics                    types.Set    `tfsdk:"topics"`
}

// optionalSetting is a setting the configuration may leave out: its value in the model, and how
// it goes to and from its field in GitHub's repository.
type optionalSetting struct {
	value attr.Value
	// write puts the value in the field.
	write func()
	// read takes the value from the field, or keeps it where GitHub doesn't show one.
	read func()
}

// text is the optional setting with a value in GitHub's words.
func text(value *types.String, field **string) optionalSetting {
	return optionalSetting{
		value: *value,
		write: func() { *field = value.ValueStringPointer() },
		read: func() {
			if *field != nil {
				*value = types.StringValue(**field)
			}
		},
	}
}

// onOff is the optional setting that is on or off.
func onOff(value *types.Bool, field **bool) optionalSetting {
	return optionalSetting{
		value: *value,
		write: func() { *field = value.ValueBoolPointer() },
		read: func() {
			if *field != nil {
				*value = types.BoolValue(**field)
			}
		},
	}
}

// optional are m's optional settings with their fields in repo, always in the same order.
func (m *settingsModel) optional(repo *github.Repository) []optionalSetting {
	return []optionalSetting{
		text(&m.PullRequestCreationPolicy, &repo.PullRequestCreationPolicy),
		text(&m.SquashMergeCommitTitle, &repo.SquashMergeCommitTitle),
		text(&m.SquashMergeCommitMessage, &repo.SquashMergeCommitMessage),
		text(&m.MergeCommitTitle, &repo.MergeCommitTitle),
		text(&m.MergeCommitMessage, &repo.MergeCommitMessage),
		onOff(&m.HasWiki, &repo.HasWiki),
		onOff(&m.AllowSquashMerge, &repo.AllowSquashMerge),
		onOff(&m.AllowMergeCommit, &repo.AllowMergeCommit),
		onOff(&m.AllowRebaseMerge, &repo.AllowRebaseMerge),
		onOff(&m.AllowAutoMerge, &repo.AllowAutoMerge),
	}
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
			// Who may open pull requests: all or collaborators_only. Not set: left as it is.
			"pull_request_creation_policy": schema.StringAttribute{Optional: true},
			// What squash and merge commits take, in GitHub's words. Not set: left as it is.
			"squash_merge_commit_title":   schema.StringAttribute{Optional: true},
			"squash_merge_commit_message": schema.StringAttribute{Optional: true},
			"merge_commit_title":          schema.StringAttribute{Optional: true},
			"merge_commit_message":        schema.StringAttribute{Optional: true},
			// The wiki, the merge methods and auto-merge, on or off. Not set: left as they are.
			"has_wiki":           schema.BoolAttribute{Optional: true},
			"allow_squash_merge": schema.BoolAttribute{Optional: true},
			"allow_merge_commit": schema.BoolAttribute{Optional: true},
			"allow_rebase_merge": schema.BoolAttribute{Optional: true},
			"allow_auto_merge":   schema.BoolAttribute{Optional: true},
			// Who may open issues: all or collaborators_only. Not set: left as it is.
			"issue_creation_policy": schema.StringAttribute{Optional: true},
			// All the repository's topics, in lower case as GitHub keeps them; none when empty. Not
			// set: left as they are.
			"topics": schema.SetAttribute{Optional: true, ElementType: types.StringType},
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
	resp.Diagnostics.Append(r.set(ctx, settingsModel{}, req.Plan, &resp.State)...)
}

// set writes the planned settings that differ from those recorded to the repository and records
// them in state: one PATCH holding only them, which GitHub answers 404 for a repository that
// doesn't exist, so no repository is ever made; and, each in a write of its own, who may open
// issues, which only GraphQL takes, and the topics, which GitHub takes only as a whole list.
func (r *settingsResource) set(ctx context.Context, recorded settingsModel, plan tfsdk.Plan, state *tfsdk.State) diag.Diagnostics {
	var m settingsModel
	diags := plan.Get(ctx, &m)
	if diags.HasError() {
		return diags
	}
	var changed github.Repository
	write := false
	if !m.DeleteBranchOnMerge.Equal(recorded.DeleteBranchOnMerge) {
		changed.DeleteBranchOnMerge = m.DeleteBranchOnMerge.ValueBoolPointer()
		write = true
	}
	before := recorded.optional(&github.Repository{})
	for i, s := range m.optional(&changed) {
		// A setting only taken out of the configuration isn't written.
		if !s.value.IsNull() && !s.value.Equal(before[i].value) {
			s.write()
			write = true
		}
	}
	// GitHub refuses a commit message sent without its title.
	if changed.SquashMergeCommitMessage != nil {
		changed.SquashMergeCommitTitle = m.SquashMergeCommitTitle.ValueStringPointer()
	}
	if changed.MergeCommitMessage != nil {
		changed.MergeCommitTitle = m.MergeCommitTitle.ValueStringPointer()
	}
	if write {
		repo := m.Repository.ValueString()
		if _, _, err := r.c.gh.Repositories.Edit(ctx, r.c.owner, repo, &changed); err != nil {
			diags.AddError("Setting repository settings", describe("change the settings of "+r.c.owner+"/"+repo, err))
			return diags
		}
	}
	if policy := m.IssueCreationPolicy; !policy.IsNull() && !policy.Equal(recorded.IssueCreationPolicy) {
		if problem := r.c.setIssuePolicy(ctx, m.Repository.ValueString(), policy.ValueString()); problem != "" {
			diags.AddError("Setting repository settings", problem)
			return diags
		}
	}
	if topics := m.Topics; !topics.IsNull() && !topics.Equal(recorded.Topics) {
		var names []string
		diags.Append(topics.ElementsAs(ctx, &names, false)...)
		if diags.HasError() {
			return diags
		}
		repo := m.Repository.ValueString()
		if _, _, err := r.c.gh.Repositories.ReplaceAllTopics(ctx, r.c.owner, repo, names); err != nil {
			diags.AddError("Setting repository settings", describe("change the topics of "+r.c.owner+"/"+repo, err))
			return diags
		}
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
	// An optional setting the state doesn't record isn't read: either none is configured, or
	// Apply is about to set it, and its plan has to agree with Plan's, which reads the state only.
	for _, s := range m.optional(got) {
		if !s.value.IsNull() {
			s.read()
		}
	}
	if !m.IssueCreationPolicy.IsNull() {
		_, policy, problem := r.c.issuePolicy(ctx, repo)
		if problem != "" {
			resp.Diagnostics.AddError("Reading repository settings", problem)
			return
		}
		if policy != "" {
			m.IssueCreationPolicy = types.StringValue(policy)
		}
	}
	if !m.Topics.IsNull() && got.Topics != nil {
		topics, diags := types.SetValueFrom(ctx, types.StringType, got.Topics)
		resp.Diagnostics.Append(diags...)
		m.Topics = topics
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Update sets the settings that changed as configured, with one PATCH as Create does; a change
// of repository replaces the resource.
func (r *settingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var recorded settingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &recorded)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.set(ctx, recorded, req.Plan, &resp.State)...)
}

// Delete writes nothing: the repository keeps its settings, and only the state forgets them
// (design.md of repo-delete-merged-branches, Decision 2).
func (*settingsResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}
