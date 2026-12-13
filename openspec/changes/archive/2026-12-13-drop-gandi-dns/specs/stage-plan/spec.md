## MODIFIED Requirements

### Requirement: OpenTofu gets no GitHub or Gandi credential
OpenTofu SHALL get the placeholder `none` as every module's GitHub token,
whatever the environment held, and SHALL get no GitHub or Gandi credential from the environment.

#### Scenario: The token placeholders are set
- **WHEN** a valid run is made
- **THEN** OpenTofu gets `none`, and nothing else, as the token of each of the modules `repos`, `labels` and `planning`

#### Scenario: The environment can't replace a placeholder
- **WHEN** a valid run is made with GitHub and Gandi credentials in its environment: `ghs_example` as the `repos` module's token, `ghs_org` as another module's token, `ghs_ambient` and `gho_ambient` as GitHub tokens, and `example-pat` as a Gandi personal access token
- **THEN** OpenTofu still gets `none` as the `repos` module's token
- **AND** none of `ghs_example`, `ghs_org`, `ghs_ambient`, `gho_ambient` and `example-pat` reaches OpenTofu

