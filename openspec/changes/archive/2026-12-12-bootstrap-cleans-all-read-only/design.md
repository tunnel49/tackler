# Design

## Context

See proposal.md, Why. The program (`cmd/gcp-bootstrap`, `internal/bootstrap`) follows the
archived change `2026-12-12-bootstrap-minimal-access`'s design (Decisions 1 to 9): settings
`PROJECT`, `ORG`, `BILLING`, `REPO`, `PLAN`; every read before any change; two managed members
swept on the policies it reads; one `add-`/`remove-iam-policy-binding` per change, additions
first; output lines per object; behaviour tests against a fixture "set up from main". This
change keeps all of that and widens what is managed. Only the decisions that change are written
here; anything not mentioned stays as that design says.

The target is stage 0 as it stands after `stage-0-grants-by-reference` and
`plan-finds-keys-by-label` (`tofu/0-bootstrap/access.tf`, `seed.tf`): read-only identities get
`roles/storage.objectViewer` on the bucket with title `<prefix> only` and the prefix-only
expression (no bucket-level clause), `tackler-workloads-ro` also `outputs only`; each state key
gives `roles/cloudkms.cryptoKeyEncrypterDecrypter` to its own stage's accounts; the `plan`
environment gets `roles/iam.serviceAccountTokenCreator` on each read-only account and the custom
role `projects/<seed>/roles/tacklerKeyLister` (only `cloudkms.cryptoKeys.list`) on the ring.

On main, `tackler-resman-ro` and `tackler-workloads-ro` also hold the first-state
(`roles/storage.objectCreator`, title `<prefix> first state`) and lock (`roles/storage.objectUser`,
title `<prefix> lock`) grants, a bucket read with the bucket-level clause, `tackler-resman-ro`
an `outputs only` read, and (`config/gcp/org.yaml`, `roots.units_folder`) `roles/browser` and
`roles/iam.securityReviewer` on the `units` folder. Main's program found that folder with
`gcloud resource-manager folders list --organization=<ORG> --filter=displayName=units`.

## Goals / Non-Goals

**Goals:**
- Sweep all three read-only identities and the `plan` environment to exactly stage 0's grants,
  on the objects the program already reads plus the `units` folder and the two other read-only
  accounts.
- Keep "creates nothing" and "one grant per call".

**Non-Goals:**
- Grants made by stages 1 and 2 on objects the program doesn't read (unit folders and
  projects): those stages own them in their state.
- The read-write identities, approved runs and every other principal (unchanged).
- A `plan` grant on a read-write account: the program doesn't read those accounts (as before);
  by the specs none exists.
- The general "no whole-object overwrites" rule and its tests across the repository (a later
  change); here only the program's own requirement.

## Decisions

### 1. Four managed members

The program manages `serviceAccount:tackler-<name>-ro@<PROJECT>.iam.gserviceaccount.com` for
`bootstrap`, `resman` and `workloads`, and the `plan` member (unchanged:
`principalSet://iam.googleapis.com/projects/<number>/locations/global/workloadIdentityPools/github/attribute.repo_env/<REPO>:plan`).
On every policy it reads, every binding naming one of the four that isn't wanted (table below)
is removed, and every wanted binding missing is added. A binding is role, member and condition
(title and expression), as before.

| Policy | Member | Role | Condition |
|---|---|---|---|
| each read-only account `tackler-<name>-ro` | `plan` | `roles/iam.serviceAccountTokenCreator` | |
| the key ring | `plan` | `projects/<PROJECT>/roles/tacklerKeyLister` | |
| the key labelled `tackler-role=state-<n>-<name>` | `tackler-<name>-ro` | `roles/cloudkms.cryptoKeyEncrypterDecrypter` | |
| the bucket | `tackler-<name>-ro` | `roles/storage.objectViewer` | title `<n>-<name> only`, expression `resource.name.startsWith("projects/_/buckets/<bucket>/objects/<n>-<name>/")` |
| the bucket | `tackler-workloads-ro` | `roles/storage.objectViewer` | title `outputs only`, expression `resource.name.startsWith("projects/_/buckets/<bucket>/objects/outputs/")` |

Stages: `0-bootstrap` (`bootstrap`), `1-resman` (`resman`), `2-workloads` (`workloads`). Every
row is stage 0's grant for the same pair, character for character (`impersonate`, `list_keys`,
`state`, `google_storage_bucket_iam_member.state` and `.outputs`), so stage 0 holds them
unchanged. A unit test pins each condition's text. The stage table (name, prefix, label) is
written once in `internal/bootstrap`.

Consequence of the bucket row: main's read with the bucket-level clause (same title, other
expression) differs from the wanted one, so it is removed and the prefix-only one added; the
preview shows the pair.

### 2. Reads

Decision 3 of the archived design, with these additions, all before any change:

1. After the project number: `gcloud iam roles describe tacklerKeyLister --project=<PROJECT>
   --format=json`. Not found (`IsNotFound`), or `deleted: true`: stop, `custom role
   tacklerKeyLister not found in <PROJECT>: apply stage 0 first (it creates the role); see
   docs/bootstrap.md`. `includedPermissions` other than exactly `cloudkms.cryptoKeys.list`
   (missing it, or any other): stop naming the extra permissions (or the missing one). The
   program never grants a role it hasn't checked (Decision 3).
2. Keys: exactly one key per label `tackler-role=state-0-bootstrap`, `state-1-resman`,
   `state-2-workloads` (the existing `exactlyOne` messages).
3. After the bucket: `gcloud resource-manager folders list --organization=<ORG>
   --filter=displayName=units --format=value(name)` (main's call); exactly one (none: `no
   folder named units in organization <ORG>`; two: `more than one folder named units found (…)`).
   The ID is the text after `folders/`. **(decided)** found by name, as main did, rather than a
   new `UNITS` setting: the operator gives nothing more, and a wrong or doubled folder stops
   the run.
4. Policies, in this order: seed project, organization, billing account, folder `units`
   (`gcloud resource-manager folders get-iam-policy <id>`), key ring, every key in listed
   order, bucket, `gandi-read`, `gandi-write`, then the accounts `tackler-bootstrap-ro`,
   `tackler-resman-ro`, `tackler-workloads-ro`. A missing read-only account stops the run
   naming it (as `tackler-bootstrap-ro` does today); the secrets stay optional.

Object kind `folder` (ID the numeric folder ID; heading `== folder <id>`), changed with
`gcloud resource-manager folders add-/remove-iam-policy-binding <id>` and `--condition=None` for
an unconditional binding, as the project and the organization (folder policies take
conditions, so gcloud asks otherwise).

### 3. The key listing role comes from stage 0; the program stops without it

The program grants `tacklerKeyLister` but doesn't create it. If the role is missing, it stops
before any change and says stage 0 must be applied first.

Why this works at the cut-over, with no chicken-and-egg: an organization set up from main gives
the `plan` environment `roles/cloudkms.viewer` on the ring, which holds
`cloudkms.cryptoKeys.list`. So the rebuild's Plan can list the keys before the program runs. The
order is: (1) the rebuild's Plan and Apply take over stage 0 (the cut-over work, tackler#48);
Apply's first apply of stage 0 creates `tacklerKeyLister` and grants it to the `plan`
environment (Apply's own `roles/cloudkms.viewer` and `tackler-bootstrap-rw` need nothing from
the program); (2) the program, with `PLAN=1`, then for real, removes main's extras, including
`plan`'s `roles/cloudkms.viewer`. Additions run before removals, so if the grant is missing the
program adds it before it removes the viewer role, and Plan never loses its listing.

Alternative: the program creates the role itself (`gcloud iam roles create`, a create and not
an overwrite) as a narrow exception to "creates nothing". Rejected: the role's definition
would be written twice (program and stage 0), stage 0 would then have to adopt a role it didn't
create, and it removes nothing the cut-over order doesn't already give. This is no departure
from what the owner decided (the program creates nothing). Only the run order is new, and it
goes into `docs/bootstrap.md` and the cut-over items. Checking the role's permissions keeps a
wider role made by hand from being granted to `plan`.

### 4. One grant per call (owner rule, designed for now)

Unchanged mechanics (archived Decision 5): each change is one `add-iam-policy-binding` or
`remove-iam-policy-binding` call naming one member, one role and one condition. The program
never calls `set-iam-policy`, `roles update`, or any call that replaces a whole policy or
object, and it creates nothing. The behaviour test reads the recorded calls: every changing call
is an add or remove of one binding, the number of them equals the change lines, and none
contains `set-iam-policy`. A unit test keeps the command forms. The later repository-wide rule
can reuse this test.

### 5. Output

Unchanged (archived Decision 6). Folder kind added (Decision 2). The ending and the stop
messages keep main's words.

### 6. Tests: the fixture "set up from main" grows

`tests/behaviour/gcp-bootstrap/` keeps its test values (archived Decision 7) and adds: keys
`t49-st1aaa` and `t49-st2aaa` are the stage 1 and 2 state keys (already listed with their
labels); folder `units` with ID `200000000001`; the custom role `tacklerKeyLister` in the seed
project with exactly `cloudkms.cryptoKeys.list` (as stage 0 leaves it). "Set up from main" now
also holds:
- on the bucket, for `tackler-resman-ro` and `tackler-workloads-ro`, main's prefix read (with
  the bucket-level clause), first-state and lock grants, and the `outputs only` read of both;
  `tackler-bootstrap-ro`'s read with the bucket-level clause (already there);
- on folder `units`: `tackler-resman-ro`'s `roles/browser` and `roles/iam.securityReviewer`,
  `tackler-resman-rw`'s `roles/resourcemanager.folderAdmin`, an admin group's role;
- on the state keys of stages 1 and 2: their stage's two accounts;
- on the accounts `tackler-resman-ro` and `tackler-workloads-ro`: `plan`'s
  `roles/iam.serviceAccountTokenCreator`;
- on the ring: main's `roles/cloudkms.viewer` for `plan` (already), and no `tacklerKeyLister`
  grant (it comes from the program in that fixture, which the run's lines show).

A test where the role is missing answers `gcloud iam roles describe` with a NOT_FOUND error; one
where it allows more answers a role with an extra permission. The replay helper and the check
"changes nothing" stay as they are; "changes nothing" also covers `roles create`.

### 7. Unit tests next to the code

`internal/bootstrap`: the wanted table for each stage (the conditions' text against stage 0's),
the role check (missing, deleted, extra and missing permission), the folder object's command
forms, and that no changing command other than add and remove of one binding is ever built.

## Risks / Trade-offs

- [The wanted table is written in two places, stage 0's HCL and the program] → unit tests pin
  the program's text; a mismatch shows as a removal plus an addition in the preview, which the
  owner reads before the run.
- [The program is run before stage 0's first apply] → it stops on the missing role, changing
  nothing; `docs/bootstrap.md` gives the order.
- [`gcloud iam roles describe` and `resource-manager folders` output field names, and the
  `--condition=None` form on folders, are untested on real gcloud] → first-run checks
  (`docs/owner-review.md`); the preview only reads.
- [Removing `tackler-resman-ro`'s folder roles breaks main's stage 1 Plan] → a cut-over step,
  as before: run only once the rebuild has replaced main.
- [A grant someone added by hand to a read-only identity on purpose is swept] → by the specs
  none may exist; the preview lists every removal.

## Migration Plan

Nothing is run by this change. Cut-over order (docs/bootstrap.md, docs/owner-review.md): the
rebuild's Plan replaces main's (it lists keys with main's `roles/cloudkms.viewer`); stage 0 is
taken over and applied (it creates `tacklerKeyLister` and grants it); then the program, first
with `PLAN=1`. Rollback: grant back by hand from the preview's lines, or run main's program and
stage 0 again.
