// temporal-key makes an API key for a service account at Temporal Cloud and adds it to a secret in
// Secret Manager. OpenTofu runs it from stage 3-weave (tofu/3-weave/modules/key). Logic in
// internal/temporalkey.
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/temporalkey"
)

func main() {
	os.Exit(temporalkey.Main(os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
