## Context

See proposal.md (Why). Stage 0 on this branch holds only who may do what, the folder `units` and
what it hands on. Main's `tofu/0-bootstrap/organization.tf` and `config/gcp/org.yaml` hold the
baseline this change brings back; main's state for those objects is carried over at the cut-over
(tackler PR 67), so the addresses and keys main's state uses matter as much as the names.

## Goals / Non-Goals

**Goals:** the baseline as spec `organization-baseline` states it, under main's names, IDs and
(where possible) resource addresses; the first run on a new organization unchanged in what it
creates.

**Non-Goals:** adopting objects (tackler issue 48); the new-organization gaps listed in the
proposal; managing the seed project, the Cloud Identity groups or the billing export switch;
data-access logging.

## Decisions

### 1. Main's resource addresses and instance keys

The baseline keeps main's addresses so the cut-over carries main's entries over as they are:
`google_folder.foundation`, `random_string.logs`, `google_project.logs`,
`google_project_service.logs["<api>"]`, `google_logging_project_bucket_config.audit`,
`google_logging_organization_sink.audit`, `google_project_iam_member.audit_sink`,
`google_bigquery_dataset.billing`, `google_org_policy_policy.boolean["<constraint>"]`,
`google_org_policy_policy.list["<constraint>"]`, `google_organization_iam_member.groups["<group>
<role>"]`, `google_billing_account_iam_member.groups["<group> <role>"]`,
`google_essential_contacts_contact.org["alerts"]`, and the seed APIs as
`google_project_service.seed["<api>"]`. `hashicorp/random` comes in at main's 3.9.1, as stage 2
has it. An address that has to differ is fine (it gets a `moved` block or is moved at the
cut-over) but needs its reason written here.

Differences from main, all updates in place: the logs project and the dataset gain stage 0's
labels (`managed-by`, `tackler-stage`; main's `tackler-root` goes, as for stage 0's other
objects); the logs project gains `prevent_destroy` beside main's `deletion_policy = "PREVENT"`;
the seed APIs keep spec-first's `disable_dependent_services = false`; the logs project's APIs
(`google_project_service.logs`) gain `disable_dependent_services = false` too (the scenario "The
logs project's APIs are on" asks for it; main leaves it unset).

### 2. The alert address: an optional, sensitive input checked where it is used

`alert_email` is an input with no value by default, marked sensitive (not ephemeral: the
contact keeps the address in the state). The contact refuses a plan without it. So a full plan
without the address fails naming it, while the first run, limited to `bootstrap.targets`, plans
no contact and needs no address; the bootstrap program is not changed. `stage plan` and
`stage apply` treat `alert_email` like every declared input and stop without `ALERT_EMAIL`.

- Over a required input: OpenTofu asks for every required input even in a limited plan, so the
  bootstrap program would need a new setting it never uses, or a stand-in value.
- Over a non-sensitive input: Plan's text goes to the run's log and summary; the owner's rule is
  that a personal address is not in the repository, and logs are close to it.

### 3. The seed project's new APIs stay in the seed's API set

`orgpolicy`, `logging` and `essentialcontacts` join `google_project_service.seed`, main's
address. That resource is in `bootstrap.targets`, so a first run turns these three on too, as
it does every seed API (spec `bootstrap-targets`, "The bootstrap set turns on the APIs it
needs"). Turning an API on creates nothing and costs nothing; the bootstrap set gains no object
of the baseline.

- Over a separate resource outside the bootstrap set: departs from main's addresses (a `moved`
  per API at the cut-over) for no gain in what the first run makes.

### 4. Stricter configuration than main

- A group entry must be a bare address; one with a member type (`user:`, `serviceAccount:`, ...)
  is refused. Main prefixed `group:` to whatever was listed, so a person could not be named
  there either, but a typo like `user:...` produced a nonsense member.
- `contacts` takes only `alerts`. Main let any other key stand for a literal address, which
  would put an address in the repository.
- Main's `policies.bootstrap` and `policies.google_defaults` lists (import bookkeeping) are not
  carried over: spec-first adopts nothing; the new-organization gap is in the proposal.

### 5. The sink's grant is on the logs project, as on main

The sink's identity holds `roles/logging.bucketWriter` on the logs project (main's grant), not a
grant limited to the bucket `audit-logs`. The logs project holds no other user bucket, and a
condition on the grant would be a difference from main's state entry.

## Risks / Trade-offs

- The dataset is declared without access entries, so its access list stays Google's default
  and is not written by stage 0 (no whole-ACL write, spec `stage-code`) → noted in the stage's
  comments; a later change that needs dataset access uses member grants.
- `GCP_ALERT_EMAIL` must be set before stage 0's next Plan, or Plan stops naming `ALERT_EMAIL`
  → docs/bootstrap.md says so.
- Stage 0's tests now need `hashicorp/random` in the test mirror (stage 2 already does).
- New organization: three policies already exist and `foundation` holds the seed project only
  by hand → proposal, Known gaps; owner to decide (issue 48 or the bootstrap).

## Migration Plan

None in this change: the cut-over (tackler PR 67) carries main's state entries to these
addresses. A Plan of stage 0 after the cut-over should then show only the in-place label changes
of Decision 1 and the seed APIs' `disable_dependent_services`.

## Open Questions (owner to review; record in docs/owner-review.md)

1. Decision 2: the alert address optional for a limited plan and sensitive in plans.
2. Decision 3: the first run turns on the three new seed APIs too (point 11 of the request read
   as "no baseline object", not "no API").
3. Decision 4: group entries refused with a member type; `alerts` the only contact; main's
   import lists dropped.
4. Decision 5: the sink's writer grant on the whole logs project, as main, not on the bucket.
5. Spec `organization-baseline`, "The baseline's grants name no Tackler identity" and
   `stage-access`'s new requirement pin `org.yaml`'s current roles for `tackler-bootstrap-rw`;
   narrowing them later needs a spec change.
