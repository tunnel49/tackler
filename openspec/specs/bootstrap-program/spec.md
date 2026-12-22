# bootstrap-program Specification

## Purpose

What the one-time bootstrap program, run by hand by an organization admin in Cloud Shell, does.
It has two jobs. Run with no argument, it sets up a new organization: it applies the whole of
stage 0's own code, from a checked OpenTofu release, then moves the state into the new
bucket, starts an empty state for each other stage that has none (and never touches one again),
can preview all of that without changing anything, and picks up a stopped run safely.
Run as `access`, it leaves the three read-only identities and the `plan` environment with the
minimal access `stage-access` states and takes away what main gave them beyond it, one grant at
a time; that job creates nothing.

## Requirements

### Requirement: The bootstrap program leaves other access alone
The access sweep (`gcp-bootstrap access`) SHALL add or remove no grant to any principal other than the three
read-only identities and the repository's `plan` environment, and SHALL change no grant on any
service account other than the three read-only identities.

#### Scenario: Other identities and principals keep their grants
- **WHEN** the access sweep runs against an organization set up from main
- **THEN** every grant to `tackler-bootstrap-rw`, `tackler-resman-rw` and `tackler-workloads-rw`, to approved `apply` and `app-import` runs, to the admin groups and to every other principal is as it was before

#### Scenario: The plan environment of another repository is not touched
- **WHEN** the access sweep runs with the repository `example/tackler` against an organization where the `plan` environment of `example/other` lists the key ring
- **THEN** that grant is as it was before

### Requirement: The preview shows the changes and makes none
With `PLAN=1`, the access sweep SHALL read what it reads in a run, print every grant a run
would add or remove, each naming the role, the object, the member and any condition, end by
saying how many changes a run would make, and change nothing. A run SHALL print the same lines
for the changes it makes.

#### Scenario: The preview lists the removals
- **WHEN** the access sweep runs with `PLAN=1` against an organization set up from main
- **THEN** it prints one line for each grant a run would remove from the three read-only identities and the `plan` environment, among them `roles/viewer` on the seed project, `roles/browser` on the organization, `roles/billing.viewer` on the billing account, `roles/browser` and `roles/iam.securityReviewer` on the `units` folder, each read-only identity's first-state and lock grants, `tackler-resman-ro`'s read of `outputs/`, `roles/cloudkms.viewer` on the key ring, `roles/cloudkms.signer` on the read-only App's key and `roles/secretmanager.secretAccessor` on `gandi-read`
- **AND** it ends by saying how many changes a run would make, and exits 0
- **AND** it makes no call that changes anything in Google Cloud

#### Scenario: The preview lists the additions
- **WHEN** the access sweep runs with `PLAN=1` against an organization where none of the three read-only identities holds anything
- **THEN** it prints one line for each of the grants a run would add, and makes no call that changes anything

#### Scenario: The preview of minimal access shows no changes
- **WHEN** the access sweep runs with `PLAN=1` against an organization where the access is already minimal
- **THEN** it says there are no changes, exits 0 and makes no call that changes anything

#### Scenario: A run prints what the preview showed
- **WHEN** the access sweep runs without `PLAN=1` against an organization set up from main
- **THEN** it prints the same change lines as the preview of that organization, and ends by saying how many changes it made

### Requirement: The bootstrap program stops rather than guess
The access sweep SHALL create nothing. It SHALL stop with a non-zero exit, naming the
cause, when a setting it needs is missing, when a kept object it needs can't be found or is
found more than once, when the custom role it grants is missing or allows more than listing
keys and their versions, or when a read fails, and in those cases SHALL change nothing. A change that fails SHALL
stop it before any further change.

#### Scenario: A missing setting stops it before any call
- **WHEN** the access sweep runs without `PROJECT`, `ORG` or `BILLING`
- **THEN** it exits non-zero naming each missing setting, and calls nothing

#### Scenario: A kept object that can't be found stops it
- **WHEN** the access sweep runs against an organization without the key ring, without a key labelled `tackler-role=state-0-bootstrap`, `tackler-role=state-1-resman` or `tackler-role=state-2-workloads`, without a bucket labelled `tackler-role=state`, without a folder named `units`, or without `tackler-bootstrap-ro`, `tackler-resman-ro` or `tackler-workloads-ro`
- **THEN** it exits non-zero naming the missing object, creates nothing and changes nothing

#### Scenario: A kept object found twice stops it
- **WHEN** the access sweep runs against an organization with two buckets labelled `tackler-role=state`, or with two folders named `units`
- **THEN** it exits non-zero naming both, and changes nothing

#### Scenario: A missing key listing role stops it
- **WHEN** the access sweep runs against an organization whose seed project has no custom role `tacklerKeyLister`, or has it deleted
- **THEN** it exits non-zero saying that stage 0 must be applied first, which creates that role
- **AND** it creates nothing and changes nothing

#### Scenario: A key listing role that allows more stops it
- **WHEN** the access sweep runs against an organization whose custom role `tacklerKeyLister` holds a permission other than `cloudkms.cryptoKeys.list` and `cloudkms.cryptoKeyVersions.list`, or lacks one of them
- **THEN** it exits non-zero naming that permission, and changes nothing

#### Scenario: A failed read stops it before any change
- **WHEN** reading the organization's access fails while the access sweep runs against an organization set up from main
- **THEN** it exits non-zero with the cause and changes nothing, not even the grants on objects it read before

#### Scenario: A failed change stops it
- **WHEN** removing a grant fails while the access sweep runs against an organization set up from main
- **THEN** it exits non-zero naming that grant and makes no further change

### Requirement: The bootstrap program is tested without Google Cloud
The bootstrap program's behaviour SHALL be tested by running the built program against a fake
`gcloud` and a fake `tofu`, the latter served as a stand-in OpenTofu release from the test
itself, as part of the behaviour tests, with no Google credential, no call to Google Cloud and
no download from the internet.

#### Scenario: The bootstrap tests run without credentials
- **WHEN** the behaviour tests run with no Google credential in the environment and no network
- **THEN** the bootstrap program's tests of both jobs run against the fake `gcloud` and the fake `tofu` and pass

### Requirement: Each read-only identity ends with its stage access and no more
After an access sweep, each read-only identity `tackler-<name>-ro` SHALL be able to
read and list the objects under its own stage's prefix in the state bucket and read the values
handed on to its stage (`outputs/0-bootstrap.json` for stage 1, `outputs/` for stage 2), and
use its own stage's state key.
It SHALL hold no other grant on the seed project, the organization, the billing account, the
`units` folder, the key ring and keys, the bucket, the Gandi secrets or the three accounts.

#### Scenario: An organization set up from main loses the read-only identities' extra access
- **WHEN** the access sweep runs against an organization set up from main
- **THEN** afterwards `tackler-bootstrap-ro` holds no role on the seed project, the organization or the billing account, and `tackler-resman-ro` holds no role on the `units` folder
- **AND** none of the three can create its stage's `default.tfstate` or use its stage's `default.tflock`
- **AND** `tackler-resman-ro` can no longer read the objects under `outputs/` other than `outputs/0-bootstrap.json`
- **AND** each still reads the objects under its own stage's prefix (`0-bootstrap/`, `1-resman/`, `2-workloads/`), lists the state bucket's object names through that read only, and encrypts and decrypts with the key labelled `tackler-role=state-<stage>` of its own stage
- **AND** `tackler-resman-ro` reads the object `outputs/0-bootstrap.json`, and `tackler-workloads-ro` still reads the objects under `outputs/`

#### Scenario: Missing stage access is given
- **WHEN** the access sweep runs against an organization where none of the three read-only identities holds anything
- **THEN** afterwards each may read the objects under its own stage's prefix in the state bucket, list the bucket's object names, and encrypt and decrypt with its own stage's state key, `tackler-resman-ro` may read the object `outputs/0-bootstrap.json` and `tackler-workloads-ro` may read the objects under `outputs/`
- **AND** none of them holds anything else

#### Scenario: Any other grant naming a read-only identity is removed
- **WHEN** the access sweep runs against an organization where `tackler-bootstrap-ro` also signs with the read-only App's key, reads `gandi-write`, lists the key ring and reads the bucket's objects under `1-resman/`, `tackler-resman-ro` also encrypts and decrypts with stage 0's state key and `tackler-workloads-ro` also holds `roles/viewer` on the `units` folder
- **THEN** afterwards they hold none of those six grants

#### Scenario: Minimal access is left as it is
- **WHEN** the access sweep runs against an organization where the three read-only identities and the `plan` environment already hold exactly their minimal access
- **THEN** it changes nothing and says there are no changes

### Requirement: The plan environment ends able to act as the read-only identities and list the keys, and holding nothing else
After a run of the access sweep, a run in the repository's `plan` environment SHALL be able
to act as each of the three read-only identities and hold the seed project's custom role
`tacklerKeyLister` on the key ring, and SHALL hold no other grant on the seed project, the
organization, the billing account, the `units` folder, the key ring or its keys, the state
bucket, `gandi-read`, `gandi-write` or a read-only identity's account.

#### Scenario: Main's extra grants to the plan environment are removed
- **WHEN** the access sweep runs against an organization set up from main
- **THEN** afterwards the `plan` environment no longer holds `roles/cloudkms.viewer` on the key ring, can't sign with the read-only App's key and can't read `gandi-read`
- **AND** it holds `tacklerKeyLister` on the key ring
- **AND** it still may act as `tackler-bootstrap-ro`, `tackler-resman-ro` and `tackler-workloads-ro`

#### Scenario: The plan environment is let act as the read-only identities
- **WHEN** the access sweep runs against an organization where the `plan` environment may act as none of the three read-only identities
- **THEN** afterwards it may act as each of them

#### Scenario: The plan environment is given the key listing
- **WHEN** the access sweep runs against an organization where the `plan` environment holds nothing on the key ring
- **THEN** afterwards it holds `tacklerKeyLister` on the key ring and nothing else there

### Requirement: The bootstrap program changes one grant at a time
Each change the access sweep makes SHALL add or remove exactly one grant (one role, one
member, one condition on one object). The new-organization run SHALL make no changing `gcloud`
call of its own: only OpenTofu changes objects, through stage 0's code and the empty states it
starts for the other stages. Neither SHALL ever replace a whole access policy or a whole object.

#### Scenario: A run adds and removes single grants only
- **WHEN** the access sweep runs without `PLAN=1` against an organization set up from main
- **THEN** every changing call it makes adds or removes one grant, one call per change line it prints
- **AND** it makes no call that sets a whole access policy

#### Scenario: The new-organization run changes objects only through stage 0's code
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization
- **THEN** every `gcloud` call it makes only reads, and it makes no call that sets a whole access policy

### Requirement: The program's argument names its job
Run with no argument, the bootstrap program SHALL set up a new organization (the
new-organization run). Run with the argument `access`, it SHALL do the access sweep. With any
other argument it SHALL exit non-zero naming the two jobs, and SHALL call nothing.

#### Scenario: An unknown argument stops it before any call
- **WHEN** the bootstrap program runs with the argument `sweep`
- **THEN** it exits non-zero naming the new-organization run (no argument) and `access`
- **AND** it calls neither `gcloud` nor `tofu` and downloads nothing

#### Scenario: The sweep runs only when asked for
- **WHEN** the bootstrap program runs with no argument against an organization set up from main
- **THEN** no grant to the three read-only identities or the `plan` environment is added or removed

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

### Requirement: The program runs only the pinned OpenTofu
The new-organization run SHALL run only the OpenTofu version that the pipeline's toolchain
pins, downloaded from that version's release and checked against the SHA-256 pinned with it.
A download that doesn't match SHALL stop it before any `tofu` call, and the file SHALL not be run.

#### Scenario: The pinned release is downloaded, checked and run
- **WHEN** the new-organization run starts with `PLAN=1` on a new organization, where the release the pipeline pins matches its pinned SHA-256
- **THEN** every `tofu` call it makes runs the program from that release

#### Scenario: A release that doesn't match its pin stops it
- **WHEN** the new-organization run starts and the release it downloads doesn't match the pinned SHA-256
- **THEN** it exits non-zero saying the download doesn't match its pin
- **AND** it makes no `tofu` call and changes nothing

### Requirement: The new-organization run refuses an organization that already has Tackler's objects
When no run of its own on that seed project is under way, the new-organization run SHALL stop
with a non-zero exit, naming what it found and changing nothing, if the seed project already
holds a bucket labelled `tackler-role=state`, an identity pool `github` (deleted or not) or one
of Tackler's six service accounts.

#### Scenario: An organization set up from main is refused
- **WHEN** the new-organization run starts, with `PLAN=1` or without, against an organization set up from main
- **THEN** it exits non-zero naming the state bucket it found and saying the run is for a new organization only
- **AND** it makes no `tofu` call and changes nothing

#### Scenario: A deleted identity pool is refused
- **WHEN** the new-organization run starts against a seed project whose identity pool `github` is deleted but not yet purged
- **THEN** it exits non-zero naming the pool, and changes nothing

#### Scenario: A read that fails stops it
- **WHEN** reading the seed project's buckets fails as the new-organization run starts
- **THEN** it exits non-zero with the cause, makes no `tofu` call and changes nothing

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

### Requirement: The new-organization preview shows the run and changes nothing
With `PLAN=1`, the new-organization run SHALL print the names, the plan of the whole of
stage 0, the place (a bucket not made yet by its label) and key the state will move to, the stages whose state a run would
start, and the repository variables. It SHALL apply nothing, move no state, start no stage's
state, make no changing `gcloud` call and leave no local state.

#### Scenario: The preview shows the plan and applies nothing
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints the plan of the whole of stage 0, limited to no address, the place `0-org-setup/` in the bucket labelled `tackler-role=iac-org-state` and the key labelled `tackler-role=state-0-org-setup` the state will move to, and the repository variables
- **AND** it exits 0, runs no `tofu apply` and no state migration, makes no `gcloud` call that changes anything, and leaves no local state

#### Scenario: The preview names the states a run would start
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints that a run would start the states `2-project-factory/` in the bucket labelled `tackler-role=iac-stage-state` and `gs://<bucket>/2-workloads/`, each with the key labelled `tackler-role=state-<stage>` of its stage
- **AND** it makes no OpenTofu call with the backend of `2-project-factory` or `2-workloads`, and names no state of `1-resman`

#### Scenario: The preview of a picked-up run names only the missing states
- **WHEN** the new-organization run starts with `PLAN=1` where stage 0's state is in the bucket, `2-project-factory/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` exists and `gs://<bucket>/2-workloads/default.tfstate` does not
- **THEN** it prints that a run would start the state of `2-workloads` only, and starts none

### Requirement: The local state is encrypted and kept private
Until it is in the bucket, stage 0's state SHALL be kept encrypted with a one-time random
passphrase, never unencrypted, in a directory under the operator's home that only they can
read. The passphrase SHALL never be printed or passed as an argument.

#### Scenario: The local state is encrypted with a passphrase only the operator can read
- **WHEN** the new-organization run applies stage 0
- **THEN** every `tofu` call that reads or writes the local state gets an encryption configuration that encrypts the state with a passphrase, enforces encryption and has no unencrypted method
- **AND** the passphrase and the local state are in a directory under `$HOME` that only the operator may read, and the passphrase appears in no output and no argument

### Requirement: The state moves into the bucket under stage 0's key
After the apply, the new-organization run SHALL move stage 0's state to the
place stage 0 names (`tofu/0-org-setup/state-place.json`: `0-org-setup/` in the bucket labelled
`tackler-role=iac-org-state`), where Plan looks for it, encrypted with the key labelled `tackler-role=state-0-org-setup`, read it back with
that key alone, and only then remove the local state and passphrase. A failed step SHALL keep both.

#### Scenario: The state ends in the bucket, readable with the stage's key alone
- **WHEN** the new-organization run applies stage 0 on a new organization
- **THEN** it moves the state into `0-org-setup/` in the bucket labelled `tackler-role=iac-org-state` with the state key as the encryption and the passphrase only to read the local state
- **AND** it then reads that state at that same place with the state key alone, and afterwards the local state and passphrase are gone

#### Scenario: A failed move keeps the local state
- **WHEN** moving the state into the bucket fails during the new-organization run
- **THEN** it exits non-zero naming the step, and the local state and passphrase are kept

#### Scenario: A state that can't be read back keeps the local state
- **WHEN** reading the moved state with the state key alone fails during the new-organization run
- **THEN** it exits non-zero naming the step, and the local state and passphrase are kept

#### Scenario: The state's bucket can't be found
- **WHEN** the new-organization run has applied stage 0 and no bucket of the seed project, or more than one, is labelled `tackler-role=iac-org-state`
- **THEN** it exits non-zero saying how many buckets carry the label, moves no state, and keeps the local state and passphrase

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

### Requirement: The new-organization run prints the repository variables
At the end of a run that finished, and of a preview, the new-organization run SHALL print each
repository variable to set, with its value: `GCP_WIF_PROVIDER`, `GCP_SEED_PROJECT`,
`GCP_SEED_PROJECT_NUMBER`, `GCP_STATE_BUCKET`, `GCP_KMS_KEYRING`, `GCP_ORG_ID` and
`GCP_BILLING_ACCOUNT`. It SHALL print no secret.

#### Scenario: The variables match what was created
- **WHEN** the new-organization run finishes on a new organization whose seed project `t49-abc123` has the number `123456789012`
- **THEN** it prints `GCP_WIF_PROVIDER` as `projects/123456789012/locations/global/workloadIdentityPools/github/providers/tackler`, `GCP_SEED_PROJECT` as `t49-abc123`, `GCP_SEED_PROJECT_NUMBER` as `123456789012`, `GCP_STATE_BUCKET` as the bucket's name, `GCP_KMS_KEYRING` as `projects/t49-abc123/locations/europe-north1/keyRings/<ring>`, `GCP_ORG_ID` as `ORG` and `GCP_BILLING_ACCOUNT` as `BILLING`
- **AND** its output holds neither the passphrase nor an access token

### Requirement: The new-organization run starts the other stages' states
Before it says the organization is set up, the new-organization run SHALL make sure stages
`2-project-factory` and `2-workloads` each have a state at the place the stage names
(`tofu/<stage>/state-place.json`; without one, `<stage>/` in the state bucket), encrypted with the key labelled `tackler-role=state-<stage>` and readable with that key alone, as
Plan reads it. It SHALL create a missing one as an empty state, without that stage's code.

#### Scenario: A new organization's run starts both states
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization, from a clone whose `tofu/2-project-factory/` holds only its state place and with no `tofu/2-workloads/`
- **THEN** afterwards `2-project-factory/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` and `gs://<bucket>/2-workloads/default.tfstate` exist and hold no resource
- **AND** it starts no state of `1-resman`, which folded into stage 0
- **AND** each was written by OpenTofu with the encryption Plan gives that stage: the key labelled `tackler-role=state-<stage>` of its own stage, enforced, with no other method and no fallback
- **AND** each was then read back with that encryption alone, before the run said the organization is set up

#### Scenario: Each state uses its own stage's key only
- **WHEN** the new-organization run starts the states of `2-project-factory` and `2-workloads`
- **THEN** no OpenTofu call that writes or reads one of them is given the key of stage `0-org-setup` or of another stage, or the local state's passphrase

### Requirement: A stage's state is never touched once it exists
The new-organization run SHALL create a stage's state only when its object is missing from its
place. It SHALL neither write, replace nor delete a state that exists, on a first run, a
picked-up run or a run after it finished.

#### Scenario: A state already there is left as it is
- **WHEN** the new-organization run is picked up where `2-project-factory/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` exists and `gs://<bucket>/2-workloads/default.tfstate` does not
- **THEN** it starts the state of `2-workloads` only
- **AND** it makes no OpenTofu call with the backend of `2-project-factory` and no call that writes, replaces or deletes that object

#### Scenario: A finished run starts no state
- **WHEN** the new-organization run runs again, with `PLAN=1` or without, after a run that finished
- **THEN** it makes no `tofu` call and does not look for or write any stage's state

### Requirement: A stage's state that can't be started stops the run
When it can't tell whether a stage's state exists, or creating or reading back a stage's state
fails, the new-organization run SHALL exit non-zero naming the stage and the step, SHALL not say
the organization is set up, and a later run SHALL pick up from there.

#### Scenario: A failed creation is picked up
- **WHEN** creating the state of `2-workloads` fails during the new-organization run, and the run is then made again
- **THEN** the first run exits non-zero naming `2-workloads` and does not say the organization is set up
- **AND** the second run starts the state of `2-workloads`, leaves the state of `2-project-factory` as it is and says the organization is set up

#### Scenario: A state that can't be looked up is not created
- **WHEN** looking up `2-project-factory/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` fails with an error other than "not found" during the new-organization run
- **THEN** it exits non-zero naming `2-project-factory` and the cause, and makes no OpenTofu call with the backend of `2-project-factory`

### Requirement: The new-organization run applies the whole of stage 0's own code
Without `PLAN=1`, the new-organization run SHALL plan the whole of stage 0's code from the clone
it runs in, limited to no address, with its settings (the alert address among them), the seed
project's number and its names as stage 0's inputs, print that plan and apply exactly it. The
plan SHALL take the seed project it runs in into stage 0's state, and SHALL import nothing the
clone's state maintenance names (`tofu/0-org-setup/maintenance.tf` and `imports/`).

#### Scenario: Stage 0 is applied whole
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization
- **THEN** it plans stage 0 with no target, giving it the settings, the alert address, the seed project's number read from Google Cloud and the names it picked
- **AND** it prints that plan and applies that saved plan, not a new one

#### Scenario: The seed project is taken into stage 0
- **WHEN** the new-organization run plans stage 0 for the seed project `t49-abc123` from a clone whose `tofu/0-org-setup/maintenance.tf` imports another project and whose `imports/` describes it
- **THEN** the code it plans imports `google_project.seed` with the ID `t49-abc123` and nothing else

#### Scenario: A failed apply stops it before the state moves
- **WHEN** applying stage 0 fails during the new-organization run
- **THEN** it exits non-zero naming the step, moves no state, and keeps the local state and passphrase

### Requirement: The alert address is never printed
The new-organization run SHALL pass the alert address to stage 0 only as an input in OpenTofu's
environment, never as an argument, and SHALL never print it.

#### Scenario: The alert address stays out of the output and the arguments
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization
- **THEN** no output of the run holds the alert address, and no call's argument holds it
