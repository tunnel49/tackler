## MODIFIED Requirements

### Requirement: Stage 2 manages the rulesets in its configuration
For each ruleset that `config/github/rulesets.yaml` lists under a repository, the `repos` module of
stage 2 SHALL plan exactly one `github_repository_ruleset` of that repository, active, with the
listed name, branches, rules, required checks, need for an up-to-date branch and merge queue and
nothing else, and no other ruleset.

#### Scenario: The repositories' rulesets are configured
- **WHEN** stage 2 is planned with `github-repo-settings`' test inputs, a stand-in GitHub provider and the repository's `config/github/rulesets.yaml`
- **THEN** exactly these rulesets are planned: `main` of `tackler` and `weave` and `loom-main` of `loom-e2e`, `loom`, `temple` and `dialekt`, for the default branch, and `backup` of `loom` and `temple`, for `refs/heads/backup/*`
- **AND** each of those for a default branch holds no rule but its required checks, and `loom`'s a merge queue: `ci` from the App `15368` for all; `plan` for `tackler` only; and `pr-title / pr-title` for `tackler`, `loom-e2e`, `temple`, `dialekt` and `weave` and `pr-title` for `loom`, from the same App
- **AND** only `tackler`'s requires an up-to-date branch
- **AND** only `loom`'s has a merge queue, which squashes (`SQUASH`), has every queued pull request pass the checks itself (`ALLGREEN`), tests and merges at most 5 at a time, merges from 1 without waiting for more, and gives up on checks after 30 minutes
- **AND** each `backup` holds the rules `deletion` and `update` and no required check
