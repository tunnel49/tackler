## REMOVED Requirements

### Requirement: The new-organization run prints the repository variables
**Reason**: The values are committed instead of set as repository variables.

**Migration**: Commit the printed lines as `config/gcp/bootstrap.env`.

## ADDED Requirements

### Requirement: The new-organization run prints the settings to commit
At the end of a run that finished, and of a preview, the new-organization run SHALL print the whole
content of `config/gcp/bootstrap.env`, one `<NAME>=<value>` per line: `WIF_PROVIDER`, `SEED_PROJECT`, `SEED_PROJECT_NUMBER`, `STATE_BUCKET`, `KEYRING`, `ORG_ID` and `BILLING_ACCOUNT`, in that order. It SHALL print no
secret.

#### Scenario: The settings match what was created
- **WHEN** the new-organization run finishes on a new organization whose seed project `t49-abc123` has the number `123456789012`
- **THEN** it prints, one line after the other, `WIF_PROVIDER=projects/123456789012/locations/global/workloadIdentityPools/github/providers/tackler`, `SEED_PROJECT=t49-abc123`, `SEED_PROJECT_NUMBER=123456789012`, `STATE_BUCKET=` and the bucket's name, `KEYRING=projects/t49-abc123/locations/europe-north1/keyRings/<ring>`, `ORG_ID=` and `ORG`, and `BILLING_ACCOUNT=` and `BILLING`
- **AND** its output holds neither the passphrase nor an access token

#### Scenario: The committed settings are the ones the run prints
- **WHEN** the repository's `config/gcp/bootstrap.env` is read
- **THEN** it sets exactly the names the run prints, in the same order, and nothing else
- **AND** its `WIF_PROVIDER` is in the project with its `SEED_PROJECT_NUMBER`, and its `KEYRING` in its `SEED_PROJECT`

## MODIFIED Requirements

### Requirement: The new-organization preview shows the run and changes nothing
With `PLAN=1`, the new-organization run SHALL print the names, the plan of the whole of
stage 0, the place (a bucket not made yet by its label) and key the state will move to, the stages whose state a run would
start, and the settings to commit. It SHALL apply nothing, move no state, start no stage's
state, make no changing `gcloud` call and leave no local state.

#### Scenario: The preview shows the plan and applies nothing
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints the plan of the whole of stage 0, limited to no address, the place `0-org-setup/` in the bucket labelled `tackler-role=iac-org-state` and the key labelled `tackler-role=state-0-org-setup` the state will move to, and the settings to commit
- **AND** it exits 0, runs no `tofu apply` and no state migration, makes no `gcloud` call that changes anything, and leaves no local state

#### Scenario: The preview names the states a run would start
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints that a run would start the states `2-project-factory/` in the bucket labelled `tackler-role=iac-stage-state` and `gs://<bucket>/2-github/`, each with the key labelled `tackler-role=state-<stage>` of its stage
- **AND** it makes no OpenTofu call with the backend of `2-project-factory` or `2-github`, and names no state of `1-resman`

#### Scenario: The preview of a picked-up run names only the missing states
- **WHEN** the new-organization run starts with `PLAN=1` where stage 0's state is in the bucket, `2-project-factory/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` exists and `gs://<bucket>/2-github/default.tfstate` does not
- **THEN** it prints that a run would start the state of `2-github` only, and starts none

### Requirement: A stopped run is picked up by running it again
Run again on a seed project where its own run is under way, the new-organization run SHALL
reuse the kept names, passphrase and local state, skip the check for Tackler's objects, and
continue from where it stopped. It SHALL never overwrite a state already in the bucket.

#### Scenario: A run stopped after the apply is picked up
- **WHEN** the new-organization run runs again after a run that applied stage 0 and stopped before the state moved
- **THEN** it does not refuse the objects that run created, plans and applies the whole of stage 0 from the kept local state, moves the state into the bucket and prints the settings to commit

#### Scenario: The preview of a stopped run shows what is left
- **WHEN** the new-organization run starts with `PLAN=1` after a run that applied stage 0 and stopped before the state moved
- **THEN** it prints the plan of the whole of stage 0 from the kept local state and says the state is still to move into the bucket, and changes nothing

#### Scenario: A state already in the bucket is never overwritten
- **WHEN** the new-organization run runs again after a run that moved the state into the bucket but stopped before removing the local state
- **THEN** it applies nothing and moves no state, reads the state in the bucket with the state key alone, removes the local state and passphrase and prints the settings to commit

#### Scenario: A finished run changes nothing
- **WHEN** the new-organization run runs again, with `PLAN=1` or without, after a run that finished
- **THEN** it says the organization is set up, prints the settings to commit, exits 0 and makes no `tofu` call and no changing `gcloud` call

#### Scenario: A local state without its passphrase stops it
- **WHEN** the new-organization run runs again where the kept local state exists but its passphrase does not
- **THEN** it exits non-zero naming the missing passphrase, and makes no `tofu` call and changes nothing
