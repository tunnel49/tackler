## MODIFIED Requirements

### Requirement: Stage 2 is planned without GitHub
Stage 2 SHALL plan its labels from the configuration and the state alone with Tackler's own
provider, with the placeholder token `none`, sending no request to GitHub.

#### Scenario: Stage 2 is planned with Tackler's provider and no network
- **WHEN** stage 2 is initialised with Tackler's provider built from this repository and a stand-in Google provider handing on the unit `weave`, and planned with the test inputs and `none` as the `repos` module's token, the repository's `config/github/labels.yaml`, `config/github/repos.yaml` and `config/gcp/project-factory/`, an empty state and refresh off, with every network proxy pointing at a closed port and `GITHUB_API_URL` naming the fake GitHub API
- **THEN** the plan succeeds and proposes creating the labels that `config/github/labels.yaml` lists, the repositories to create and the repository settings that `config/github/repos.yaml` lists, the projects that `config/github/projects.yaml` lists with their Status options, fields and views, the issue types and issue fields that `config/github/issues.yaml` lists, and nothing else
- **AND** the fake GitHub API received no request
