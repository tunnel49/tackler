// require-operator stops a privileged run unless the person who started it is an Admin or
// Maintainer of the repository (openspec/specs/require-operator, logic in internal/operator).
//
//	require-operator   (settings from the environment)
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/operator"
)

func main() {
	os.Exit(operator.Main(os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
