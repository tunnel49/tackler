## MODIFIED Requirements

### Requirement: Plan installs Tackler's provider from the checked-out code
The Plan workflow SHALL build Tackler's GitHub provider from the checked-out commit before the
Google sign-in, and OpenTofu SHALL install it from that local build only, never from a registry
or a download, as a file the sealed plan carries to Apply, not a link to the build. Every other
provider a stage needs SHALL be installed at the version and with a hash the stage's committed
dependency lock names, from the registry.

#### Scenario: The workflow builds the provider before signing in
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step builds Tackler's GitHub provider from the checked-out code, after the step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step downloads Tackler's provider

#### Scenario: Stage 2 is initialised with the built provider and nothing fetched
- **WHEN** Tackler's provider is built as the Plan workflow builds it, and `tofu/2-workloads/` is then initialised with that build's settings, a mirror standing in for the registry for every other provider, and every network proxy pointing at a closed port
- **THEN** the initialisation succeeds, and the dependency lock names `tunnel49.local/tackler/github`
- **AND** `tofu/2-workloads/.terraform/` holds the provider as a regular file with the build's content, and no link to anything outside `tofu/2-workloads/`
- **AND** every other provider is installed at the version the committed dependency lock names, and the lock's hashes for it are unchanged
