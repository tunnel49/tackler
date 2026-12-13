## MODIFIED Requirements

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
