## MODIFIED Requirements

### Requirement: The Plan workflow takes its settings from the branch `environment`
`.github/workflows/plan.yaml` SHALL take the settings the bootstrap run printed, the sign-in provider
and the alert address among them, from `bootstrap.env` on the branch `environment` and from nowhere
else. It SHALL read no repository variable, and SHALL set nothing for the
repository's and its owner's IDs and the owner's login, which the runner itself sets.

#### Scenario: Plan's settings come from the branch `environment`
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step of the job `plan` checks out `refs/heads/environment` into the directory `environment`, and the next one appends `environment/bootstrap.env` to `GITHUB_ENV` and does nothing else, both after the checkout of the code and before the sign-in
- **AND** the sign-in takes its provider from `env.WIF_PROVIDER` and its project from `env.SEED_PROJECT`, and no line of the file sets one of the names in `bootstrap.env`
- **AND** the file reads no repository variable (`vars.`)
- **AND** the file sets none of `GITHUB_REPOSITORY_ID`, `GITHUB_REPOSITORY_OWNER_ID` and `GITHUB_REPOSITORY_OWNER`
