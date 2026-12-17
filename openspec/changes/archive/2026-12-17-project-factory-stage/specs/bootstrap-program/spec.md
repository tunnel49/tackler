## MODIFIED Requirements

### Requirement: The new-organization run starts the other stages' states
Before it says the organization is set up, the new-organization run SHALL make sure stages
`1-resman`, `2-project-factory` and `2-workloads` each have a state at `<stage>/default.tfstate` in the state bucket,
encrypted with the key labelled `tackler-role=state-<stage>` and readable with that key alone, as
Plan reads it. It SHALL create a missing one as an empty state, without that stage's code.

#### Scenario: A new organization's run starts both states
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization, from a clone with no `tofu/1-resman/`, no `tofu/2-project-factory/` and no `tofu/2-workloads/`
- **THEN** afterwards `gs://<bucket>/1-resman/default.tfstate`, `gs://<bucket>/2-project-factory/default.tfstate` and `gs://<bucket>/2-workloads/default.tfstate` exist and hold no resource
- **AND** each was written by OpenTofu with the encryption Plan gives that stage: the key labelled `tackler-role=state-<stage>` of its own stage, enforced, with no other method and no fallback
- **AND** each was then read back with that encryption alone, before the run said the organization is set up

#### Scenario: Each state uses its own stage's key only
- **WHEN** the new-organization run starts the states of `1-resman`, `2-project-factory` and `2-workloads`
- **THEN** no OpenTofu call that writes or reads one of them is given the key of stage `0-bootstrap` or of another stage, or the local state's passphrase


### Requirement: The new-organization run picks opaque names once and keeps them
The new-organization run SHALL name the key ring, each state key and each App key `t49-<6>`
and the state bucket `t49-tackler-state-<6>` (lowercase letters and digits), all different,
chosen at random by its first preview or run on a seed project and kept for every later one there.

#### Scenario: The names are opaque and all different
- **WHEN** the new-organization run previews a new organization
- **THEN** it prints the names it will use: a key ring, four state keys and four App keys each `t49-` and six lowercase letters or digits, and a bucket `t49-tackler-state-` and six
- **AND** no two of them are the same

#### Scenario: A run uses the names its preview showed
- **WHEN** the new-organization run previews a new organization and then runs without `PLAN=1`
- **THEN** the run gives stage 0 the same key ring, key and bucket names the preview printed

#### Scenario: Another seed project gets its own names
- **WHEN** the new-organization run previews one seed project, then another
- **THEN** the second preview's names are not the first one's

