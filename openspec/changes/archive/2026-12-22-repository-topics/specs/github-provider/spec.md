## ADDED Requirements

### Requirement: A repository's topics are set where configured
Where a `github_repository_settings` sets `topics`, applying SHALL give the repository exactly
those topics, and a change outside Tackler SHALL be written back with nothing else. The order
SHALL not matter. A refusal SHALL fail with GitHub's message. ("A topics configuration": a
settings configuration that also sets `topics` to `loom` and `factory`; on the fake
`tunnel49/tackler` has the topic `old`.)

#### Scenario: The topics are set with the other settings
- **WHEN** a topics configuration is planned and the plan applied
- **THEN** `tunnel49/tackler` has exactly the topics `loom` and `factory` and has `delete_branch_on_merge` on
- **AND** exactly two writes were made: one holding `delete_branch_on_merge` only and one holding the topics only

#### Scenario: A topic added outside Tackler is taken off
- **WHEN** a topics configuration is applied, `tunnel49/tackler` is given the topics `loom`, `factory` and `extra` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place, changing `topics` only
- **AND** exactly one write was made, holding the topics only, and they are `loom` and `factory` again

#### Scenario: Topics in another order are no change
- **WHEN** a topics configuration is applied, the fake GitHub API then answers with the same topics in the opposite order, and the configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: Configured without topics, a repository has none
- **WHEN** a topics configuration is applied, and then one whose `topics` is empty is applied in its place
- **THEN** `tunnel49/tackler` has no topic

#### Scenario: Refused topics fail with GitHub's message
- **WHEN** a settings configuration is applied, and a topics configuration is applied in its place while the fake GitHub API refuses writes with `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49/tackler` and holds `Resource not accessible by integration`

### Requirement: Topics Tackler doesn't manage are left as they are
Topics that aren't configured, or no longer configured, SHALL stay as they are on GitHub. Topics
the state doesn't record SHALL be planned without reading them.

#### Scenario: Topics added to recorded settings plan alike with and without GitHub
- **WHEN** a settings configuration is applied, `tunnel49/tackler` is given the topics `loom` and `factory` in the fake GitHub API, and a topics configuration is planned once from the state alone and once reading the live objects
- **THEN** both plans propose to update `github_repository_settings.tackler` in place, changing `topics` only

#### Scenario: Topics taken out of the configuration stay on GitHub
- **WHEN** a topics configuration is applied, and then a settings configuration is applied in its place
- **THEN** the second apply made no write, and `tunnel49/tackler` still has the topics `loom` and `factory`

## MODIFIED Requirements

### Requirement: A label is read first and only differences are written
A plan that reads the live objects SHALL compare each managed label with GitHub, and applying it
SHALL write only the attributes that differ, one label per request. Nothing SHALL be written
when the label already matches. No request SHALL use `PUT` or address a repository's whole set
of labels other than to create one label, except the two `PUT`s to the GitHub API that
`object-writes` allows: one ruleset by its ID, and one repository's topics.

#### Scenario: A matching label is left as it is
- **WHEN** a label configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A label changed outside Tackler is set back
- **WHEN** a label configuration is applied, `tackler:smoke` is recoloured to `ff0000` in the fake GitHub API, and the label configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_label.smoke` in place, changing `color` only
- **AND** exactly one write was made, to `tackler:smoke` only, holding the colour `0e8a16` and no other attribute, and the label's colour is `0e8a16` again

#### Scenario: A label deleted outside Tackler is created again
- **WHEN** a label configuration is applied, `tackler:smoke` is deleted in the fake GitHub API, and the label configuration is planned reading the live objects
- **THEN** the plan proposes to create `github_label.smoke`

#### Scenario: No write replaces a whole object
- **WHEN** any scenario of this spec runs
- **THEN** the fake GitHub API receives no `PUT` request during it but to one ruleset by its ID or to one repository's topics, and no write that names more than one label

### Requirement: The provider is Tackler's own and offers its eight resources only
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings`, `github_issue_type`,
`github_repository`, `github_project`, `github_project_status_options`,
`github_project_view` and `github_project_repository`, and no other resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers its eight resources only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly eight resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title`, `merge_commit_message`, `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_auto_merge`, `issue_creation_policy` and `topics`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, and `github_project_repository`, with the attributes `id`, `project` and `repository`
- **AND** it holds no data source
