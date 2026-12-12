# bootstrap-program Specification

## Purpose

What the one-time bootstrap program, run by hand by an organization admin, does to access in
Google Cloud: it leaves the three read-only identities and the `plan` environment with the
minimal access `stage-access` states, takes away what main gave them beyond it, one grant at a
time, and can preview that without changing anything. It creates nothing: the key listing role
it grants must already exist (stage 0's first Apply creates it).

## Requirements

### Requirement: The bootstrap program leaves other access alone
The bootstrap program SHALL add or remove no grant to any principal other than the three
read-only identities and the repository's `plan` environment, and SHALL change no grant on any
service account other than the three read-only identities.

#### Scenario: Other identities and principals keep their grants
- **WHEN** the bootstrap program runs against an organization set up from main
- **THEN** every grant to `tackler-bootstrap-rw`, `tackler-resman-rw` and `tackler-workloads-rw`, to approved `apply` and `app-import` runs, to the admin groups and to every other principal is as it was before

#### Scenario: The plan environment of another repository is not touched
- **WHEN** the bootstrap program runs with the repository `example/tackler` against an organization where the `plan` environment of `example/other` lists the key ring
- **THEN** that grant is as it was before

### Requirement: The preview shows the changes and makes none
With `PLAN=1`, the bootstrap program SHALL read what it reads in a run, print every grant a run
would add or remove, each naming the role, the object, the member and any condition, end by
saying how many changes a run would make, and change nothing. A run SHALL print the same lines
for the changes it makes.

#### Scenario: The preview lists the removals
- **WHEN** the bootstrap program runs with `PLAN=1` against an organization set up from main
- **THEN** it prints one line for each grant a run would remove from the three read-only identities and the `plan` environment, among them `roles/viewer` on the seed project, `roles/browser` on the organization, `roles/billing.viewer` on the billing account, `roles/browser` and `roles/iam.securityReviewer` on the `units` folder, each read-only identity's first-state and lock grants and its read of its prefix that also lists the bucket, `tackler-resman-ro`'s read of `outputs/`, `roles/cloudkms.viewer` on the key ring, `roles/cloudkms.signer` on the read-only App's key and `roles/secretmanager.secretAccessor` on `gandi-read`
- **AND** it ends by saying how many changes a run would make, and exits 0
- **AND** it makes no call that changes anything in Google Cloud

#### Scenario: The preview lists the additions
- **WHEN** the bootstrap program runs with `PLAN=1` against an organization where none of the three read-only identities holds anything
- **THEN** it prints one line for each of the grants a run would add, and makes no call that changes anything

#### Scenario: The preview of minimal access shows no changes
- **WHEN** the bootstrap program runs with `PLAN=1` against an organization where the access is already minimal
- **THEN** it says there are no changes, exits 0 and makes no call that changes anything

#### Scenario: A run prints what the preview showed
- **WHEN** the bootstrap program runs without `PLAN=1` against an organization set up from main
- **THEN** it prints the same change lines as the preview of that organization, and ends by saying how many changes it made

### Requirement: The bootstrap program stops rather than guess
The bootstrap program SHALL create nothing. It SHALL stop with a non-zero exit, naming the
cause, when a setting it needs is missing, when a kept object it needs can't be found or is
found more than once, when the custom role it grants is missing or allows more than listing
keys, or when a read fails, and in those cases SHALL change nothing. A change that fails SHALL
stop it before any further change.

#### Scenario: A missing setting stops it before any call
- **WHEN** the bootstrap program runs without `PROJECT`, `ORG` or `BILLING`
- **THEN** it exits non-zero naming each missing setting, and calls nothing

#### Scenario: A kept object that can't be found stops it
- **WHEN** the bootstrap program runs against an organization without the key ring, without a key labelled `tackler-role=state-0-bootstrap`, `tackler-role=state-1-resman` or `tackler-role=state-2-workloads`, without a bucket labelled `tackler-role=state`, without a folder named `units`, or without `tackler-bootstrap-ro`, `tackler-resman-ro` or `tackler-workloads-ro`
- **THEN** it exits non-zero naming the missing object, creates nothing and changes nothing

#### Scenario: A kept object found twice stops it
- **WHEN** the bootstrap program runs against an organization with two buckets labelled `tackler-role=state`, or with two folders named `units`
- **THEN** it exits non-zero naming both, and changes nothing

#### Scenario: A missing key listing role stops it
- **WHEN** the bootstrap program runs against an organization whose seed project has no custom role `tacklerKeyLister`, or has it deleted
- **THEN** it exits non-zero saying that stage 0 must be applied first, which creates that role
- **AND** it creates nothing and changes nothing

#### Scenario: A key listing role that allows more stops it
- **WHEN** the bootstrap program runs against an organization whose custom role `tacklerKeyLister` holds a permission other than `cloudkms.cryptoKeys.list`
- **THEN** it exits non-zero naming that permission, and changes nothing

#### Scenario: A failed read stops it before any change
- **WHEN** reading the organization's access fails while the bootstrap program runs against an organization set up from main
- **THEN** it exits non-zero with the cause and changes nothing, not even the grants on objects it read before

#### Scenario: A failed change stops it
- **WHEN** removing a grant fails while the bootstrap program runs against an organization set up from main
- **THEN** it exits non-zero naming that grant and makes no further change

### Requirement: The bootstrap program is tested without Google Cloud
The bootstrap program's behaviour SHALL be tested by running the built program against a fake
`gcloud`, as part of the behaviour tests, with no Google credential and no call to Google Cloud.

#### Scenario: The bootstrap tests run without credentials
- **WHEN** the behaviour tests run with no Google credential in the environment
- **THEN** the bootstrap program's tests run against the fake `gcloud` and pass

### Requirement: Each read-only identity ends with its stage access and no more
After a run of the bootstrap program, each of `tackler-bootstrap-ro`, `tackler-resman-ro` and
`tackler-workloads-ro` SHALL be able to read the objects under its own stage's prefix in the
state bucket (and, for `tackler-workloads-ro`, under `outputs/`) and encrypt and decrypt with its
own stage's state key.
It SHALL hold no other grant on the seed project, the organization, the billing account,
the `units` folder, the key ring, its keys, the bucket, the Gandi secrets or the three accounts.

#### Scenario: An organization set up from main loses the read-only identities' extra access
- **WHEN** the bootstrap program runs against an organization set up from main
- **THEN** afterwards `tackler-bootstrap-ro` holds no role on the seed project, the organization or the billing account, and `tackler-resman-ro` holds no role on the `units` folder
- **AND** none of the three can create its stage's `default.tfstate`, use its stage's `default.tflock` or list the state bucket's object names
- **AND** `tackler-resman-ro` can no longer read the objects under `outputs/`
- **AND** each still reads the objects under its own stage's prefix (`0-bootstrap/`, `1-resman/`, `2-workloads/`) and encrypts and decrypts with the key labelled `tackler-role=state-<stage>` of its own stage
- **AND** `tackler-workloads-ro` still reads the objects under `outputs/`

#### Scenario: Missing stage access is given
- **WHEN** the bootstrap program runs against an organization where none of the three read-only identities holds anything
- **THEN** afterwards each may read the objects under its own stage's prefix in the state bucket and encrypt and decrypt with its own stage's state key, and `tackler-workloads-ro` may read the objects under `outputs/`
- **AND** none of them holds anything else, and none may list the state bucket's object names

#### Scenario: Any other grant naming a read-only identity is removed
- **WHEN** the bootstrap program runs against an organization where `tackler-bootstrap-ro` also signs with the read-only App's key, reads `gandi-write`, lists the key ring and reads the bucket's objects under `1-resman/`, `tackler-resman-ro` also encrypts and decrypts with stage 0's state key and `tackler-workloads-ro` also holds `roles/viewer` on the `units` folder
- **THEN** afterwards they hold none of those six grants

#### Scenario: Minimal access is left as it is
- **WHEN** the bootstrap program runs against an organization where the three read-only identities and the `plan` environment already hold exactly their minimal access
- **THEN** it changes nothing and says there are no changes

### Requirement: The plan environment ends able to act as the read-only identities and list the keys, and holding nothing else
After a run of the bootstrap program, a run in the repository's `plan` environment SHALL be able
to act as each of the three read-only identities and hold the seed project's custom role
`tacklerKeyLister` on the key ring, and SHALL hold no other grant on the seed project, the
organization, the billing account, the `units` folder, the key ring or its keys, the state
bucket, `gandi-read`, `gandi-write` or a read-only identity's account.

#### Scenario: Main's extra grants to the plan environment are removed
- **WHEN** the bootstrap program runs against an organization set up from main
- **THEN** afterwards the `plan` environment no longer holds `roles/cloudkms.viewer` on the key ring, can't sign with the read-only App's key and can't read `gandi-read`
- **AND** it holds `tacklerKeyLister` on the key ring
- **AND** it still may act as `tackler-bootstrap-ro`, `tackler-resman-ro` and `tackler-workloads-ro`

#### Scenario: The plan environment is let act as the read-only identities
- **WHEN** the bootstrap program runs against an organization where the `plan` environment may act as none of the three read-only identities
- **THEN** afterwards it may act as each of them

#### Scenario: The plan environment is given the key listing
- **WHEN** the bootstrap program runs against an organization where the `plan` environment holds nothing on the key ring
- **THEN** afterwards it holds `tacklerKeyLister` on the key ring and nothing else there

### Requirement: The bootstrap program changes one grant at a time
Each change the bootstrap program makes SHALL add or remove exactly one grant (one role, one
member, one condition on one object). It SHALL never replace a whole access policy or a whole
object.

#### Scenario: A run adds and removes single grants only
- **WHEN** the bootstrap program runs without `PLAN=1` against an organization set up from main
- **THEN** every changing call it makes adds or removes one grant, one call per change line it prints
- **AND** it makes no call that sets a whole access policy
