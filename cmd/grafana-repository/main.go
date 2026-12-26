// grafana-repository tells a stack's Grafana to read dashboards from a folder of a public GitHub
// repository. Logic in internal/grafanarepository.
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/grafanarepository"
)

func main() {
	os.Exit(grafanarepository.Main(os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
