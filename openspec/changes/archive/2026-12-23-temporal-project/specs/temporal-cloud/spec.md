## ADDED Requirements

### Requirement: Weave's namespaces are in weave's own project at Temporal
Every namespace SHALL be made in the Temporal project `config/weave/temporal.yaml` names by its ID. A plan SHALL fail when the file names none, so that no namespace ends up in the account's default project, which Tackler's account can't reach.

#### Scenario: The namespace is in the project
- **WHEN** the stage is applied with the repository's configuration
- **THEN** the namespace `loom` is made in the project whose ID the configuration gives

#### Scenario: A namespace without a project
- **WHEN** the stage is planned with the project's ID taken out of `config/weave/temporal.yaml`
- **THEN** the plan fails with a message that names `project_id`
