## ADDED Requirements

### Requirement: The new-organization run applies the whole of stage 0's own code
Without `PLAN=1`, the new-organization run SHALL plan the whole of stage 0's code from the clone
it runs in, limited to no address, with its settings (the alert address among them), the seed
project's number and its names as stage 0's inputs, print that plan and apply exactly it.

#### Scenario: Stage 0 is applied whole
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization
- **THEN** it plans stage 0 with no target, giving it the settings, the alert address, the seed project's number read from Google Cloud and the names it picked
- **AND** it prints that plan and applies that saved plan, not a new one

#### Scenario: A failed apply stops it before the state moves
- **WHEN** applying stage 0 fails during the new-organization run
- **THEN** it exits non-zero naming the step, moves no state, and keeps the local state and passphrase

### Requirement: The alert address is never printed
The new-organization run SHALL pass the alert address to stage 0 only as an input in OpenTofu's
environment, never as an argument, and SHALL never print it.

#### Scenario: The alert address stays out of the output and the arguments
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization
- **THEN** no output of the run holds the alert address, and no call's argument holds it

## MODIFIED Requirements

### Requirement: A new organization's run needs its settings
The new-organization run SHALL need `PROJECT`, `ORG`, `BILLING`, `REPO_ID`, `OWNER_ID` (these
two digits only) and `ALERT_EMAIL` (the essential contacts' address), and SHALL take `REPO` as `tunnel49/tackler` when it is not set. When one is
missing or malformed, it SHALL exit non-zero naming each, before any call or download.

#### Scenario: Missing settings stop it before any call
- **WHEN** the new-organization run starts without `REPO_ID`, `OWNER_ID` and `ALERT_EMAIL`
- **THEN** it exits non-zero naming all three, calls neither `gcloud` nor `tofu` and downloads nothing

#### Scenario: A repository ID that is not digits stops it
- **WHEN** the new-organization run starts with `REPO_ID` set to `tunnel49/tackler`
- **THEN** it exits non-zero naming `REPO_ID`, and calls nothing

### Requirement: The new-organization preview shows the run and changes nothing
With `PLAN=1`, the new-organization run SHALL print the names, the plan of the whole of
stage 0, the bucket and key the state will move to, the stages whose state a run would
start, and the repository variables. It SHALL apply nothing, move no state, start no stage's
state, make no changing `gcloud` call and leave no local state.

#### Scenario: The preview shows the plan and applies nothing
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints the plan of the whole of stage 0, limited to no address, the bucket `gs://<bucket>/0-bootstrap/` and the key labelled `tackler-role=state-0-bootstrap` the state will move to, and the repository variables
- **AND** it exits 0, runs no `tofu apply` and no state migration, makes no `gcloud` call that changes anything, and leaves no local state

#### Scenario: The preview names the states a run would start
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints that a run would start the states `gs://<bucket>/1-resman/` and `gs://<bucket>/2-workloads/`, each with the key labelled `tackler-role=state-<stage>` of its stage
- **AND** it makes no OpenTofu call with the backend of `1-resman` or `2-workloads`

#### Scenario: The preview of a picked-up run names only the missing states
- **WHEN** the new-organization run starts with `PLAN=1` where stage 0's state is in the bucket, `gs://<bucket>/1-resman/default.tfstate` exists and `gs://<bucket>/2-workloads/default.tfstate` does not
- **THEN** it prints that a run would start the state of `2-workloads` only, and starts none

### Requirement: A stopped run is picked up by running it again
Run again on a seed project where its own run is under way, the new-organization run SHALL
reuse the kept names, passphrase and local state, skip the check for Tackler's objects, and
continue from where it stopped. It SHALL never overwrite a state already in the bucket.

#### Scenario: A run stopped after the apply is picked up
- **WHEN** the new-organization run runs again after a run that applied stage 0 and stopped before the state moved
- **THEN** it does not refuse the objects that run created, plans and applies the whole of stage 0 from the kept local state, moves the state into the bucket and prints the repository variables

#### Scenario: The preview of a stopped run shows what is left
- **WHEN** the new-organization run starts with `PLAN=1` after a run that applied stage 0 and stopped before the state moved
- **THEN** it prints the plan of the whole of stage 0 from the kept local state and says the state is still to move into the bucket, and changes nothing

#### Scenario: A state already in the bucket is never overwritten
- **WHEN** the new-organization run runs again after a run that moved the state into the bucket but stopped before removing the local state
- **THEN** it applies nothing and moves no state, reads the state in the bucket with the state key alone, removes the local state and passphrase and prints the repository variables

#### Scenario: A finished run changes nothing
- **WHEN** the new-organization run runs again, with `PLAN=1` or without, after a run that finished
- **THEN** it says the organization is set up, prints the repository variables, exits 0 and makes no `tofu` call and no changing `gcloud` call

#### Scenario: A local state without its passphrase stops it
- **WHEN** the new-organization run runs again where the kept local state exists but its passphrase does not
- **THEN** it exits non-zero naming the missing passphrase, and makes no `tofu` call and changes nothing

## REMOVED Requirements

### Requirement: The new-organization run applies stage 0's own code limited to the bootstrap set
**Reason**: The run applies the whole of stage 0 (tackler#155).
**Migration**: "The new-organization run applies the whole of stage 0's own code".
