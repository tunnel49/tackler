// check-code-owners compares the code owners file of every branch the organization's ruleset
// covers with the default branch's, and keeps one issue with the copies that are missing or
// differ (openspec/specs/code-owners-check, logic in internal/codeownerscheck).
//
//	check-code-owners   (settings from the environment, config/github/repos.yaml in the working directory)
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/codeownerscheck"
)

func main() {
	os.Exit(codeownerscheck.Main(".", os.Args[1:], os.Environ(), os.Stdout, os.Stderr))
}
