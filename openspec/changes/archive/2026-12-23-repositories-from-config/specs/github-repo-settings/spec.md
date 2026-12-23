## ADDED Requirements

### Requirement: Stage 2 creates the repositories configured to be created
For each repository that `config/github/repos.yaml` lists with `create`, the `repos` module of
stage 2 SHALL plan exactly one `github_repository` with the listed visibility and template, and
SHALL create it before its settings and rulesets, in the same apply. It SHALL plan no other
repository: one listed without `create` has to exist already.

#### Scenario: Only the repositories with create are planned to be created
- **WHEN** stage 2 is planned with the test inputs and a configuration that lists `tackler` without `create`, `heddle` with `create` public from the template `loom-template`, and `shuttle` with `create` private and no template
- **THEN** exactly two repositories are planned: `heddle`, public, from `loom-template`, and `shuttle`, private, with no template
- **AND** the settings of all three are planned

#### Scenario: A new repository gets its settings and rulesets in the same apply
- **WHEN** stage 2's `repos` module is applied with Tackler's provider and that configuration, with a ruleset `loom-main` for `heddle`, against a fake GitHub API in which `tunnel49/tackler` and the template `tunnel49/loom-template` exist
- **THEN** `tunnel49/heddle` exists, generated from `tunnel49/loom-template`, and `tunnel49/shuttle` exists, private, with a README
- **AND** both have their configured settings, and `heddle` has the ruleset `loom-main` only
