## ADDED Requirements

### Requirement: The App import workflow takes its settings from the checked-out code
`.github/workflows/app-import.yaml` SHALL take the key ring, the project and the sign-in provider from
the checked-out commit's `config/gcp/bootstrap.env`, as Plan does (spec `plan-run`), and SHALL read no
repository variable.

#### Scenario: The import's settings come from the checked-out code
- **WHEN** `.github/workflows/app-import.yaml` is read as text
- **THEN** exactly one step of the job `import` appends `config/gcp/bootstrap.env` to `GITHUB_ENV`, after the checkout and before the sign-in, and does nothing else
- **AND** the sign-in takes its provider from `env.WIF_PROVIDER` and its project from `env.SEED_PROJECT`, and no line of the file sets one of the names in `config/gcp/bootstrap.env`
- **AND** of repository variables (`vars.`) the file reads none
