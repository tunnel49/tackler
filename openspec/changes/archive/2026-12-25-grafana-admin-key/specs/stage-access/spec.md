## MODIFIED Requirements

### Requirement: The plan environment can act as the read-only identities and list the keys
A run in this repository's `plan` environment SHALL be able to act as each read-only
identity (FAST's `iac-*-ro`), and list the keys of the key ring (names and labels), their
versions (states), the seed project's buckets (names and labels), and the versions of
`temporal-admin-key` and `grafana-admin-key`. It SHALL hold no other access in Google Cloud: no read-write identity,
nothing else on the key ring, no key's material or use, no signing with any App's
key, no secret's value.

#### Scenario: The plan environment acts as each read-only identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository may act as `iac-org-ro`, `iac-pf-ro`, `iac-github-ro` and `iac-weave-ro`

#### Scenario: The plan environment lists the keys and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository holds one grant on the key ring, of the custom role `tacklerKeyLister` in the seed project
- **AND** that role holds exactly two permissions, `cloudkms.cryptoKeys.list` and `cloudkms.cryptoKeyVersions.list`

#### Scenario: The plan environment holds nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant other than those four, the key ring's `tacklerKeyLister` grant, the seed project's `tacklerBucketLister` grant, and `roles/secretmanager.viewer` on `temporal-admin-key` and on `grafana-admin-key` names the `plan` environment
- **AND** in particular none on a read-write identity, any state or App key (the read-only App's included), `gandi-read`, `gandi-write` or `github-app-signin`, and none of `roles/cloudkms.viewer` on the key ring

## REMOVED Requirements

### Requirement: Only approved Apply runs read Tackler's Temporal key
**Reason:** It is about both of Tackler's own keys now.
**Migration:** "Only approved Apply runs read Tackler's own keys" says the same of both.

## ADDED Requirements

### Requirement: Only approved Apply runs read Tackler's own keys
Approved runs of the `apply` environment SHALL be the only ones that can read `temporal-admin-key` and `grafana-admin-key`.
The organization's admin group SHALL be able to see them and add versions to them, and SHALL get no role on
them that reads a value. Runs of the `plan` environment SHALL be able to see their versions, never a value.

#### Scenario: Who reaches the secrets of Tackler's own keys
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** exactly five grants are planned on each of `temporal-admin-key` and `grafana-admin-key`: `roles/secretmanager.secretAccessor` to approved `apply` runs, `roles/secretmanager.viewer` to them and to runs of the `plan` environment, and `roles/secretmanager.viewer` and `roles/secretmanager.secretVersionAdder` to `gcp-organization-admins@tunnel49.net`
