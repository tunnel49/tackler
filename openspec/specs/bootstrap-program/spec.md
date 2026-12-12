# bootstrap-program Specification

## Purpose

What the one-time bootstrap program, run by hand by an organization admin, does to access in
Google Cloud: it leaves the first stage's read-only identity and the `plan` environment with the
minimal access `stage-access` states, takes away what main gave them beyond it, and can preview
that without changing anything.

## Requirements

### Requirement: The first stage's read-only identity ends with its stage access and no more
After a run of the bootstrap program, `tackler-bootstrap-ro` SHALL be able to read the objects
under `0-bootstrap/` in the state bucket (and list object names) and encrypt and decrypt with
stage 0's state key, and SHALL hold no other grant on the seed project, the organization, the
billing account, the key ring or its keys, the state bucket, `gandi-read`, `gandi-write` or its
own account.

#### Scenario: An organization set up from main loses the read-only identity's extra access
- **WHEN** the bootstrap program runs against an organization set up from main
- **THEN** afterwards `tackler-bootstrap-ro` holds no role on the seed project, the organization or the billing account
- **AND** it can no longer create `0-bootstrap/default.tfstate` or use `0-bootstrap/default.tflock`
- **AND** it still reads the objects under `0-bootstrap/` and encrypts and decrypts with the key labelled `tackler-role=state-0-bootstrap`

#### Scenario: Missing stage access is given
- **WHEN** the bootstrap program runs against an organization where `tackler-bootstrap-ro` holds nothing
- **THEN** afterwards it may read the objects under `0-bootstrap/` in the state bucket, list object names, and encrypt and decrypt with the key labelled `tackler-role=state-0-bootstrap`
- **AND** it holds nothing else

#### Scenario: Any other grant naming the read-only identity is removed
- **WHEN** the bootstrap program runs against an organization where `tackler-bootstrap-ro` also signs with the read-only App's key, reads `gandi-write`, lists the key ring and reads the bucket's objects under `1-resman/`
- **THEN** afterwards it holds none of those four grants

#### Scenario: Minimal access is left as it is
- **WHEN** the bootstrap program runs against an organization where `tackler-bootstrap-ro` and the `plan` environment already hold exactly their minimal access
- **THEN** it changes nothing and says there are no changes

### Requirement: The plan environment ends able to act as the first stage's read-only identity and holding nothing else
After a run of the bootstrap program, a run in the repository's `plan` environment SHALL be able
to act as `tackler-bootstrap-ro`, and SHALL hold no grant on the seed project, the organization,
the billing account, the key ring or its keys, the state bucket, `gandi-read` or `gandi-write`.

#### Scenario: Main's extra grants to the plan environment are removed
- **WHEN** the bootstrap program runs against an organization set up from main
- **THEN** afterwards the `plan` environment can't list the key ring, can't sign with the read-only App's key and can't read `gandi-read`
- **AND** it still may act as `tackler-bootstrap-ro`

#### Scenario: The plan environment is let act as the first stage's read-only identity
- **WHEN** the bootstrap program runs against an organization where the `plan` environment may not act as `tackler-bootstrap-ro`
- **THEN** afterwards it may

### Requirement: The bootstrap program leaves other access alone
The bootstrap program SHALL add or remove no grant to any principal other than
`tackler-bootstrap-ro` and the repository's `plan` environment, and SHALL change no grant on any
other service account.

#### Scenario: Other identities and principals keep their grants
- **WHEN** the bootstrap program runs against an organization set up from main
- **THEN** every grant to `tackler-bootstrap-rw`, to the read-only and read-write identities of stages 1 and 2, to approved `apply` and `app-import` runs, to the admin groups and to every other principal is as it was before
- **AND** the `plan` environment may still act as `tackler-resman-ro` and `tackler-workloads-ro`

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
- **THEN** it prints one line for each grant a run would remove from `tackler-bootstrap-ro` and the `plan` environment, among them `roles/viewer` on the seed project, `roles/browser` on the organization, `roles/billing.viewer` on the billing account, the first-state and lock grants on the bucket, `roles/cloudkms.viewer` on the key ring, `roles/cloudkms.signer` on the read-only App's key and `roles/secretmanager.secretAccessor` on `gandi-read`
- **AND** it ends by saying how many changes a run would make, and exits 0
- **AND** it makes no call that changes anything in Google Cloud

#### Scenario: The preview lists the additions
- **WHEN** the bootstrap program runs with `PLAN=1` against an organization where `tackler-bootstrap-ro` holds nothing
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
found more than once, or when a read fails, and in those cases SHALL change nothing. A change
that fails SHALL stop it before any further change.

#### Scenario: A missing setting stops it before any call
- **WHEN** the bootstrap program runs without `PROJECT`, `ORG` or `BILLING`
- **THEN** it exits non-zero naming each missing setting, and calls nothing

#### Scenario: A kept object that can't be found stops it
- **WHEN** the bootstrap program runs against an organization without the key ring, without a key labelled `tackler-role=state-0-bootstrap`, without a bucket labelled `tackler-role=state`, or without `tackler-bootstrap-ro`
- **THEN** it exits non-zero naming the missing object, creates nothing and changes nothing

#### Scenario: A kept object found twice stops it
- **WHEN** the bootstrap program runs against an organization with two buckets labelled `tackler-role=state`
- **THEN** it exits non-zero naming both, and changes nothing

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
