## MODIFIED Requirements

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
