## ADDED Requirements

### Requirement: Our Grafana reads the dashboards in weave
For each repository the configuration lists, an Apply of `3-weave` SHALL tell the Grafana of our stack to read dashboards from it, and SHALL do so
again when its address, branch, folder or title changes. The repository's configuration SHALL list exactly one, `weave`: the folder `grafana/`
on `main` of `https://github.com/tunnel49/weave`.

#### Scenario: The plan shows the repository Grafana reads
- **WHEN** the stage is planned with the repository's configuration
- **THEN** the plan sets up exactly one repository, `weave`, for the stack `1978734`, and names its address, branch and folder
