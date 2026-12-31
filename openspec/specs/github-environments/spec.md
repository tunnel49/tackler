# github-environments Specification

## Purpose

Stage `2-github`'s environments: `config/github/environments.yaml` lists the environments of a repository that Tackler
manages, and stage 2 keeps them so through Tackler's own provider; and how the live ones, made by hand, are taken over.

## Requirements

### Requirement: Stage 2 manages the environments in its configuration
For each environment that `config/github/environments.yaml` lists under a repository, the `repos` module of stage 2 SHALL
plan exactly one `github_repository_environment` of that repository, with the listed name, reviewers, branches and
settings, and no other environment.

#### Scenario: The repositories' environments are configured
- **WHEN** stage 2 is planned with `github-repo-settings`' test inputs, a stand-in GitHub provider and the repository's `config/github/environments.yaml`
- **THEN** exactly these environments are planned: `plan`, `apply` and `app-import` of `tackler`, and `repo-setup`, `planning`, `readonly`, `github-pages`, `prepare`, `act`, `finalize` and `build` of `loom`
- **AND** every branch may use `plan`, and only `main` the others

#### Scenario: An environment with a setting left out is refused
- **WHEN** stage 2 is planned as above with a configuration whose environment has no `admins_can_bypass`, and in turn no `reviewers`, no `prevent_self_review` and no `branches`
- **THEN** each plan fails with a message that names the setting left out

### Requirement: Live environments are imported
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for each live environment it takes over,
with which one Apply takes it into the state. It SHALL leave each as it is, except loom's `prepare`, `act`, `finalize` and
`build`, which the same Apply limits to `main`.

#### Scenario: The live environments are imported unchanged
- **WHEN** stage 2's `repos` module is applied with Tackler's provider and the repository's `import` blocks against a fake GitHub API that holds the described environments
- **THEN** the plan imports each of them, reading exactly the described attributes, and agrees with the plan sealed from the descriptions
- **AND** no write is made to an environment other than loom's `prepare`, `act`, `finalize` and `build`

#### Scenario: Loom's open environments are limited to main
- **WHEN** the module is applied as above, with `prepare`, `act`, `finalize` and `build` of `loom` open to every branch
- **THEN** the plan changes only the branches of each of these four, and afterwards only `main` may use them, their other settings unchanged
