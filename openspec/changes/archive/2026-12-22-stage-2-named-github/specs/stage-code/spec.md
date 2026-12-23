## MODIFIED Requirements

### Requirement: Each GitHub module holds only its own credential
In stage 2, every GitHub resource SHALL be in a module that is given exactly one GitHub provider
configuration, its own, whose token comes only from that module's token input. No GitHub
provider configuration SHALL be without a module's name (no default). The stage tests SHALL
fail on code that breaks this.

#### Scenario: The labels module holds only the labels credential
- **WHEN** the code under `tofu/2-github/` is read
- **THEN** the module `labels` is given exactly one GitHub provider configuration, whose token is the input `token_labels` and whose owner is the input `owner`
- **AND** the module declares no provider configuration of its own, and no other module is given that configuration

#### Scenario: The repos module holds only the repos credential
- **WHEN** the code under `tofu/2-github/` is read
- **THEN** the module `repos` is given exactly one GitHub provider configuration, whose token is the input `token_repos` and whose owner is the input `owner`
- **AND** the module declares no provider configuration of its own, and no other module is given that configuration

#### Scenario: The planning module holds only the planning credential
- **WHEN** the code under `tofu/2-github/` is read
- **THEN** the module `planning` is given exactly one GitHub provider configuration, whose token is the input `token_planning` and whose owner is the input `owner`
- **AND** the module declares no provider configuration of its own, and no other module is given that configuration

#### Scenario: Stage 2 has no default GitHub provider configuration
- **WHEN** the code under `tofu/2-github/` is read
- **THEN** every GitHub provider configuration has an alias, which names the module it is given to

#### Scenario: Code that would borrow a credential fails the check
- **WHEN** the stage tests check copies of `tofu/2-github/` with, in turn, a `github_label` resource in the stage's own code outside any module, a module with a `github_label` resource called without a provider configuration, a GitHub provider configuration without an alias, and the labels configuration's token set to the input `token_repos`
- **THEN** each time the check fails, naming the planted resource, module or configuration

#### Scenario: The projects' module holds no GitHub credential
- **WHEN** the code under `tofu/2-project-factory/` is read, its modules included
- **THEN** the module that makes the unit projects is given no GitHub provider configuration and declares no GitHub resource, and no GitHub module is given a Google provider configuration of its own

### Requirement: Module tokens are ephemeral inputs
Every token input of stage 2 SHALL be ephemeral and sensitive, so no token is kept in a saved
plan or in the state.

#### Scenario: The labels token is ephemeral
- **WHEN** the code under `tofu/2-github/` is read
- **THEN** the input `token_labels` is declared with `ephemeral = true` and `sensitive = true`, and so is every other input whose name starts with `token_`

### Requirement: A state key the inputs don't name gets a kept random name
Stage 0 SHALL keep in its state one name for each stage's state key, `t49-` and six lowercase
letters or digits, made once. A state key the inputs don't name (a stage added after the
bootstrap run, whose key isn't on the key ring yet) SHALL take that name; a key the inputs name
keeps the inputs' name. `state_keys` SHALL name stage 0's own key and no stage that doesn't exist.

#### Scenario: A state key the inputs don't name is named anew
- **WHEN** stage 0 is applied with stand-in providers and the test inputs but no state key name for `2-github`, then planned again the same way
- **THEN** the state key of `2-github` is named `t49-` and six lowercase letters or digits, labelled `tackler-role=state-2-github`
- **AND** a second plan keeps that name

#### Scenario: Stage 0's own key must be named
- **WHEN** stage 0 is planned with the test inputs but no state key name for `0-org-setup`, and again with a name for a stage `3-nothing` that doesn't exist
- **THEN** the plan fails naming `state_keys`, and nothing is planned
