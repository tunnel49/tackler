// Command terraform-provider-github is Tackler's own OpenTofu provider for GitHub, installed as
// tunnel49.local/tackler/github from a local directory, never from a registry. The logic is in
// internal/githubprovider.
package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/tunnel49/tackler/internal/githubprovider"
)

func main() {
	err := providerserver.Serve(context.Background(), githubprovider.New, providerserver.ServeOpts{
		Address: githubprovider.Address,
	})
	if err != nil {
		log.Fatal(err)
	}
}
