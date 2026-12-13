# Design

## Context

The mapping (`/mnt/project-files/tackler/cutover/mapping.md`) gives, per stage, main's address,
the rebuild's address, the import ID and a verdict (KEEP, MOVE, IMPORT, IN-PLACE, REPLACE,
DESTROY, MAIN-ONLY, NEW), main's state locations and encryption, and the live reads Q-1 to Q-14.
Facts that shape the approach:

- Main's states are encrypted with `key_provider "gcp_kms" "main"` / `method "aes_gcm" "main"`;
  the rebuild's with the names `stage`, same keys (found by the same labels). OpenTofu records the
  provider's name in the state, so the rebuild can't read main's states as they are, but can
  read them with its own method primary and main's as `fallback`, and write them with its own
  only (the pattern the new-organization run already uses to move its local state).
- The bucket is versioned (stage 0's code and main's), so a rewritten object keeps main's last
  state as a previous generation.
- Stage 0's code reads no data source. Stage 1's reads `outputs/0-bootstrap.json`, which only
  stage 0's first rebuild Apply writes; stage 2's reads `outputs/1-resman.json` and needs GitHub
  and Gandi tokens. So only stage 0's code can be planned or refreshed at cut-over time.
- Main's code is frozen: the set of addresses its states can hold is known and finite.

## Goals / Non-Goals

**Goals:** the decisions the specs leave open: where the job runs, how the rewrite is made safe
and previewable, how moves and imports are found, how a run is tied to its preview.

**Non-Goals:** the access sweep (unchanged, run after stage 0's first Apply); deleting main-only
objects by the one-off itself (stage 0's first Apply does, O-1); creating missing keys or accounts (O-3); any GitHub or Gandi call.

## Decisions

### 1. A third job of `gcp-bootstrap`, with the operator's own access

`gcp-bootstrap cutover`, run in Cloud Shell by an organization admin, like the other two jobs:
same settings, pinned OpenTofu download, label lookups and work directory
(`~/.tackler-bootstrap/<PROJECT>/cutover/`). Encrypting with all three state keys and writing all
three prefixes needs more than any one stage identity holds; the operator has it.

*Alternative:* the adopt mode of Setup · Apply (tackler#48, settled in the 2026-12-12 review).
Replaced by the owner's decision for a one-off; an approved workflow mode would carry a
privilege (rewrite any state) that is needed once.

### 2. Rehearse on a local copy, then write each state once

For each stage the program pulls main's state through the gcs backend (rebuild's method primary,
main's as fallback) into a local state in the work directory, encrypted with a one-time
passphrase (as the new-organization run's local state). It makes every change there with
OpenTofu's own state commands (`state mv`, `state rm`, `import`), refreshes stage 0 (`apply
-refresh-only` with the rebuild's stage 0 code and inputs, as Plan gives them: the
new-organization run's inputs plus `alert_email` from the cut-over's setting `ALERT_EMAIL`, main's
`GCP_ALERT_EMAIL`, handed to OpenTofu as `TF_VAR_alert_email` only and never printed; stage 0's
contact needs it, and its plan fails without it), then plans
stage 0 as Plan does (`-refresh=false`) to get the first Plan's differences. The preview prints
that and deletes the copy. A run does the same, then writes the copy to `<stage>/default.tfstate`
with the rebuild's encryption alone and reads it back.

The write: OpenTofu pushes the copy, in plain form (`tofu state pull` of the rehearsal's copy, or
of main's state for a stage without rehearsal), into a new local state encrypted with the stage's
configuration alone (a stage main has no state of: an `apply` of a `main.tf` holding only `terraform {}`, no
resource and the local backend, since OpenTofu refuses an apply with no configuration), and `gcloud storage
cp` copies that file to the object. Once a stage's state is written and read back the run prints
`Written and read back: gs://…/<stage>/default.tfstate` with the generation of main's state kept;
a stop after that names the stages already written (a run again leaves them as they are). A `state push` through the gcs backend would first read main's
object, which the stage's encryption alone can't decrypt.

*Alternatives:* operating on the bucket state in place (a stop midway leaves a half-converted
state Plan can read; the preview could not show the result); generated `moved`/`import`/
`removed` blocks in a copy of the code with one `tofu apply` (an apply would also make the
in-place changes and creates to live objects, which the one-off must not; `import` blocks are not
allowed in refresh-only mode).

### 3. Fixed tables from main's frozen code; imports found live

- **Moves:** a fixed table of main's addresses → the rebuild's (mapping §1, rows MOVE), per
  stage. Addresses the rebuild declares unchanged are kept.
- **Kept, the organization baseline:** stage 0 declares main's organization baseline at main's
  addresses (tackler PR 72, decided 2026-12-13: after the cut-over nothing live is unmanaged), so
  these entries are kept like any other: `google_folder.foundation` (it holds the seed project),
  `google_org_policy_policy.boolean[*]` and `.list[*]`, the administrator groups' grants
  (`google_organization_iam_member.groups[*]`, `google_billing_account_iam_member.groups[*]`),
  the logs project and everything in it (`random_string.logs`, `google_project.logs`,
  `google_project_service.logs[*]`, `google_logging_project_bucket_config.audit`,
  `google_logging_organization_sink.audit`, `google_project_iam_member.audit_sink`,
  `google_bigquery_dataset.billing`), the essential contacts
  (`google_essential_contacts_contact.org[*]`) and all twelve of the seed project's APIs
  (`google_project_service.seed`, `orgpolicy`, `logging` and `essentialcontacts` included).
- **Left for the first Apply to delete:** every entry of main's not declared by the rebuild
  stays at main's address (O-1 as decided 2026-12-13: nothing in the projects is production, so
  what the rebuild doesn't need is deleted, through a Plan the approver sees), and so do the
  grants it drops (O-2). What is left: main's six key-name random strings
  (`random_string.key[*]`), which have no live object, so their destroy touches nothing live.
- **Removals from state:** data sources only (`data.google_project.seed`, stage 2's
  `data.google_storage_bucket_object_content.resman`). An address no table knows stops the run.
- **Planned destroys (stage 0):** a grant the rehearsal's plan destroys is printed as a flagged
  destroy: from the tables when main's state holds it placed `Dropped` or `Deleted`, otherwise
  from the plan itself (a moved grant or a kept one whose role or member the configuration no
  longer names), so every destroy is shown once.
- **Imports (stage 0 only):** stage 0 is rehearsed unless an earlier run took it over: an empty
  state of main's is pushed into the copy like any other, and a missing one leaves the copy empty
  (no pull, no push), so every live object it declares is found. After moves and removals, each create in the rehearsal's plan
  whose object the live reads find (Q-2..Q-9) is imported with its ID, built per resource type
  (mapping's ID column; conditional bucket grants append the condition title, Q-11). The
  placeholder `outputs/1-resman.json` is never imported (O-4).
- **The organization baseline is imported too** (owner to review; decided 2026-12-13, task 1.51:
  after the cut-over nothing live is unmanaged). Main's stage 0 may be only part-applied, or its
  state empty, so the baseline's objects are looked up like the program's, by reads only, and
  each found is imported (IDs checked against google 8.12.0's and random 3.9.1's importers):
  `google_folder.foundation` (`folders/<id>`, by display name under the organization);
  `google_project.logs` (`projects/<id>`: label `tackler-role=audit-logs`, else main's display
  name `t49-logs` in `foundation`); `random_string.logs` (the project ID's suffix after `t49-`);
  `google_project_service.logs[*]` (`<logs>/<api>`, enabled services);
  `google_logging_project_bucket_config.audit` (`projects/<logs>/locations/<loc>/buckets/audit-logs`);
  `google_logging_organization_sink.audit` (`organizations/<org>/sinks/audit-logs`);
  `google_project_iam_member.audit_sink` (`<logs> roles/logging.bucketWriter <writer>`, the
  writer identity read from the sink, the binding from the project's policy);
  `google_bigquery_dataset.billing` (`projects/<logs>/datasets/billing_export`, read with
  `bq show --format=prettyjson <logs>:billing_export`, the Cloud SDK's bq CLI (GA gcloud has no
  dataset read): bq's `Not found: Dataset …`, on its standard output with a non-zero exit, is not
  live, any other failure stops naming the dataset);
  `google_org_policy_policy.boolean[*]`/`.list[*]` (`organizations/<org>/policies/<constraint>`,
  only a policy `gcloud org-policies list` shows set on the organization: a Google default is
  no object); the groups' grants and the seed project's APIs as the program's; and
  `google_essential_contacts_contact.org[*]` (its `name`, the contact whose email is
  `ALERT_EMAIL`, never printed). An object in the logs project is live only if the project is.
  random 3.9.1 imports a string with `upper` and `special` true, which stage 0 sets false and
  which force a new string (so a new project ID, refused by `prevent_destroy`): the rewritten
  state gives an imported `random_string` the settings of its planned create
  (`ImportedSettings`). *Alternative:* stop at once when main's stage 0 state is empty, leaving
  the baseline to be imported by hand.
- **Stages 1 and 2:** moves, removals and the rewrite only, from the tables; no refresh, no
  import (their code can't be planned yet). The preview lists their entries as carried over.

### 4. A run is tied to its preview

The preview records, in the work directory, each state object's generation and the change lines
it printed. A run recomputes them and stops when there is no record, a generation differs, or
the lines differ (as Apply compares its plan with the sealed one). Right before each write it
reads the object's generation again and stops if it moved, and the copy itself is conditional:
`gcloud storage cp --if-generation-match=<generation read>` (`=0` for a stage with no object), so
Cloud Storage refuses it (HTTP 412, which stops the run naming the stage) when anyone wrote the
object in between; no window is left.

### 5. Refusals chosen from the mapping

Stops (spec "A replacement or destroy other than a grant stops it" and the next two): a planned
replace or destroy of a non-grant (risks 2–4: key names vs labels, bucket ID form, `foundation`
and `t49-logs` left in state); a failing rehearsal plan (`prevent_destroy` hits); an unknown
address; a missing or doubled key of the seven (Q-3, O-3); missing `tackler-bootstrap-ro`/`-rw`
(stage 0's Plan and Apply run as them, so stage 0 can't create them); a `default.tflock` (main's
run under way or crashed, Q-2); a state unreadable with both methods; bucket versioning off (no
backup). The other four accounts, the secrets and the custom roles, if missing, are shown as
created by the first Apply (mapping NEW).

### 6. Pick-up by reading the bucket

A stage whose object reads with the rebuild's encryption alone and holds the previewed entries
is done and never written again; a `done` marker in the work directory ends later runs at once.

### 7. One test with the real OpenTofu

The fake tofu hid two refusals of OpenTofu's (an apply with no configuration, a precondition on
stage 0's contact). `tests/behaviour/gcp-bootstrap/cutover_realtofu_test.go` runs the local steps
with the `tofu` on PATH through the same API: the rehearsal against a missing stage 0 state (an
entry would make the refresh call Google Cloud) and the writes. gcloud and every gcs-backend call
stay fake; for the writes the runner swaps the rebuild's Cloud KMS key provider for a passphrase
provider of the same name, and reads each copied state with the real tofu to hand its entries to
the fixture's bucket. Every call but `init` gets proxies at a closed port.

## Risks / Trade-offs

- [Import ID formats (Q-11) differ in google 8.12.0] → the rehearsal's `tofu import` fails in the
  preview, which stops naming the address; nothing written.
- [Stages 1 and 2 are not refreshed (O-5 covers stage 0 only)] → main's design implies they were
  never applied (Q-4); if they hold entries, their first Plan compares with main's last-known
  values. Owner to review.
- [`github_label` `tackler:smoke` live at GitHub but in no state] → not imported (no GitHub call,
  the rebuild's provider has no import); stage 2's first Apply fails creating it; the owner
  deletes it by hand or it is imported later. Owner to review.
- [Folder `weave` live but not in stage 1's state] → stage 1's first Apply fails on a duplicate
  name; the preview can't see it without planning stage 1. Q-4 reads it before the run.
- [Refresh writes provider-computed values that differ in form from the rebuild's plan] → shown
  as in-place changes in the preview, which the owner reads before the run.
- [The operator can't encrypt with a stage's key] → that stage's write fails, the run stops
  naming it, and a later run picks up.

- [`bq` missing or not set up where the cut-over runs, or its not-found text different from
  `Not found: Dataset`] → the read of the billing dataset fails and the run stops naming it,
  nothing written; Cloud Shell has bq with the Cloud SDK. bq's first run in a home without
  `~/.bigqueryrc` may print a welcome and ask for a default project: the cut-over passes the
  project in the dataset's name; checked on the first real run.
- [A live logs project whose ID isn't `t49-` and six lowercase letters or digits] →
  `random_string.logs` can't hold it, so stage 0's first Plan would replace the project
  (`prevent_destroy` refuses it); the cut-over stops naming the project, nothing written
  (task 1.51a).

## Open Questions

- **What `PLAN=1` shows after a run that stopped midway** (owner to review; decided 2026-12-13
  without the owner, task 1.39a): the preview reads each stage's object with the stage's
  encryption alone first (`StageEncryption`); a stage that reads so and holds the entries the
  recorded preview showed (the run's pick-up check, Decision 6) is already taken over and is
  listed as "already taken over" with no change lines, and the remaining stages are previewed as
  usual. A stage that reads so but doesn't hold them (a write whose read-back failed, or no
  record) stops the preview, naming the stage and the differing entries. The new preview replaces `preview.json` (its entries for a taken-over stage are the ones
  it read), so the next run is tied to it. *Alternative:* refuse a preview after a stopped run
  and only allow a run (the operator then can't see what is left before writing it).

## Migration Plan

O-6, written into `docs/bootstrap.md`: live inventory (Q-1..Q-14) → stop main's workflows →
`PLAN=1 gcp-bootstrap cutover`, read → `gcp-bootstrap cutover` → set `GCP_SEED_PROJECT_NUMBER` →
Plan/Apply stage 0 → `gcp-bootstrap access` → Plan/Apply stage 1 → Plan/Apply stage 2 → delete
main's old repository variables. Rollback: restore each object's previous generation (main's
state) and keep running main.
