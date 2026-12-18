## MODIFIED Requirements

### Requirement: The plan environment can act as the read-only identities and list the keys
A run in this repository's `plan` environment SHALL be able to act as each read-only
identity (`tackler-*` and `iac-*`), and list the keys of the key ring (their names and labels) and their
versions (their states) and the seed project's buckets (their names and labels), and SHALL hold no other access in Google Cloud: no read-write identity,
nothing else on the key ring, no key's material, no use of any key, no signing with any App's
key, no secret.

#### Scenario: The plan environment acts as each read-only identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository may act as `tackler-bootstrap-ro`, `tackler-resman-ro`, `tackler-project-factory-ro`, `tackler-workloads-ro`, `iac-org-ro`, `iac-pf-ro` and `iac-github-ro`

#### Scenario: The plan environment lists the keys and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository holds one grant on the key ring, of the custom role `tacklerKeyLister` in the seed project
- **AND** that role holds exactly two permissions, `cloudkms.cryptoKeys.list` and `cloudkms.cryptoKeyVersions.list`

#### Scenario: The plan environment holds nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant other than those seven, the key ring's `tacklerKeyLister` grant and the seed project's `tacklerBucketLister` grant names the `plan` environment
- **AND** in particular none on a read-write identity, any state or App key (the read-only App's included), `gandi-read`, `gandi-write` or `github-app-signin`, and none of `roles/cloudkms.viewer` on the key ring

## ADDED Requirements

### Requirement: Plan and Apply runs list the seed project's buckets
The `plan` environment and approved runs of the `apply` environment SHALL be able to list the
seed project's buckets with their names and labels, to find a state place by its label (spec
`state-move`), and SHALL get nothing else of a bucket from it: no object, no setting, no access.

#### Scenario: Plan and Apply runs list the buckets and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment and approved runs of the `apply` environment each hold one grant on the seed project of the custom role `tacklerBucketLister` in the seed project, without a condition
- **AND** that role holds exactly one permission, `storage.buckets.list`
