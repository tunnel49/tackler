# tackler

tunnel49's setup as code: the Google Cloud organization, GitHub and DNS at Gandi, managed with
OpenTofu and tackler's own GitHub provider, in three roots: `tofu/0-bootstrap`, `tofu/1-resman`,
`tofu/2-workloads`. On GitHub it manages issue labels today; repo settings, rulesets, issue types
and the Loom Project come as the provider gains those resources (their modules are in
`tofu/2-workloads`, switched off until then; docs/design.md).

- Change something: edit `config/` (or `tofu/`) in a PR. After it merges, the
  **Setup · Plan** run shows the plan and its plan ID; start **Setup · Apply** with that ID to
  apply it (your own run is the approval).
- How it works: [docs/design.md](docs/design.md). Setting it up: [docs/bootstrap.md](docs/bootstrap.md).
- Go: one module. The tools in `cmd/` (logic in `internal/`) and the GitHub provider (`cmd/terraform-provider-github`). Tests: `go test ./...` from the repository root, with `tofu` on PATH for the behaviour tests.
- State: encrypted, one per root, in a Cloud Storage bucket in Google project t49-seed. Don't edit it by hand.
