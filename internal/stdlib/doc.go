// Package stdlib holds one test: Tackler's tools import nothing outside the standard library
// and this module, so the commands that run in the plan and apply jobs compile no third-party
// code. Only the GitHub provider (cmd/terraform-provider-github, internal/githubprovider) has
// dependencies.
package stdlib
