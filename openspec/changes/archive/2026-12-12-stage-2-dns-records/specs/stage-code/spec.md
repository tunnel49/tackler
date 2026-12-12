## ADDED Requirements

### Requirement: The dns module holds only the Gandi credential
In stage 2, every Gandi resource SHALL be in the module `dns`, which is given exactly one Gandi
provider configuration, aliased `dns`, whose token comes only from the input `token_gandi`, and
no other provider configuration. No Gandi provider configuration SHALL be without that alias,
and no other module SHALL be given it. The stage tests SHALL fail on code that breaks this.

#### Scenario: The dns module holds only the Gandi credential
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** the module `dns` is given exactly one provider configuration, the Gandi one aliased `dns`, whose personal access token is the input `token_gandi`
- **AND** the module declares no provider configuration of its own and no GitHub or Google resource, and no other module is given the Gandi configuration

#### Scenario: Stage 2 has no default Gandi provider configuration
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** exactly one Gandi provider configuration is declared, and it has the alias `dns`

#### Scenario: Code that would borrow the Gandi credential fails the check
- **WHEN** the stage tests check copies of `tofu/2-workloads/` with, in turn, a `gandi_livedns_record` resource in the stage's own code outside any module, the module `labels` also given the Gandi configuration, a Gandi provider configuration without an alias, and the Gandi configuration's token set to the input `token_labels`
- **THEN** each time the check fails, naming the planted resource, module or configuration
