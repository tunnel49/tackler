## REMOVED Requirements

### Requirement: Stage 2 manages the configured rulesets
**Reason**: A configured ruleset may also hold the rules `deletion` and `update`, and more than loom-e2e's is configured.
**Migration**: Requirement "Stage 2 manages the rulesets in its configuration".

### Requirement: The live rulesets are taken over
**Reason**: loom's and temple's rulesets are taken over too.
**Migration**: Requirement "Live rulesets are imported and set to their configuration".

## ADDED Requirements

### Requirement: Stage 2 manages the rulesets in its configuration
For each ruleset that `config/github/rulesets.yaml` lists under a repository, the `repos` module of
stage 2 SHALL plan exactly one `github_repository_ruleset` of that repository, active, with the
listed name, branches, rules and required checks and nothing else, and no other ruleset.

#### Scenario: The repositories' rulesets are configured
- **WHEN** stage 2 is planned with `github-repo-settings`' test inputs, a stand-in GitHub provider and the repository's `config/github/rulesets.yaml`
- **THEN** exactly these rulesets are planned: `loom-main` of `loom-e2e`, `loom` and `temple`, for the default branch, and `backup` of `loom` and `temple`, for `refs/heads/backup/*`
- **AND** each `loom-main` holds no rule but its required checks: `ci` from the App `15368` for all three; `pr-title / pr-title` for `loom-e2e` and `temple` and `pr-title` for `loom`, from the same App; and `audit` from the App `6158538` for `loom` and `temple` only
- **AND** each `backup` holds the rules `deletion` and `update` and no required check

### Requirement: Live rulesets are imported and set to their configuration
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for each live ruleset
it takes over, with which one Apply takes it into the state and sets it to its configuration.

#### Scenario: The live rulesets are imported and left with their configuration
- **WHEN** stage 2's `repos` module is applied with Tackler's provider and the repository's `import` blocks against a fake GitHub API that holds the configured rulesets of `loom-e2e`, `loom` and `temple` as described, each with its bypass list
- **THEN** the plan imports each of them, reading exactly the described attributes, and agrees with the plan sealed from the descriptions
- **AND** it removes the rules `deletion`, `non_fast_forward`, `pull_request` and `required_linear_history` from each `loom-main`, and changes nothing else in any of them
- **AND** each live ruleset then holds only what is configured, with its bypass list unchanged
