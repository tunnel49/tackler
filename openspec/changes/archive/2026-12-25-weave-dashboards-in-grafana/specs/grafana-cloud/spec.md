## ADDED Requirements

### Requirement: Our Grafana reads the dashboards in weave
For each repository the configuration lists, an Apply of `3-weave` SHALL tell the Grafana of our stack to read dashboards from it, and SHALL do so
again when its address, branch, folder or title changes. The repository's configuration SHALL list exactly one, `weave`: the folder `grafana/`
on `main` of `https://github.com/tunnel49/weave`.

#### Scenario: The plan shows the repository Grafana reads
- **WHEN** the stage is planned with the repository's configuration
- **THEN** the plan sets up exactly one repository, `weave`, for the stack `1978734`, and names its address, branch and folder

## MODIFIED Requirements

### Requirement: Loom's builds may only write traces to our stack
The repository's configuration SHALL give Grafana Cloud exactly one access policy, `loom-builds`, for our stack `tunnel49` alone (its ID is
`1978734`), in the stack's region `prod-eu-west-4`, with the scope `traces:write` alone.

#### Scenario: The access policy of Loom's builds
- **WHEN** the stage `3-weave` is applied with the repository's configuration and a stand-in provider
- **THEN** exactly one access policy is made, `loom-builds`, in the region `prod-eu-west-4`, for the stack `1978734` alone, with the scope
  `traces:write` alone
