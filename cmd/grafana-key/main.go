// grafana-key makes a key for an access policy at Grafana Cloud and adds it to a secret in Secret
// Manager. Logic in internal/grafanakey.
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/grafanakey"
)

func main() {
	os.Exit(grafanakey.Main(os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
