## ADDED Requirements

### Requirement: The App import workflow takes its settings from the branch `environment`
`.github/workflows/app-import.yaml` SHALL take the key ring, the project and the sign-in provider from
`bootstrap.env` on the
branch `environment`, as Plan does (spec `plan-run`), and SHALL read no
repository variable.

#### Scenario: The import's settings come from the branch `environment`
- **WHEN** `.github/workflows/app-import.yaml` is read as text
- **THEN** exactly one step of the job `import` checks out `refs/heads/environment` into the directory `environment`, and the next one appends `environment/bootstrap.env` to `GITHUB_ENV` and does nothing else, both after the checkout of the code and before the sign-in
- **AND** the sign-in takes its provider from `env.WIF_PROVIDER` and its project from `env.SEED_PROJECT`, and no line of the file sets one of the names in `bootstrap.env`
- **AND** of repository variables (`vars.`) the file reads none
