package githubprovider

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// environmentResource is github_repository_environment: one environment of one of the owner's
// repositories, with its reviewers, its two switches and its branches. It never deletes the
// environment: Delete only forgets it, since it holds secrets and variables Tackler doesn't
// manage.
type environmentResource struct{ c *client }

type environmentModel struct {
	ID         types.String `tfsdk:"id"`
	Repository types.String `tfsdk:"repository"`
	Name       types.String `tfsdk:"name"`
	// Reviewers are the logins of the people who must approve a run.
	Reviewers         types.Set  `tfsdk:"reviewers"`
	PreventSelfReview types.Bool `tfsdk:"prevent_self_review"`
	AdminsCanBypass   types.Bool `tfsdk:"admins_can_bypass"`
	// Branches are the branches that may use the environment; null is every branch.
	Branches types.Set `tfsdk:"branches"`
}

func newEnvironmentResource() resource.Resource { return &environmentResource{} }

var _ resource.ResourceWithImportState = (*environmentResource)(nil)

func (*environmentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_environment"
}

func (*environmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			// id is <repository>/<environment>, as the import id.
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"repository": schema.StringAttribute{Required: true, PlanModifiers: replace},
			"name":       schema.StringAttribute{Required: true, PlanModifiers: replace},
			"reviewers": schema.SetAttribute{
				ElementType: types.StringType, Optional: true, Computed: true,
				Default: setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})),
			},
			"prevent_self_review": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"admins_can_bypass":   schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"branches":            schema.SetAttribute{ElementType: types.StringType, Optional: true},
		},
	}
}

func (r *environmentResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		r.c = c
	}
}

// liveEnvironment is an environment as GitHub has it, when it holds nothing the resource can't.
type liveEnvironment struct {
	reviewers         []string
	preventSelfReview bool
	adminsCanBypass   bool
	// branches are the branch policies; allBranches is no policy at all.
	branches    []string
	allBranches bool
	policies    []*github.DeploymentBranchPolicy
}

// fetch gets the environment: nil when it doesn't exist, and a problem when GitHub can't say.
// An environment not found counts as gone only if its repository answers, so a repository the
// token can't see never empties the state.
func (r *environmentResource) fetch(ctx context.Context, repository, name string) (*github.Environment, string) {
	full := r.c.owner + "/" + repository
	env, res, err := r.c.gh.Repositories.GetEnvironment(ctx, r.c.owner, repository, name)
	if err == nil {
		return env, ""
	}
	if res == nil || res.StatusCode != http.StatusNotFound {
		return nil, describe("read the environment "+name+" of "+full, err)
	}
	_, res, err = r.c.gh.Repositories.Get(ctx, r.c.owner, repository)
	if res != nil && res.StatusCode == http.StatusNotFound {
		return nil, "The repository " + full + " can't be seen: it doesn't exist, was renamed, or the token can't reach it. " + err.Error()
	}
	if err != nil {
		return nil, describe("read the repository "+full, err)
	}
	return nil, ""
}

// lookup reads the environment: nil when it doesn't exist, and a problem when GitHub can't say
// or the environment has a setting the resource can't hold.
func (r *environmentResource) lookup(ctx context.Context, repository, name string) (*liveEnvironment, string) {
	env, problem := r.fetch(ctx, repository, name)
	if env == nil {
		return nil, problem
	}
	full := r.c.owner + "/" + repository
	refuse := func(setting string) (*liveEnvironment, string) {
		return nil, "The environment " + name + " of " + full + " has " + setting + ", which Tackler doesn't manage: remove it on GitHub, or leave this environment out of Tackler."
	}
	if env.CanAdminsBypass == nil {
		return nil, "GitHub didn't show whether administrators can skip the approval (admins_can_bypass) of the environment " + name + " of " + full + ": it left the field out of its answer."
	}
	live := &liveEnvironment{adminsCanBypass: *env.CanAdminsBypass, allBranches: true}
	for _, rule := range env.ProtectionRules {
		switch rule.GetType() {
		case "required_reviewers":
			live.preventSelfReview = rule.GetPreventSelfReview()
			for _, who := range rule.Reviewers {
				switch v := who.Reviewer.(type) {
				case *github.User:
					live.reviewers = append(live.reviewers, v.GetLogin())
				case *github.Team:
					return refuse("the team " + v.GetSlug() + " as a reviewer")
				default:
					return refuse("a reviewer that isn't a person")
				}
			}
		case "wait_timer":
			if rule.GetWaitTimer() > 0 {
				return refuse("a wait timer of " + strconv.Itoa(rule.GetWaitTimer()) + " minutes")
			}
		case "branch_policy":
		default:
			return refuse("a protection rule of the type " + rule.GetType())
		}
	}
	slices.Sort(live.reviewers)
	if p := env.DeploymentBranchPolicy; p != nil {
		if p.GetProtectedBranches() {
			return refuse("only protected branches allowed")
		}
		if p.GetCustomBranchPolicies() {
			live.allBranches = false
			policies, err := r.policies(ctx, repository, name)
			if err != nil {
				return nil, describe("read the branches of the environment "+name+" of "+full, err)
			}
			live.policies = policies
			for _, p := range policies {
				if p.GetType() == "tag" {
					return refuse("the tag " + p.GetName() + " among its branches")
				}
				live.branches = append(live.branches, p.GetName())
			}
			slices.Sort(live.branches)
		}
	}
	return live, ""
}

// policies lists the environment's deployment branch policies.
func (r *environmentResource) policies(ctx context.Context, repository, name string) ([]*github.DeploymentBranchPolicy, error) {
	var all []*github.DeploymentBranchPolicy
	opts := &github.ListOptions{PerPage: 100}
	for {
		list, res, err := r.c.gh.Repositories.ListDeploymentBranchPolicies(ctx, r.c.owner, repository, name, opts)
		if err != nil {
			return nil, err
		}
		all = append(all, list.BranchPolicies...)
		if res.NextPage == 0 {
			return all, nil
		}
		opts.Page = res.NextPage
	}
}

// environmentID splits an id, <repository>/<environment>.
func environmentID(id string) (repository, name string, ok bool) {
	repository, name, ok = strings.Cut(id, "/")
	return repository, name, ok && repository != "" && name != "" && !strings.Contains(name, "/")
}

// ImportState takes an environment by its id; Read then fills it in as GitHub has it.
func (r *environmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repository, name, ok := environmentID(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Importing environment", "The import id "+strconv.Quote(req.ID)+" is not an environment's: give it as <repository>/<environment>, for example tackler/approve.")
		return
	}
	live, problem := r.lookup(ctx, repository, name)
	if problem == "" && live == nil {
		problem = "The environment " + name + " doesn't exist in " + r.c.owner + "/" + repository + ": there is nothing to import."
	}
	if problem != "" {
		resp.Diagnostics.AddError("Importing environment", problem)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repository"), repository)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
}

// Read takes the environment from GitHub.
func (r *environmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m environmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	live, problem := r.lookup(ctx, m.Repository.ValueString(), m.Name.ValueString())
	if problem != "" {
		resp.Diagnostics.AddError("Reading environment", problem)
		return
	}
	if live == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(m.take(ctx, live)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// take sets m to what GitHub has. A login keeps the spelling m has for it, since GitHub's are
// not case sensitive.
func (m *environmentModel) take(ctx context.Context, live *liveEnvironment) diag.Diagnostics {
	var known []string
	_ = m.Reviewers.ElementsAs(ctx, &known, false)
	logins := []string{}
	for _, login := range live.reviewers {
		i := slices.IndexFunc(known, func(k string) bool { return strings.EqualFold(k, login) })
		if i >= 0 {
			login = known[i]
		}
		logins = append(logins, login)
	}
	var diags diag.Diagnostics
	m.Reviewers, diags = types.SetValueFrom(ctx, types.StringType, logins)
	m.PreventSelfReview = types.BoolValue(live.preventSelfReview)
	m.AdminsCanBypass = types.BoolValue(live.adminsCanBypass)
	m.Branches = types.SetNull(types.StringType)
	if !live.allBranches {
		var d diag.Diagnostics
		m.Branches, d = types.SetValueFrom(ctx, types.StringType, append([]string{}, live.branches...))
		diags.Append(d...)
	}
	m.ID = types.StringValue(m.Repository.ValueString() + "/" + m.Name.ValueString())
	return diags
}

// wanted is what m configures: the reviewers' logins, and the branches, nil for every branch.
func (m environmentModel) wanted(ctx context.Context) (reviewers, branches []string, diags diag.Diagnostics) {
	diags = m.Reviewers.ElementsAs(ctx, &reviewers, false)
	if !m.Branches.IsNull() {
		branches = []string{}
		diags.Append(m.Branches.ElementsAs(ctx, &branches, false)...)
		slices.Sort(branches)
	}
	slices.Sort(reviewers)
	return reviewers, branches, diags
}

// reviewerIDs finds each login's ID before anything is written, and says which person doesn't
// exist.
func (r *environmentResource) reviewerIDs(ctx context.Context, logins []string) ([]*github.EnvReviewers, string) {
	var out []*github.EnvReviewers
	for _, login := range logins {
		user, res, err := r.c.gh.Users.Get(ctx, login)
		if res != nil && res.StatusCode == http.StatusNotFound {
			return nil, "The reviewer " + login + " doesn't exist on GitHub, so no one can be asked to approve as them."
		}
		if err != nil {
			return nil, describe("look up the reviewer "+login, err)
		}
		out = append(out, &github.EnvReviewers{Type: github.Ptr("User"), ID: user.ID})
	}
	return out, ""
}

// write sets the environment's reviewers, switches and kind of branch policy, with GitHub's one
// call for them, which holds them all.
func (r *environmentResource) write(ctx context.Context, m environmentModel, reviewers []*github.EnvReviewers, custom bool) error {
	body := &github.CreateUpdateEnvironment{
		Reviewers:         reviewers,
		CanAdminsBypass:   github.Ptr(m.AdminsCanBypass.ValueBool()),
		PreventSelfReview: github.Ptr(m.PreventSelfReview.ValueBool()),
	}
	if custom {
		body.DeploymentBranchPolicy = &github.BranchPolicy{ProtectedBranches: github.Ptr(false), CustomBranchPolicies: github.Ptr(true)}
	}
	_, _, err := r.c.gh.Repositories.CreateUpdateEnvironment(ctx, r.c.owner, m.Repository.ValueString(), m.Name.ValueString(), body)
	return err
}

// setBranches makes the environment's branch policies exactly branches, adding before removing,
// one at a time, so that it never opens to a branch neither the old nor the new list names.
// It returns what it attempted when GitHub refused it.
func (r *environmentResource) setBranches(ctx context.Context, repository, name string, branches []string) (what string, err error) {
	have, err := r.policies(ctx, repository, name)
	if err != nil {
		return "read the branches of the environment " + name + " of " + r.c.owner + "/" + repository, err
	}
	for _, b := range branches {
		if slices.ContainsFunc(have, func(p *github.DeploymentBranchPolicy) bool { return p.GetName() == b && p.GetType() != "tag" }) {
			continue
		}
		_, _, err = r.c.gh.Repositories.CreateDeploymentBranchPolicy(ctx, r.c.owner, repository, name,
			github.CreateDeploymentBranchPolicyRequest{Name: b, Type: github.Ptr("branch")})
		if err != nil {
			return "add the branch " + b + " to the environment " + name + " of " + r.c.owner + "/" + repository, err
		}
	}
	for _, p := range have {
		if p.GetType() != "tag" && slices.Contains(branches, p.GetName()) {
			continue
		}
		if _, err = r.c.gh.Repositories.DeleteDeploymentBranchPolicy(ctx, r.c.owner, repository, name, p.GetID()); err != nil {
			return "remove the branch " + p.GetName() + " from the environment " + name + " of " + r.c.owner + "/" + repository, err
		}
	}
	return "", nil
}

// verify reads the environment again and fails, naming the attributes, if GitHub didn't take
// what m configures.
func (r *environmentResource) verify(ctx context.Context, m environmentModel, reviewers, branches []string) string {
	repository, name := m.Repository.ValueString(), m.Name.ValueString()
	live, problem := r.lookup(ctx, repository, name)
	if problem == "" && live == nil {
		problem = "it is gone"
	}
	where := "The environment " + name + " of " + r.c.owner + "/" + repository
	if problem != "" {
		return where + " was written, but can't be checked: " + problem
	}
	var differs []string
	same := func(a, b []string) bool {
		a, b = slices.Clone(a), slices.Clone(b)
		for _, s := range [][]string{a, b} {
			for i := range s {
				s[i] = strings.ToLower(s[i])
			}
			slices.Sort(s)
		}
		return slices.Equal(a, b)
	}
	if !same(live.reviewers, reviewers) {
		differs = append(differs, "reviewers")
	}
	if live.preventSelfReview != m.PreventSelfReview.ValueBool() {
		differs = append(differs, "prevent_self_review")
	}
	if live.adminsCanBypass != m.AdminsCanBypass.ValueBool() {
		differs = append(differs, "admins_can_bypass")
	}
	if live.allBranches != (branches == nil) || !live.allBranches && !slices.Equal(live.branches, branches) {
		differs = append(differs, "branches")
	}
	if len(differs) == 0 {
		return ""
	}
	return where + " was written, but GitHub didn't take " + strings.Join(differs, ", ") + " as configured: it has other values now."
}

// Create makes the environment, which is open to no branch until its reviewers are set, since
// they go in one call with the branch policy. It never writes over one that exists.
func (r *environmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m environmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	reviewers, branches, diags := m.wanted(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	repository, name := m.Repository.ValueString(), m.Name.ValueString()
	full := r.c.owner + "/" + repository
	// Everything that can fail is checked before the write.
	ids, problem := r.reviewerIDs(ctx, reviewers)
	if problem != "" {
		resp.Diagnostics.AddError("Creating environment", problem)
		return
	}
	existing, problem := r.fetch(ctx, repository, name)
	if problem == "" && existing != nil {
		problem = "The environment " + name + " of " + full + " exists: Tackler doesn't write over it. Import it with the id " + repository + "/" + name + " first."
	}
	if problem != "" {
		resp.Diagnostics.AddError("Creating environment", problem)
		return
	}
	if err := r.write(ctx, m, ids, branches != nil); err != nil {
		resp.Diagnostics.AddError("Creating environment", describe("make the environment "+name+" of "+full, err))
		return
	}
	if branches != nil {
		what, err := r.setBranches(ctx, repository, name, branches)
		if err != nil {
			open := "is open to no branch"
			if have, perr := r.policies(ctx, repository, name); perr != nil {
				open = "may be open to some of the branches " + strings.Join(branches, ", ") + " (they couldn't be read: " + perr.Error() + ")"
			} else {
				var got []string
				for _, b := range branches {
					if slices.ContainsFunc(have, func(p *github.DeploymentBranchPolicy) bool { return p.GetName() == b && p.GetType() != "tag" }) {
						got = append(got, b)
					}
				}
				if len(got) > 0 {
					open = "is open to the configured branches " + strings.Join(got, ", ") + " only, not to the others"
				}
			}
			resp.Diagnostics.AddError("Creating environment", "The environment "+name+" of "+full+" was made and "+open+", since GitHub refused: "+
				describe(what, err)+" Delete the environment on GitHub before the next try.")
			return
		}
	}
	if problem := r.verify(ctx, m, reviewers, branches); problem != "" {
		resp.Diagnostics.AddError("Creating environment", problem)
		return
	}
	m.ID = types.StringValue(repository + "/" + name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Update sets the environment to what is configured: the call that holds the reviewers and the
// switches first, then the branches, added before removed. At no point is it without a reviewer
// both the old and the new settings name, or open to a branch neither allows.
func (r *environmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m environmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	reviewers, branches, diags := m.wanted(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	repository, name := m.Repository.ValueString(), m.Name.ValueString()
	full := r.c.owner + "/" + repository
	ids, problem := r.reviewerIDs(ctx, reviewers)
	if problem == "" {
		var live *liveEnvironment
		if live, problem = r.lookup(ctx, repository, name); problem == "" && live == nil {
			problem = "The environment " + name + " of " + full + " doesn't exist any more: plan again to make it."
		}
	}
	if problem != "" {
		resp.Diagnostics.AddError("Updating environment", problem)
		return
	}
	if err := r.write(ctx, m, ids, branches != nil); err != nil {
		resp.Diagnostics.AddError("Updating environment", describe("change the environment "+name+" of "+full, err))
		return
	}
	if branches != nil {
		what, err := r.setBranches(ctx, repository, name, branches)
		if err != nil {
			resp.Diagnostics.AddError("Updating environment", describe(what, err))
			return
		}
	}
	if problem := r.verify(ctx, m, reviewers, branches); problem != "" {
		resp.Diagnostics.AddError("Updating environment", problem)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// Delete forgets the environment and leaves it on GitHub as it is, with its secrets.
func (*environmentResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}
