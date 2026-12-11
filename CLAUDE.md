# tackler

tunnel49's GitHub setup as code (OpenTofu + our own provider in `provider/`). Read
`docs/design.md` before changing the workflow, the modules or the App map.

- One module per GitHub App; a module only uses its own aliased provider (`providers.tf`).
  New permission → new module and App, or a deliberate change to an existing App's manifest.
- Tokens are ephemeral variables. Never make them non-ephemeral, never add a default provider.
- No secrets in GitHub at all: App keys and the state key live in Cloud KMS, reached through
  Workload Identity (`scripts/gcp-bootstrap.sh`). Never add an App key or passphrase as a secret.
- Never write secrets into config or state. Never edit the state object in the bucket by hand.
- Only `apply.yaml`'s apply job may name the `apply` environment (one approval per run).
- Provider: every resource reads first and writes only differences; add a fake-API test.
- PRs follow tunnel49/loom's docs/conventions.md (Conventional Commit titles, What/Why/How/Testing).
- YAML files end in `.yaml`.
