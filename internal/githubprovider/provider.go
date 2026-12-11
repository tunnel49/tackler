// Package githubprovider is Tackler's GitHub provider (tunnel49.local/tackler/github).
package githubprovider

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/google/go-github/v93/github"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// client is what each resource gets: one GitHub client with one module's token.
type client struct {
	gh    *github.Client
	owner string
}

type tacklerProvider struct{ version string }

type providerModel struct {
	Owner types.String `tfsdk:"owner"`
	Token types.String `tfsdk:"token"`
}

// New returns the provider factory.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &tacklerProvider{version: version} }
}

func (p *tacklerProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "github"
	resp.Version = p.version
}

func (p *tacklerProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "tunnel49's GitHub setup. One configuration per module, each with its own token.",
		Attributes: map[string]schema.Attribute{
			"owner": schema.StringAttribute{Required: true, Description: "GitHub organization."},
			"token": schema.StringAttribute{
				Required: true, Sensitive: true,
				Description: "Installation token for this module: read-only during plan, the module's App during apply.",
			},
		},
	}
}

func (p *tacklerProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var m providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if m.Token.IsUnknown() || m.Token.ValueString() == "" {
		resp.Diagnostics.AddError("No token", "This module's token is empty: check the token step for it in the workflow.")
		return
	}
	opts := []github.ClientOptionsFunc{
		github.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
		github.WithAuthToken(m.Token.ValueString()),
	}
	// Tests point the client at a fake API server.
	if u := os.Getenv("TACKLER_API_URL"); u != "" {
		opts = append(opts, github.WithEnterpriseURLs(u, u))
	}
	gh, err := github.NewClient(opts...)
	if err != nil {
		resp.Diagnostics.AddError("Setting up the GitHub client", err.Error())
		return
	}
	c := &client{gh: gh, owner: m.Owner.ValueString()}
	resp.ResourceData = c
	resp.DataSourceData = c
}

func (p *tacklerProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{newLabelResource}
}

func (p *tacklerProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}
