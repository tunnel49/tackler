# tackler

tunnel49's setup as code: the Google Cloud organization, GitHub (repo settings, rulesets,
labels, issue types, the Loom Project) and DNS at Gandi, managed with OpenTofu and tackler's
own GitHub provider, in three roots: `tofu/0-bootstrap`, `tofu/1-resman`, `tofu/2-workloads`.

- Change something: edit `config/*.yaml` (or `tofu/`) in a PR. After it merges, the
  **Setup · Plan and apply** run shows the plan and waits for one approval.
- How it works: [docs/design.md](docs/design.md). Setting it up: [docs/bootstrap.md](docs/bootstrap.md).
- Go: one module. The tools in `cmd/` (logic in `internal/`) and the GitHub provider (`cmd/terraform-provider-github`). Tests: `go test ./...` from the repository root, with `tofu` on PATH for the behaviour tests.
- State: encrypted, one per root, in a Cloud Storage bucket in Google project t49-seed. Don't edit it by hand.
