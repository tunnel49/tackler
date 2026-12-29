// grafana-alerts sets up a receiver and alerts in a stack's Grafana. Logic in internal/grafanaalerts.
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/grafanaalerts"
)

func main() {
	os.Exit(grafanaalerts.Main(os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
