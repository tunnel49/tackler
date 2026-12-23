# github-rulesets Specification

## Purpose

Stage `2-github`'s rulesets: `config/github/rulesets.yaml` lists the rulesets a repository has of
its own, on top of the organization's, and stage 2 keeps them so through Tackler's own provider;
and how the live ones, made by loom's repo-setup, are taken over.

## Requirements

### Requirement: Stage 2 manages the configured rulesets
For each ruleset that `config/github/rulesets.yaml` lists under a repository, the `repos` module of
stage 2 SHALL plan exactly one `github_repository_ruleset` of that repository, active, with the
listed name, branches and required checks and no other rule, and no other ruleset.

#### Scenario: Only loom-e2e's ruleset is configured
- **WHEN** stage 2 is planned with `github-repo-settings`' test inputs, a stand-in GitHub provider and the repository's `config/github/rulesets.yaml`
- **THEN** exactly one ruleset is planned: `loom-main` of `loom-e2e`, for the default branch
- **AND** it requires the checks `ci` and `pr-title / pr-title`, each from the App `15368`, and no `audit`, and holds no other rule

### Requirement: The live rulesets are taken over
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for each live ruleset
it takes over, with which one Apply takes it into the state and sets it to its configuration.

#### Scenario: loom-e2e's ruleset is imported and left with its required checks
- **WHEN** stage 2's `repos` module is applied with Tackler's provider and the repository's `import` blocks against a fake GitHub API whose `tunnel49/loom-e2e` holds the ruleset `loom-main` as described, with its bypass list
- **THEN** the plan imports the ruleset, reading exactly the described attributes, agrees with the plan sealed from the description, and removes the rules `deletion`, `non_fast_forward`, `pull_request` and `required_linear_history` only
- **AND** the live ruleset then holds only the required checks `ci` and `pr-title / pr-title`, with its bypass list unchanged
