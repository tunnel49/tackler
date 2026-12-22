## MODIFIED Requirements

### Requirement: Each GitHub module holds only its own credential
In stage 2, every GitHub resource SHALL be in a module that is given exactly one GitHub provider
configuration, its own, whose token comes only from that module's token input. No GitHub
provider configuration SHALL be without a module's name (no default). The stage tests SHALL
fail on code that breaks this.

#### Scenario: The labels module holds only the labels credential
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** the module `labels` is given exactly one GitHub provider configuration, whose token is the input `token_labels` and whose owner is the input `owner`
- **AND** the module declares no provider configuration of its own, and no other module is given that configuration

#### Scenario: The repos module holds only the repos credential
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** the module `repos` is given exactly one GitHub provider configuration, whose token is the input `token_repos` and whose owner is the input `owner`
- **AND** the module declares no provider configuration of its own, and no other module is given that configuration

#### Scenario: The planning module holds only the planning credential
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** the module `planning` is given exactly one GitHub provider configuration, whose token is the input `token_planning` and whose owner is the input `owner`
- **AND** the module declares no provider configuration of its own, and no other module is given that configuration

#### Scenario: Stage 2 has no default GitHub provider configuration
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** every GitHub provider configuration has an alias, which names the module it is given to

#### Scenario: Code that would borrow a credential fails the check
- **WHEN** the stage tests check copies of `tofu/2-workloads/` with, in turn, a `github_label` resource in the stage's own code outside any module, a module with a `github_label` resource called without a provider configuration, a GitHub provider configuration without an alias, and the labels configuration's token set to the input `token_repos`
- **THEN** each time the check fails, naming the planted resource, module or configuration

#### Scenario: The projects' module holds no GitHub credential
- **WHEN** the code under `tofu/2-project-factory/` is read, its modules included
- **THEN** the module that makes the unit projects is given no GitHub provider configuration and declares no GitHub resource, and no GitHub module is given a Google provider configuration of its own
