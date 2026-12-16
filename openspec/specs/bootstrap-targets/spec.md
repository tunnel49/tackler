# bootstrap-targets Specification

## Purpose

Which of stage 0's objects a first run creates on an organization that has only the seed
project, billing and the operator's access, as named in `tofu/0-bootstrap/bootstrap.targets`,
and what that set must hold so that Plan and Apply of stage 0 can take over from there.

## Requirements

### Requirement: Stage 0 names its bootstrap set in a committed file
Stage 0 SHALL name the objects its first run creates in the committed file
`tofu/0-bootstrap/bootstrap.targets`, one resource address per line, in the form OpenTofu reads
with `-target-file`. Every address SHALL name a resource stage 0 declares.

#### Scenario: Every entry names a resource of stage 0
- **WHEN** `tofu/0-bootstrap/bootstrap.targets` and the code under `tofu/0-bootstrap/` are read
- **THEN** the file holds at least one address, and every address names a resource that the code declares

#### Scenario: An entry that names nothing is refused
- **WHEN** the stage tests run on a copy of stage 0 whose `bootstrap.targets` holds an address of a resource stage 0 does not declare
- **THEN** the check fails naming that address

### Requirement: The bootstrap set lets Plan run stage 0
Planning and applying stage 0 limited to the bootstrap set SHALL create everything Plan of
stage 0 needs: the identity pool and its provider, the state bucket, the key ring, every key
whose name stage 0 takes from the ring (the three state keys and the four App keys, each with
its `tackler-role` label), the three read-only identities, the `plan` environment's access, and
each read-only identity's access to its own state.

#### Scenario: Plan's identities and access are in the bootstrap set
- **WHEN** stage 0 is planned and applied with stand-in providers and the test inputs, limited to the addresses in `bootstrap.targets`
- **THEN** the identity pool `github`, its provider `tackler`, the state bucket and the key ring are created
- **AND** the `plan` environment of the test repository may act as `tackler-bootstrap-ro`, `tackler-resman-ro` and `tackler-workloads-ro`, and holds `tacklerKeyLister` on the key ring
- **AND** each read-only identity may read the objects under its own stage's prefix in the state bucket and encrypt and decrypt with its own stage's state key

#### Scenario: Plan finds every key stage 0 names
- **WHEN** stage 0 is planned and applied with stand-in providers and the test inputs, limited to the addresses in `bootstrap.targets`
- **THEN** the three state keys are created, labelled `tackler-role=state-0-bootstrap`, `tackler-role=state-1-resman` and `tackler-role=state-2-workloads`
- **AND** the four App keys are created, labelled `tackler-role=app-readonly`, `tackler-role=app-repos`, `tackler-role=app-labels` and `tackler-role=app-planning`

### Requirement: The bootstrap set lets Apply run stage 0
Planning and applying stage 0 limited to the bootstrap set SHALL create everything Apply of
stage 0 needs to apply the rest of stage 0: approved Apply runs acting as the read-write
identities and listing the key ring, each read-write identity's access to its own state, and
every role the org-setup dataset (`config/gcp/org-setup/`) gives `tackler-bootstrap-rw`
(in the seed project, organization and billing account files).

#### Scenario: Approved Apply runs act as the read-write identities and find the keys
- **WHEN** stage 0 is planned and applied with stand-in providers and the test inputs, limited to the addresses in `bootstrap.targets`
- **THEN** approved runs of the `apply` environment may act as `tackler-bootstrap-rw`, `tackler-resman-rw` and `tackler-workloads-rw` and may list the key ring
- **AND** each read-write identity may read, write and delete the objects under its own stage's prefix and encrypt and decrypt with its own stage's state key

#### Scenario: The bootstrap read-write identity gets its configured roles
- **WHEN** stage 0 is planned and applied with stand-in providers, the test inputs and a configuration whose seed project, organization and billing account files each give `$iam_principals:service_accounts/iac-0/tackler-bootstrap-rw` one role, limited to the addresses in `bootstrap.targets`
- **THEN** `tackler-bootstrap-rw` holds each of those three roles on the object the test inputs name

### Requirement: The bootstrap set turns on the APIs it needs
Planning and applying stage 0 limited to the bootstrap set SHALL turn on, in the seed project,
every API that stage 0's objects use, so that the first run works where they are off.

#### Scenario: The seed project's APIs are in the bootstrap set
- **WHEN** stage 0 is planned and applied with stand-in providers and the test inputs, limited to the addresses in `bootstrap.targets`
- **THEN** every API that stage 0 turns on in the seed project is turned on

### Requirement: The bootstrap set is marked as stage 0's
Every object the bootstrap set creates that takes labels SHALL carry the labels stage 0's code
gives it, exactly as a full plan of stage 0 would.

#### Scenario: Created objects carry stage 0's labels
- **WHEN** stage 0 is planned and applied with stand-in providers and the test inputs, limited to the addresses in `bootstrap.targets`
- **THEN** every created object that takes labels carries `managed-by=tackler` and `tackler-stage=0-bootstrap`
- **AND** the state bucket carries `tackler-role=state` and each key its `tackler-role` label

### Requirement: The bootstrap set keeps stage 0's configuration check
A plan of stage 0 limited to the bootstrap set SHALL refuse a configuration that gives a
read-only identity, or a name that is not one of Tackler's identities, a role, as a full plan
does, and SHALL then plan nothing.

#### Scenario: A role for a read-only identity is refused in a limited plan
- **WHEN** stage 0 is planned with stand-in providers, limited to the addresses in `bootstrap.targets`, with a configuration giving `bootstrap-ro` a role on the seed project
- **THEN** the plan fails with a message that names `bootstrap-ro`, and nothing is planned

### Requirement: The bootstrap set holds none of the organization baseline
No address in `bootstrap.targets` SHALL name an object of the organization baseline (spec
`organization-baseline`): it comes with stage 0's first ordinary Apply. A plan limited to the
bootstrap set SHALL need no alert address.

#### Scenario: The first run makes none of the baseline
- **WHEN** stage 0 is planned and applied with stand-in providers and the test inputs, limited to the addresses in `bootstrap.targets`
- **THEN** no folder `foundation`, organization policy, logs project, log bucket, organization sink, dataset, essential contact or grant to a configured group is created

#### Scenario: The first run needs no alert address
- **WHEN** stage 0 is planned with stand-in providers and the test inputs but without the alert address, limited to the addresses in `bootstrap.targets`
- **THEN** the plan succeeds
