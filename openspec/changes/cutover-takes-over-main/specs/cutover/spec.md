# Spec Delta

## Purpose

What the cut-over (`gcp-bootstrap cutover`) does: the one-off, run by hand by an organization
admin, that takes over the objects of an organization set up from main and rewrites main's
OpenTofu states into the rebuild's layout, changing only states, so the rebuild's first Plan shows
only real differences.

## ADDED Requirements

### Requirement: The cut-over takes main's states over
After a run, each stage's state at `<stage>/default.tfstate` in the state bucket SHALL be
readable with the encryption Plan gives that stage alone, SHALL be encrypted with the same key
main's state of that stage used, and SHALL hold every object main's state held that the rebuild
manages, at the rebuild's address, with the same ID.

#### Scenario: Main's states end in the rebuild's layout
- **WHEN** the cut-over runs without `PLAN=1` against an organization set up from main
- **THEN** afterwards `0-bootstrap/default.tfstate`, `1-resman/default.tfstate` and `2-workloads/default.tfstate` are each read by OpenTofu with the encryption Plan gives that stage (the key labelled `tackler-role=state-<stage>`, enforced, no fallback)
- **AND** the entry main held at `google_project_iam_member.seed["bootstrap-rw roles/iam.serviceAccountAdmin"]` is at `google_project_iam_member.stage["bootstrap-rw roles/iam.serviceAccountAdmin"]` with the same ID, and no address of main's that the rebuild names differently is left

#### Scenario: Entries the rebuild keys differently are moved
- **WHEN** the cut-over runs without `PLAN=1` against an organization whose stage 0 state holds `google_kms_crypto_key_iam_member.app_sign["labels apply"]` and `google_secret_manager_secret_iam_member.gandi["gandi-write apply"]`, and whose stage 1 state holds `google_folder_iam_member.workloads["weave rw roles/resourcemanager.projectCreator"]`
- **THEN** afterwards they are at `google_kms_crypto_key_iam_member.app_sign["labels"]`, `google_secret_manager_secret_iam_member.gandi["gandi-write"]` and `google_folder_iam_member.unit["weave roles/resourcemanager.projectCreator"]`

#### Scenario: Entries at the same address are kept
- **WHEN** the cut-over runs without `PLAN=1` against an organization whose stage 0 state holds `google_folder.units` and `google_kms_crypto_key.state["resman"]`
- **THEN** afterwards both are at the same addresses with the same IDs

### Requirement: Live objects in no state are imported
The cut-over SHALL add to stage 0's state each object that stage 0's code declares, that exists
live and that is in no state, under its stage 0 address, and SHALL leave an object that doesn't
exist live for the first Apply to create. It SHALL not import `outputs/1-resman.json`.

#### Scenario: A program-made object outside main's state is imported
- **WHEN** the cut-over runs without `PLAN=1` against an organization where the folder `units` and the grant of `roles/billing.admin` to `tackler-bootstrap-rw` exist live but main's stage 0 state holds neither
- **THEN** afterwards stage 0's state holds `google_folder.units` with that folder's ID and `google_billing_account_iam_member.stage["bootstrap-rw roles/billing.admin"]`
- **AND** neither object was created or changed

#### Scenario: A baseline object outside main's state is imported
- **WHEN** the cut-over runs without `PLAN=1` against an organization where the folder `foundation` and the logs project exist live but main's stage 0 state holds neither
- **THEN** afterwards stage 0's state holds `google_folder.foundation` with that folder's ID, `google_project.logs` with the project's ID and `random_string.logs` with the project ID's random suffix
- **AND** neither object was created or changed

#### Scenario: A logs project whose ID stage 0 can't hold stops it
- **WHEN** the cut-over runs, with or without `PLAN=1`, against an organization where the logs project exists live with an ID that isn't `t49-` followed by six lowercase letters or digits, and main's stage 0 state doesn't hold it
- **THEN** it stops, naming the project
- **AND** no state was written

#### Scenario: An empty or missing stage 0 state is rehearsed
- **WHEN** the cut-over runs without `PLAN=1` against an organization where `0-bootstrap/default.tfstate` is an empty state written by main, or doesn't exist, and the folder `units` and the grant of `roles/billing.admin` to `tackler-bootstrap-rw` exist live
- **THEN** afterwards stage 0's state holds `google_folder.units` with that folder's ID and `google_billing_account_iam_member.stage["bootstrap-rw roles/billing.admin"]`

#### Scenario: An object that isn't live is left for the first Apply
- **WHEN** the cut-over previews an organization set up from main that has no custom role `tacklerKeyLister`
- **THEN** it lists `google_project_iam_custom_role.key_lister` among the objects stage 0's first Apply will create, and a run adds no entry for it

#### Scenario: A live lookup that fails stops it
- **WHEN** the cut-over, with or without `PLAN=1`, looks up whether an object stage 0's first Plan would create is live, and the read fails for a reason other than the object not existing
- **THEN** it stops, naming the object
- **AND** no state was written

#### Scenario: The placeholder handed-on object is not imported
- **WHEN** the cut-over runs against an organization where `outputs/1-resman.json` holds main's placeholder and no state holds it
- **THEN** afterwards no state holds `outputs/1-resman.json`
- **AND** the preview lists `google_storage_bucket_object.outputs` among the objects stage 1's first Apply will create, saying it writes over the existing object

### Requirement: Objects the rebuild doesn't manage stay in the state to be deleted
The cut-over SHALL keep in the state, at main's address, every entry of main's that the rebuild
doesn't declare, so that the stage's first Apply deletes the object and its Plan shows it.

#### Scenario: Main-only objects stay in the state to be deleted
- **WHEN** the cut-over runs without `PLAN=1` against an organization whose stage 0 state holds `random_string.key["state-1-resman"]` and `random_string.key["app-labels"]`
- **THEN** afterwards stage 0's state still holds both at those addresses
- **AND** the preview lists them among the objects stage 0's first Apply will destroy, flagged
- **AND** no call deletes or changes either of them

### Requirement: Main's organization baseline is kept
The cut-over SHALL keep at main's addresses, with the same IDs, the entries of main's
organization baseline, which stage 0 declares at the same addresses: the folder `foundation`, the
organization policies, the grants to the administrator groups, the logs project with its APIs,
audit log bucket, sink, sink grant and billing dataset, its random ID suffix, the essential
contacts, and all of the seed project's APIs. It SHALL remove data sources from the state.

#### Scenario: The organization baseline is kept
- **WHEN** the cut-over runs without `PLAN=1` against an organization whose stage 0 state holds `google_folder.foundation`, `google_project.logs`, `google_org_policy_policy.boolean["iam.disableServiceAccountKeyCreation"]`, `google_organization_iam_member.groups["…"]`, `google_essential_contacts_contact.org["alerts"]` and `google_project_service.seed["logging.googleapis.com"]`
- **THEN** afterwards stage 0's state holds all of them at the same addresses with the same IDs
- **AND** no call changes any of them
- **AND** the preview has no line for any of them

#### Scenario: Data sources leave the state
- **WHEN** the cut-over runs without `PLAN=1` against an organization whose stage 2 state holds `data.google_storage_bucket_object_content.resman`
- **THEN** afterwards stage 2's state doesn't hold it

### Requirement: Grants the rebuild drops stay in the state
An entry of main's for a grant to `tackler-bootstrap-ro`, `tackler-resman-ro`,
`tackler-workloads-ro` or the `plan` environment that the rebuild doesn't declare SHALL stay in
the state at its address, so that the stage's first Apply removes the grant and its Plan shows it.

#### Scenario: A dropped read-only grant stays for the first Apply
- **WHEN** the cut-over runs without `PLAN=1` against an organization whose stage 0 state holds `google_project_iam_member.seed["bootstrap-ro roles/viewer"]` and `google_kms_crypto_key_iam_member.app_sign["readonly plan"]`
- **THEN** afterwards stage 0's state still holds both at those addresses
- **AND** the preview lists both among the objects stage 0's first Apply will destroy, flagged

### Requirement: Stage 0's rewritten state matches the live objects
Before it writes stage 0's state, the cut-over SHALL refresh it against the live objects with the
rebuild's stage 0 code, so that an entry holds what Google Cloud returns now, not main's last
known value.

#### Scenario: A kept entry holds the live value
- **WHEN** the cut-over runs without `PLAN=1` against an organization whose identity pool `github` has a description different from the one in main's stage 0 state
- **THEN** afterwards stage 0's state holds the pool's live description

### Requirement: The cut-over changes only states
The cut-over SHALL create, change or delete no Google Cloud object other than the three state
objects, SHALL make no `gcloud` call that changes anything, and SHALL make no call to GitHub or
Gandi and be given no GitHub or Gandi credential.

#### Scenario: A run changes only the states
- **WHEN** the cut-over runs without `PLAN=1` against an organization set up from main
- **THEN** every `gcloud` call it makes only reads, and no OpenTofu call it makes applies a change to an object (only state moves, removals, imports and a refresh)
- **AND** no OpenTofu call it makes is given a GitHub or Gandi token

### Requirement: The cut-over preview shows every change and makes none
With `PLAN=1`, the cut-over SHALL read the live objects and main's states and print per stage:
the moves (old address → new), the imports (address = ID), the data sources dropped from the
state, the objects the first Apply will create, the expected in-place changes, and every
replacement or destroy, flagged; then where each state will be written and with which key. It
SHALL change nothing.

#### Scenario: The preview lists the changes per stage
- **WHEN** the cut-over runs with `PLAN=1` against an organization set up from main
- **THEN** it prints, under a heading per stage, each move as `<old address> → <new address>`, each import as `<address> = <ID>`, each data source dropped from the state (saying the stage's code reads it again), each object the first Apply will create, each in-place change the first Plan will show, and each replacement or destroy, flagged
- **AND** it prints, for each stage, `gs://<bucket>/<stage>/default.tfstate`, the key labelled `tackler-role=state-<stage>` and the version of main's state that will be kept

#### Scenario: A planned destroy no table lists is flagged
- **WHEN** the cut-over runs with `PLAN=1` against an organization where stage 0's first Plan after the rewrite would destroy the grant `google_organization_iam_member.groups["gcp-organization-admins roles/iam.organizationRoleViewer"]`, which main's state holds at that address
- **THEN** it lists that grant under the heading of `0-bootstrap` among the objects stage 0's first Apply will destroy, flagged, once

#### Scenario: The intended replacements are flagged
- **WHEN** the cut-over runs with `PLAN=1` against an organization set up from main
- **THEN** it flags `google_storage_bucket_iam_member.state["bootstrap-ro"]`, `["resman-ro"]`, `["workloads-ro"]` and `["resman-rw"]` as replaced at stage 0's first Apply

#### Scenario: The preview changes nothing
- **WHEN** the cut-over runs with `PLAN=1` against an organization set up from main
- **THEN** it exits 0, makes no `gcloud` call that changes anything, writes no object in the state bucket, and leaves no copy of a state behind

### Requirement: A run makes exactly the previewed changes
A run SHALL make the changes of the last preview on the same seed project, printing the same
lines, and SHALL stop, changing nothing, when there was no preview, or when a state or the
changes it computes differ from what that preview read and showed.

#### Scenario: A run prints what the preview showed
- **WHEN** the cut-over runs without `PLAN=1` after a preview of the same organization
- **THEN** it prints the same change lines as the preview and ends by saying the states are taken over

#### Scenario: A run without a preview stops
- **WHEN** the cut-over runs without `PLAN=1` on a seed project where no preview was made
- **THEN** it exits non-zero saying to run it with `PLAN=1` first, and changes nothing

#### Scenario: A state changed since the preview stops it
- **WHEN** the cut-over runs without `PLAN=1` after a preview, and `0-bootstrap/default.tfstate` has been written since
- **THEN** it exits non-zero naming `0-bootstrap` and saying to preview again, and changes nothing

#### Scenario: Changes that differ from the preview stop it
- **WHEN** the cut-over runs without `PLAN=1` after a preview, and an object stage 0 declares that wasn't live at the preview now exists
- **THEN** it exits non-zero saying the changes differ from the preview, and changes nothing

### Requirement: A replacement or destroy other than a grant stops it
The cut-over SHALL stop with a non-zero exit, naming each address and changing nothing, when
stage 0's first Plan after the rewrite would replace or destroy anything but a grant or an object
the rebuild doesn't manage, when that
Plan fails, or when an address in main's state is neither the rebuild's nor one it can place.

#### Scenario: A planned replacement of a kept object stops it
- **WHEN** the cut-over runs, with `PLAN=1` or without, against an organization where stage 0's first Plan after the rewrite would replace `google_kms_crypto_key.state["resman"]`
- **THEN** it exits non-zero naming that address, and changes nothing

#### Scenario: A plan that fails stops it
- **WHEN** stage 0's first Plan after the rewrite fails during the cut-over
- **THEN** it exits non-zero naming the stage with OpenTofu's error, and changes nothing

#### Scenario: An address it can't place stops it
- **WHEN** the cut-over runs against an organization whose stage 1 state holds `google_folder.extra`
- **THEN** it exits non-zero naming `1-resman` and `google_folder.extra`, and changes nothing

### Requirement: Missing keys or accounts stop it
The cut-over SHALL create no Google Cloud object. It SHALL stop with a non-zero exit, naming
each and changing nothing, when one of the seven keys stage 0 finds by label (three state keys,
four App keys) is missing or found twice, or when `tackler-bootstrap-ro` or
`tackler-bootstrap-rw`, which stage 0's Plan and Apply run as, is missing.

#### Scenario: A missing key stops it
- **WHEN** the cut-over runs against an organization with no key labelled `tackler-role=state-2-workloads` or `tackler-role=app-labels`
- **THEN** it exits non-zero naming both labels, creates nothing and changes nothing

#### Scenario: A key found twice stops it
- **WHEN** the cut-over runs against an organization with two keys labelled `tackler-role=state-1-resman`
- **THEN** it exits non-zero naming both keys, and changes nothing

#### Scenario: A missing bootstrap account stops it
- **WHEN** the cut-over runs against an organization without `tackler-bootstrap-rw`
- **THEN** it exits non-zero naming that account, creates nothing and changes nothing

#### Scenario: Other missing accounts are left for the first Apply
- **WHEN** the cut-over previews an organization without `tackler-resman-ro`
- **THEN** it lists `google_service_account.tackler["resman-ro"]` among the objects stage 0's first Apply will create, and does not stop

### Requirement: A state that can't be taken over safely stops it
The cut-over SHALL stop with a non-zero exit, naming the stage and changing nothing, when a
stage's state is locked, when it can't be read with main's encryption or the rebuild's, when it
can't tell whether a stage's state exists, or when the state bucket keeps no previous versions.

#### Scenario: A locked state stops it
- **WHEN** the cut-over runs against an organization where `gs://<bucket>/1-resman/default.tflock` exists
- **THEN** it exits non-zero naming `1-resman` and the lock, and changes nothing

#### Scenario: An unreadable state stops it
- **WHEN** the cut-over runs against an organization whose stage 0 state can be read with neither main's encryption nor the rebuild's
- **THEN** it exits non-zero naming `0-bootstrap`, and changes nothing

#### Scenario: A bucket without versions stops it
- **WHEN** the cut-over runs against an organization whose state bucket has versioning off
- **THEN** it exits non-zero saying main's states could not be kept, and changes nothing

### Requirement: Main's states are kept as previous versions
Each state the cut-over rewrites SHALL leave main's last state as a previous version of the same
object, readable with main's encryption, and the run SHALL print which version that is.

#### Scenario: Main's state stays readable after the run
- **WHEN** the cut-over runs without `PLAN=1` against an organization set up from main
- **THEN** for each rewritten stage it prints the version of `<stage>/default.tfstate` that holds main's state
- **AND** that version is still in the bucket, unchanged

### Requirement: The other stages' states are rewritten or started
For stages `1-resman` and `2-workloads`, the cut-over SHALL rewrite a state main left (empty or
not) into the rebuild's encryption with its moves and removals, and SHALL create a missing one as
an empty state with the encryption Plan gives that stage.

#### Scenario: A missing state is started
- **WHEN** the cut-over runs without `PLAN=1` against an organization where `2-workloads/default.tfstate` doesn't exist
- **THEN** afterwards it exists, holds no resource and is read with the encryption Plan gives `2-workloads` alone

#### Scenario: An empty state of main's is rewritten
- **WHEN** the cut-over runs without `PLAN=1` against an organization where `1-resman/default.tfstate` is an empty state written by main
- **THEN** afterwards it holds no resource and is read with the encryption Plan gives `1-resman` alone

### Requirement: Every written state is read back
After writing a stage's state, the cut-over SHALL read it with the encryption Plan gives that
stage alone and check that it holds the entries the preview showed, before it goes on; a failed
write or read-back SHALL stop it naming the stage.

#### Scenario: A state that can't be read back stops it
- **WHEN** reading back the state of `0-bootstrap` with the stage's encryption alone fails during the cut-over
- **THEN** it exits non-zero naming `0-bootstrap` and the read-back, and does not say the states are taken over

#### Scenario: A stop after a write names the states written
- **WHEN** the cut-over runs without `PLAN=1` and writing the state of `1-resman` fails after the state of `0-bootstrap` was written and read back
- **THEN** it printed a line for `gs://<bucket>/0-bootstrap/default.tfstate` once that state was written and read back
- **AND** it exits non-zero naming `1-resman`, and saying the state of `0-bootstrap` is already written

### Requirement: A stopped cut-over is picked up
Run again after a run that stopped, the cut-over SHALL leave alone each state it already wrote
and read back, and continue with the rest; a preview after such a run SHALL list each of those
states as already taken over and preview the rest. Run again after a run that finished, it SHALL
say the states are taken over and change nothing.

#### Scenario: A stopped run is picked up
- **WHEN** the cut-over runs again without `PLAN=1` after a run that wrote stage 0's state and stopped writing `1-resman`'s
- **THEN** it reads stage 0's state with the rebuild's encryption alone and writes nothing there
- **AND** it rewrites `1-resman` and `2-workloads` and says the states are taken over

#### Scenario: A preview after a stopped run shows what is left
- **WHEN** the cut-over runs with `PLAN=1` after a run that wrote stage 0's state and stopped writing `1-resman`'s
- **THEN** it reads stage 0's state with the rebuild's encryption alone, lists `0-bootstrap` as already taken over with no change lines, and lists the changes of `1-resman` and `2-workloads` as a preview does
- **AND** it changes nothing, and a run without `PLAN=1` after it makes the changes it listed and says the states are taken over

#### Scenario: A preview after a stopped run stops on a state that doesn't hold what was previewed
- **WHEN** the cut-over runs with `PLAN=1` after a run that wrote stage 0's state, found on reading it back that it doesn't hold the entries the preview showed, and stopped
- **THEN** it exits non-zero naming `0-bootstrap` and saying its state doesn't hold the entries the preview showed, and changes nothing

#### Scenario: A finished run changes nothing
- **WHEN** the cut-over runs again, with `PLAN=1` or without, after a run that finished
- **THEN** it says the states are already taken over, exits 0, writes nothing and makes no changing call

### Requirement: The cut-over needs its settings and the pinned OpenTofu
The cut-over SHALL need `PROJECT`, `ORG`, `BILLING`, `REPO_ID`, `OWNER_ID` and `ALERT_EMAIL`,
`REPO_ID` and `OWNER_ID` digits only, taking `REPO` as `tunnel49/tackler` when unset, and SHALL
stop naming each one missing or malformed before any call or download. It SHALL run only the
pinned OpenTofu, checked against its pinned SHA-256.

#### Scenario: Missing settings stop it before any call
- **WHEN** the cut-over starts without `ORG`, `OWNER_ID` and `ALERT_EMAIL`
- **THEN** it exits non-zero naming the three, calls neither `gcloud` nor `tofu` and downloads nothing


#### Scenario: A release that doesn't match its pin stops it
- **WHEN** the cut-over starts and the release it downloads doesn't match the pinned SHA-256
- **THEN** it exits non-zero saying the download doesn't match its pin, and makes no `tofu` call

### Requirement: The alert address reaches stage 0 unprinted
The cut-over SHALL give stage 0's rehearsal the address in `ALERT_EMAIL` (main's
`GCP_ALERT_EMAIL`, the address stage 0's essential contact gets) as stage 0's input
`alert_email`, and SHALL never print it.

#### Scenario: The alert address reaches stage 0 and is never printed
- **WHEN** the cut-over runs, with `PLAN=1` or without, with `ALERT_EMAIL` set
- **THEN** stage 0's rehearsed refresh and plan are given that address as stage 0's input `alert_email`
- **AND** the address appears nowhere in what it prints
