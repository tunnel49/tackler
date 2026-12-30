# github-rulesets Specification

## Purpose

Stage `2-github`'s rulesets: `config/github/rulesets.yaml` lists the rulesets a repository has of
its own, on top of the organization's, and stage 2 keeps them so through Tackler's own provider;
and how the live ones, made by loom's repo-setup, are taken over.

## Requirements

### Requirement: Stage 2 manages the rulesets in its configuration
For each ruleset that `config/github/rulesets.yaml` lists under a repository, the `repos` module of
stage 2 SHALL plan exactly one `github_repository_ruleset` of that repository, active, with the
listed name, branches, rules, required checks, need for an up-to-date branch and merge queue and
nothing else, and no other ruleset.

#### Scenario: The repositories' rulesets are configured
- **WHEN** stage 2 is planned with `github-repo-settings`' test inputs, a stand-in GitHub provider and the repository's `config/github/rulesets.yaml`
- **THEN** exactly these rulesets are planned: `main` of `tackler`, `weave`, `starling` and `samples` and `loom-main` of `loom-e2e`, `loom`, `temple` and `dialekt`, for the default branch, and `backup` of `loom` and `temple`, for `refs/heads/backup/*`
- **AND** each of those for a default branch holds no rule but its required checks and merge queue: `ci` from the App `15368` for all but `weave`, `starling` and `samples`, which don't require it; `plan` for `tackler` only; and `pr-title / pr-title` for `tackler`, `loom-e2e`, `temple`, `dialekt` and `weave` and `pr-title` for `loom`, from the same App
- **AND** none requires an up-to-date branch
- **AND** each of those for a default branch has the same merge queue, which squashes (`SQUASH`), has every queued pull request pass the checks itself (`ALLGREEN`), tests and merges at most 5 at a time, merges from 1 without waiting for more, and gives up on checks after 30 minutes
- **AND** each `backup` holds the rules `deletion` and `update` and no required check

### Requirement: Live rulesets are imported and set to their configuration
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for each live ruleset
it takes over, with which one Apply takes it into the state and sets it to its configuration.

#### Scenario: The live rulesets are imported and left with their configuration
- **WHEN** stage 2's `repos` module is applied with Tackler's provider and the repository's `import` blocks against a fake GitHub API that holds the configured rulesets of `loom-e2e`, `loom` and `temple` as described, each with its bypass list
- **THEN** the plan imports each of them, reading exactly the described attributes, and agrees with the plan sealed from the descriptions
- **AND** it removes the rules `deletion`, `non_fast_forward`, `pull_request` and `required_linear_history` from each `loom-main` and the required check `audit` from `loom`'s and `temple`'s, adds the merge queue to each `loom-main`, and changes nothing else in any of them
- **AND** each live ruleset then holds only what is configured, with its bypass list unchanged
