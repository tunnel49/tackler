## Why

The owner's rule for the cut-over: afterwards nothing that is live is unmanaged. Main's stage 0
also manages the organization baseline (the `foundation` folder, the organization policies, the
logs project with the audit sink and the billing export dataset, the admin groups' roles and
Google's contacts); the rebuild left it out to get Plan and Apply right first. Without it these
objects would stay live with nobody managing them after the cut-over, and rules such as "no
service account keys" and "EU locations only" could change without a plan showing it (change
request 11, tackler issue 49).

## What Changes

- Stage 0 makes the folder `foundation` directly under the organization; a plan never deletes
  or replaces it.
- The admin groups `config/gcp/org.yaml` lists get their roles on the organization and the
  billing account, as groups only; an entry that names a person or another kind of member is
  refused. Main's two groups and their roles move into the configuration unchanged.
- The organization policies the configuration lists are in force organization-wide: main's
  nine on/off rules and `gcp.resourceLocations` = `in:eu-locations`. A rule taken out of the
  configuration shows in the plan as that rule lifted.
- The logs project: ID `t49-` and six random characters, made once and kept in stage 0's state
  (the intended exception to stage 0's "no random name" rule, for the reason unit projects
  have); display name from the configuration (`t49-logs`); in `foundation`; linked to the billing
  account; labelled as stage 0's with `tackler-role=audit-logs`, `integrity-tier=control`,
  `data-class=confidential`; never deleted or replaced. Its APIs `logging` and `bigquery` are
  turned on and never off.
- The log bucket `audit-logs` in the logs project, in the stage's location, keeping logs for the
  configured number of days (365). The organization sink `audit-logs` sends every project's
  audit logs, present and future, to it; the sink's identity may write to it and gets nothing
  else. Data-access logging stays off.
- The dataset `billing_export` in the logs project, in the EU. Turning the export on stays a
  console click, documented.
- Google's security, billing and outage mail goes to the contacts the configuration lists. The
  configuration says only `alerts`; the address is a new setting `ALERT_EMAIL` (from the kept
  repository variable `GCP_ALERT_EMAIL`), which joins the values that reach Plan and Apply as
  the stage input `alert_email`. It is never in the repository, and a plan's text doesn't show it.
- Stage 0 also turns on `orgpolicy`, `logging` and `essentialcontacts` in the seed project, never
  off (main's list).
- Stage 0's read-write identity already holds the roles all this needs (unchanged
  configuration, now checked); no read-only identity gains anything; planning stage 0 still reads
  only its state (no data source).
- None of the baseline joins `bootstrap.targets`: it comes with stage 0's first ordinary Apply, and
  the first run needs no alert address. (The three seed APIs above do get turned on by the first
  run, since all of stage 0's seed APIs are one object set there; design.md Decision 3.)
- An organization policy is a whole write per rule, with no call for a part of it; spec
  `object-writes` allows it, as it allows a Gandi record set.
- Names, IDs and resource addresses are main's, so the cut-over (tackler PR 67) carries main's
  state entries over and nothing is made a second time or left behind.

### Known gaps (follow-ups, not solved here)

- **New organization: three policies Google sets itself.** On a new organization Google already
  sets `iam.disableServiceAccountKeyUpload`, `iam.automaticIamGrantsForDefaultServiceAccounts` and
  `storage.uniformBucketLevelAccess`; creating a policy that exists fails. Main imported them;
  spec-first adopts nothing. A new organization needs the adopt mode (tackler issue 48) or a
  bootstrap step. Not a problem at the cut-over, where main's state carries them.
- **New organization: `foundation` and the seed project.** Main made `foundation` by hand with
  the seed project in it, then imported it. Without adoption, either stage 0 makes it and a person
  moves the seed project in, or the bootstrap makes both. Not a problem at the cut-over either.
- **Still by hand after this change** (to hold against the owner's rule): the seed project itself
  (main never managed it as a project), the Cloud Identity groups and their members, the billing
  export switch, the GitHub Apps and their keys, the Gandi tokens' values, and what exists but is
  not yet taken over (today's DNS records, Loom's labels).

## Capabilities

### New Capabilities

- `organization-baseline`: what stage 0 manages in the organization beyond who may do what: the
  `foundation` folder, the admin groups' roles, the organization policies, the logs project, the
  audit bucket and sink, the billing export dataset and the essential contacts.

### Modified Capabilities

- `stage-code`: modifies "Kept objects are named from inputs, never anew" (the logs project's
  random ID is the intended exception; the baseline's objects are outside the seed project),
  "Permanent objects can't be destroyed by a plan" (adds `foundation` and the logs project) and
  "Stage 0 turns on the seed project's APIs its objects use" (adds `orgpolicy`, `logging`,
  `essentialcontacts`).
- `object-writes`: modifies "Tackler never replaces a whole policy or object" (an organization
  policy, one rule per object, is an allowed whole write).
- `stage-access`: adds "Stage 0's read-write identity can manage the organization baseline".
- `bootstrap-targets`: adds "The bootstrap set holds none of the organization baseline".
- `stage-plan`: modifies "A stage gets the settings it declares" (input `alert_email` from
  `ALERT_EMAIL`).
- `stage-apply`: modifies "Apply gives the stage the settings Plan gives it" (stage 0's nine
  inputs).
- `plan-run`: modifies "The Plan workflow passes the bootstrap's settings" (`ALERT_EMAIL` from
  `vars.GCP_ALERT_EMAIL`, which a person sets).

## Impact

- `tofu/0-bootstrap/`: the baseline's resources (in `organization.tf`, as on main), the input
  `alert_email`, three more seed APIs, `hashicorp/random` (main's 3.9.1, as stage 2) and the lock
  file; `bootstrap.targets` unchanged.
- `config/gcp/org.yaml`: main's `logs`, `policies` (`enforce`, `allow`), `groups` and `contacts`.
- `internal/stage` (the settings table), `.github/workflows/plan.yaml` and `apply.yaml`
  (`ALERT_EMAIL`).
- `tests/behaviour/stages/` (stage 0 scenarios and address lists), the stage-plan, plan-run and
  stage-apply tests for the new setting.
- The repository variable `GCP_ALERT_EMAIL` must be set before stage 0's next Plan.
- `docs/design.md`, `docs/bootstrap.md` (billing export click, `GCP_ALERT_EMAIL`),
  `docs/owner-review.md`, `CLAUDE.md`.
- Depends on tackler PR 67 (how main's state entries are carried over).
