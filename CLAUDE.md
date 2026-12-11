# tackler

tunnel49's setup as code: Google Cloud organization, GitHub and Gandi DNS (OpenTofu + our own
GitHub provider in `cmd/terraform-provider-github` + `internal/githubprovider`). Three roots, `tofu/0-bootstrap`, `tofu/1-resman`,
`tofu/2-workloads`, each with its own state and service accounts. Read `docs/design.md`
before changing the workflow, the roots, the modules or the App map.

- A root changes only what its service account may; org IAM and Tackler's own keys belong in
  root 0 only. Roots hand values on through `outputs/` in the bucket, never another's state.
- One module per GitHub App; a module only uses its own aliased provider (`providers.tf`).
  New permission → new module and App, or a deliberate change to an existing App's manifest
  (`config/github/apps/<module>.json`; its client ID in `<module>.client-id` beside it). After a
  manifest change run `go run ./cmd/build-site`: it regenerates the App bootstrap page `site/apps/index.html`.
- Tokens are ephemeral variables. Never make them non-ephemeral, never add a default provider.
- No secrets in GitHub at all: App keys and the state key live in Cloud KMS, reached through
  Workload Identity (`cmd/gcp-bootstrap`). Never add an App key or passphrase as a secret.
- Never write secrets into config or state. Never edit the state object in the bucket by hand.
- Only `apply.yaml`'s apply job may name the `apply` environment. The approval is the approver's
  own manual run of it, checked by Google (`attribute.approved`): never grant -rw, App keys or
  `gandi-write` to `attribute.repo_env/…:apply`, and never re-run an apply (a re-run gets no -rw).
- Provider: every resource reads first and writes only differences; add a fake-API test.
- Scripts are Go commands in `cmd/` (no bash scripts): logic in `internal/`. `cmd/gcp-bootstrap`
  stays one stdlib-only file. Go is pinned by the `toolchain` line in the one `go.mod`. Tools
  stay standard library only (`internal/stdlib` checks it); only the provider has dependencies.
- Two test suites, both on the exposed API only (external test packages, `package x_test`):
  - Unit tests next to the code in `cmd/` and `internal/`, using exported names
    (`go test ./cmd/... ./internal/...`).
  - Behaviour tests in `tests/behaviour/<command>/`, which only run the built binary: the tools
    with a fake gcloud/tofu/gh on PATH, the provider under real OpenTofu against a fake GitHub
    API (`go test ./tests/...`, needs `tofu` on PATH).
  - Shared fakes and helpers: `internal/testsupport/`.
- PRs follow tunnel49/loom's docs/conventions.md (Conventional Commit titles, What/Why/How/Testing).
- YAML files end in `.yaml`.
