// Command terraform-provider-github is tackler's own GitHub provider: opinionated resources
// for the tunnel49 setup, direct REST/GraphQL calls with the token each module's provider
// configuration gets (docs/design.md). It is built in the workflow and loaded from a filesystem
// mirror; it is never published to a registry.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/tunnel49/tackler/internal/githubprovider"
)

var version = "0.0.1"

func main() {
	debug := flag.Bool("debug", false, "run with support for debuggers")
	flag.Parse()

	err := providerserver.Serve(context.Background(), githubprovider.New(version), providerserver.ServeOpts{
		Address: "tunnel49.local/tackler/github",
		Debug:   *debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}
