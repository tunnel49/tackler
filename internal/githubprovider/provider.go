// Package githubprovider is Tackler's own OpenTofu provider for GitHub
// (tunnel49.local/tackler/github).
package githubprovider

import (
	"context"
	"os"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Address is the provider's source address.
const Address = "tunnel49.local/tackler/github"

// client is what each resource gets: a GitHub client with the provider's token, and the owner
// of the repositories it addresses.
type client struct {
	gh    *github.Client
	owner string
}

type githubProvider struct {
	// getenv reads the provider's settings (GITHUB_API_URL).
	getenv func(string) string
}

type providerModel struct {
	Owner types.String `tfsdk:"owner"`
	Token types.String `tfsdk:"token"`
}

// New returns the provider, reading its settings from the process's environment.
func New() provider.Provider { return githubProvider{getenv: os.Getenv} }

// Reading returns a constructor of the provider that reads its settings through getenv
// instead of the process's environment: for a provider served in a process whose environment
// isn't OpenTofu's, as in tests.
func Reading(getenv func(string) string) func() provider.Provider {
	return func() provider.Provider { return githubProvider{getenv: getenv} }
}

func (githubProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "github"
}

func (githubProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"owner": schema.StringAttribute{Required: true},
			"token": schema.StringAttribute{Required: true, Sensitive: true},
		},
	}
}

// Configure makes the client, sending requests to GITHUB_API_URL, by default
// https://api.github.com (design.md, Decision 3).
func (p githubProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var m providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	opts := []github.ClientOptionsFunc{github.WithAuthToken(m.Token.ValueString())}
	if u := p.getenv("GITHUB_API_URL"); u != "" {
		opts = append(opts, github.WithURLs(&u, nil))
	}
	gh, err := github.NewClient(opts...)
	if err != nil {
		resp.Diagnostics.AddError("Setting up the GitHub client", err.Error())
		return
	}
	resp.ResourceData = &client{gh: gh, owner: m.Owner.ValueString()}
}

func (githubProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{newLabelResource, newSettingsResource, newIssueTypeResource, newIssueFieldResource, newRepositoryResource, newProjectResource, newStatusOptionsResource, newProjectFieldResource, newProjectViewResource, newProjectRepositoryResource, newRulesetResource, newEnvironmentResource}
}

func (githubProvider) DataSources(context.Context) []func() datasource.DataSource { return nil }
