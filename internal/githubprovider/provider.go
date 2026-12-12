// Package githubprovider is Tackler's own OpenTofu provider for GitHub
// (tunnel49.local/tackler/github).
package githubprovider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Address is the provider's source address.
const Address = "tunnel49.local/tackler/github"

type githubProvider struct{}

// New returns the provider.
func New() provider.Provider { return githubProvider{} }

func (githubProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "github"
}

func (githubProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}

func (githubProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}

func (githubProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{newLabelResource}
}

func (githubProvider) DataSources(context.Context) []func() datasource.DataSource { return nil }
