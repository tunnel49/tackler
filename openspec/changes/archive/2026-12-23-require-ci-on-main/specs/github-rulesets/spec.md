## MODIFIED Requirements

### Requirement: Stage 2 manages the rulesets in its configuration
For each ruleset that `config/github/rulesets.yaml` lists under a repository, the `repos` module of
stage 2 SHALL plan exactly one `github_repository_ruleset` of that repository, active, with the
listed name, branches, rules, required checks and need for an up-to-date branch and nothing else,
and no other ruleset.

#### Scenario: The repositories' rulesets are configured
- **WHEN** stage 2 is planned with `github-repo-settings`' test inputs, a stand-in GitHub provider and the repository's `config/github/rulesets.yaml`
- **THEN** exactly these rulesets are planned: `main` of `tackler` and `loom-main` of `loom-e2e`, `loom` and `temple`, for the default branch, and `backup` of `loom` and `temple`, for `refs/heads/backup/*`
- **AND** each of those for a default branch holds no rule but its required checks: `ci` from the App `15368` for all four; `plan` for `tackler` only; `pr-title / pr-title` for `tackler`, `loom-e2e` and `temple` and `pr-title` for `loom`, from the same App; and `audit` from the App `6158538` for `loom` and `temple` only
- **AND** only `tackler`'s requires an up-to-date branch
- **AND** each `backup` holds the rules `deletion` and `update` and no required check
