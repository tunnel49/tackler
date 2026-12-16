## MODIFIED Requirements

### Requirement: Stage 2 plans repository settings without GitHub
Stage 2 SHALL plan its repository settings from the configuration and the state alone with
Tackler's own provider, with the placeholder token `none`, sending no request to GitHub.

#### Scenario: Repository settings are planned with no request to GitHub
- **WHEN** stage 2 is initialised with Tackler's provider built from this repository and a stand-in Google provider handing on the unit `weave`, and planned with the test inputs, the repository's `config/github/repos.yaml`, `config/github/labels.yaml` and `config/gcp/project-factory/`, an empty state and refresh off, with every network proxy pointing at a closed port and `GITHUB_API_URL` naming the fake GitHub API
- **THEN** the plan succeeds and proposes creating the settings of `tackler`, `loom` and `temple`, each with `delete_branch_on_merge` true
- **AND** the fake GitHub API received no request
