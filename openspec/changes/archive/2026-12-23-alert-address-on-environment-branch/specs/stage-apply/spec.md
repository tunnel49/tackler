## MODIFIED Requirements

### Requirement: The Apply workflow takes its settings from the branch `environment`
`.github/workflows/apply.yaml` SHALL take its settings as `.github/workflows/plan.yaml` does (spec
`plan-run`): from `bootstrap.env` on the branch `environment` only.

#### Scenario: Apply's settings come from the branch `environment`
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** exactly one step of the job `apply` checks out `refs/heads/environment` into the directory `environment`, and the next one appends `environment/bootstrap.env` to `GITHUB_ENV` and does nothing else, both after the checkout of the code and before the sign-in
- **AND** the sign-in takes its provider from `env.WIF_PROVIDER` and its project from `env.SEED_PROJECT`, and no line of the file sets one of the names in `bootstrap.env`
- **AND** the file reads no repository variable (`vars.`)
- **AND** the step that runs `stage apply` gets nothing from `github.token`
