## MODIFIED Requirements

### Requirement: Each read-only identity ends with its stage access and no more
After an access sweep, each read-only identity `tackler-<name>-ro` SHALL be able to
read the objects under its own stage's prefix in the state bucket and the values handed on to
its stage (`outputs/0-bootstrap.json` for stage 1, `outputs/` for stage 2), and encrypt and
decrypt with its own stage's state key.
It SHALL hold no other grant on the seed project, the organization, the billing account,
the `units` folder, the key ring, its keys, the bucket, the Gandi secrets or the three accounts.

#### Scenario: An organization set up from main loses the read-only identities' extra access
- **WHEN** the access sweep runs against an organization set up from main
- **THEN** afterwards `tackler-bootstrap-ro` holds no role on the seed project, the organization or the billing account, and `tackler-resman-ro` holds no role on the `units` folder
- **AND** none of the three can create its stage's `default.tfstate`, use its stage's `default.tflock` or list the state bucket's object names
- **AND** `tackler-resman-ro` can no longer read the objects under `outputs/` other than `outputs/0-bootstrap.json`
- **AND** each still reads the objects under its own stage's prefix (`0-bootstrap/`, `1-resman/`, `2-workloads/`) and encrypts and decrypts with the key labelled `tackler-role=state-<stage>` of its own stage
- **AND** `tackler-resman-ro` reads the object `outputs/0-bootstrap.json`, and `tackler-workloads-ro` still reads the objects under `outputs/`

#### Scenario: Missing stage access is given
- **WHEN** the access sweep runs against an organization where none of the three read-only identities holds anything
- **THEN** afterwards each may read the objects under its own stage's prefix in the state bucket and encrypt and decrypt with its own stage's state key, `tackler-resman-ro` may read the object `outputs/0-bootstrap.json` and `tackler-workloads-ro` may read the objects under `outputs/`
- **AND** none of them holds anything else, and none may list the state bucket's object names

#### Scenario: Any other grant naming a read-only identity is removed
- **WHEN** the access sweep runs against an organization where `tackler-bootstrap-ro` also signs with the read-only App's key, reads `gandi-write`, lists the key ring and reads the bucket's objects under `1-resman/`, `tackler-resman-ro` also encrypts and decrypts with stage 0's state key and `tackler-workloads-ro` also holds `roles/viewer` on the `units` folder
- **THEN** afterwards they hold none of those six grants

#### Scenario: Minimal access is left as it is
- **WHEN** the access sweep runs against an organization where the three read-only identities and the `plan` environment already hold exactly their minimal access
- **THEN** it changes nothing and says there are no changes
