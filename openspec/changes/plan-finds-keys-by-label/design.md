# Design

## Context

See proposal.md, Why. Today `internal/stage` reads the state key as a full resource name from
`STATE_KEY` (`stage plan`) or `STATE_KEY_<N>_<NAME>` (`stage plan-run`, `stage apply`), filled
by `plan.yaml` and `apply.yaml` from repository variables `GCP_STATE_KEY_*`. `KEYRING` is read
only by `stage apply 2-workloads`, where `internal/apptoken` (`kms.go`) already finds each App's
key by its label `tackler-role=app-<role>` with `gcloud kms keys list --filter=…`, using the
job's own sign-in (`apply` environment), which stage 0 grants `roles/cloudkms.viewer` on the
ring (`google_kms_key_ring_iam_member.find_keys`, for `apply` and `app-import`).

Stage 0 (`tofu/0-bootstrap/seed.tf`) already labels each state key `tackler-role=state-<stage
directory>` and each App key `tackler-role=app-<role>`. Its inputs `state_keys` and `app_keys`
(maps of short key names, `t49-<6>`) and every other input reach OpenTofu from nowhere yet:
`variables.tf`'s header leaves that to "request 6", which the owner replaced by the cut-over
work (tackler#48), and Plan stops at stage 0 before OpenTofu anyway while it has no state.

## Goals / Non-Goals

**Goals:**
- One way to find a state key, in Plan and Apply: by label, on the ring named by `KEYRING`.
- Stage 0's `state_keys` and `app_keys` filled from the same listing.
- The `plan` environment's only new access: listing the ring's keys.

**Non-Goals:**
- Stage 0's other inputs (`seed_project`, `state_bucket`, `kms_key_ring`, …): the cut-over work
  wires them. A real stage 0 plan would still miss them; Plan doesn't reach it (no state).
- The bootstrap program's matching grant (spec `bootstrap-program`): a later change (Risks).
- Apply's App key lookup (`internal/apptoken`): unchanged, still its own filtered listings.
- Narrowing `apply`'s and `app-import`'s `roles/cloudkms.viewer`: they read key versions.

## Decisions

### 1. Conventions of the scenarios

In every spec this change touches, a valid run (or apply) has
`KEYRING=projects/example-seed/locations/europe-north1/keyRings/example-ring` and no
`STATE_KEY*` setting, and the key ring, listed with the job's own sign-in, holds `key-0`,
`key-1`, `key-2` labelled `tackler-role=state-0-bootstrap`, `state-1-resman`,
`state-2-workloads`, and `app-readonly`, `app-repos`, `app-labels`, `app-planning` labelled
`tackler-role=app-<role>` (plus `managed-by=tackler`), unless the scenario says otherwise. So
stage `<n>-<name>`'s key is `…/keyRings/example-ring/cryptoKeys/key-<n>`, as before for
`plan-run` and `stage-apply`; `stage-plan`'s former `example-key` becomes `key-1`. A delta can't
change a Purpose: at archive, these conventions replace the state key settings in the Purpose
sections of `stage-plan`, `plan-run` and `stage-apply` (tasks, Workflow follow-up), as earlier
changes did.

### 2. The listing runs as the job's own sign-in

The ring is listed with the job's sign-in (`plan` environment in Plan, `apply` in Apply), not as
the stage's `-ro` or `-rw` identity. That takes one new grant: the `plan` environment on the
ring. `apply` already lists the ring for App keys. Alternatives:
- The stage's own identity: three `-ro` and three `-rw` grants, and the `-ro` identities would
  hold more than their own state (spec `stage-access`, first requirement).
- `tackler-bootstrap-ro` only: Plan of stages 1 and 2 would act as stage 0's identity, which
  `plan-run` forbids before stage 0 is reached and muddles who reads what.

So the listing happens before the stage's identity is obtained, and a missing key stops the
command without any stage access used.

### 3. The listing role: only `cloudkms.cryptoKeys.list`, on the ring

Stage 0 gets a custom role in the seed project, `google_project_iam_custom_role.key_lister`
(`role_id = "tacklerKeyLister"`, title `tackler key lister`, description "List the keys of the
key ring with their labels; no key versions, no key material, no use of a key"),
`permissions = ["cloudkms.cryptoKeys.list"]`, and the grant
`google_kms_key_ring_iam_member.list_keys` (`key_ring_id = google_kms_key_ring.tackler.id`,
`role = google_project_iam_custom_role.key_lister.name`, `member = local.environment.plan`),
by reference as the other grants (`stage-0-grants-by-reference`).

What a listing returns: each CryptoKey's name, labels, purpose, rotation settings, creation
time and its primary version's name, state and algorithm. No key material: Cloud KMS never
returns private key material, and a public key needs `cloudkms.cryptoKeyVersions.viewPublicKey`.
Google's REST reference names `cloudkms.cryptoKeys.list` on the parent key ring as the
permission of `cryptoKeys.list`, the only method `gcloud kms keys list` calls; the page could not
be fetched while proposing, and Google's "Permissions and roles" page only confirms the
permission is part of `roles/cloudkms.viewer`. So whether `gcloud kms keys list` needs nothing
more (such as `cloudkms.keyRings.get`) is a first-run check (`docs/owner-review.md`); if it does,
the permission joins the custom role in a change of its own (still no key material).

### 4. The call and how keys are matched

One call per stage the command reaches, with `GcloudEnvironment(env)` (no impersonation):

```
gcloud kms keys list --keyring=<ring> --location=<location> --project=<project> --format=json(name,labels)
```

the three parts taken from `KEYRING`. The output is a JSON array; each entry's `name` is the
key's full resource name and `labels["tackler-role"]` its role label. Entries without that label
are ignored. For each label the stage needs there must be exactly one key:
- stage `<n>-<name>`: `tackler-role=state-<n>-<name>`;
- stage `0-bootstrap` also: `tackler-role=state-<s>` for each of the three stages and
  `tackler-role=app-<role>` for `readonly`, `repos`, `labels`, `planning` (stage 0's
  `app_keys` validation names exactly these).

Stops (one `::error::` line, before the identity is obtained), checked in that order of labels:
- the call fails, exits non-zero or prints something that isn't the expected JSON: `can't list
  the keys of <KEYRING>; check that stage 0 lets this job's environment list them` plus the first
  line of gcloud's stderr, as for the state read;
- `no key labelled tackler-role=<x> on key ring <KEYRING>`;
- `<n> keys labelled tackler-role=<x> on key ring <KEYRING>: <short names, sorted, comma
  separated>`.

The plan run lists once per stage it reaches rather than once for the run: each stage is then
planned exactly as `stage plan` plans it, and at most two extra list calls are cheap. Stage 0,
reached first, needs every label, so a key missing anywhere stops the run before any stage is
planned.

Where the listing sits: `stage plan` after the import-block check of the code (which stays
before any call) and before `gcloud auth print-access-token`; `stage apply` after the checks of
settings, stage and saved plan, and before the `-rw` token.

### 5. Stage 0's two inputs through OpenTofu's environment

For stage `0-bootstrap` only, every `tofu` call gets
`TF_VAR_state_keys={"0-bootstrap"="key-0","1-resman"="key-1","2-workloads"="key-2"}` and
`TF_VAR_app_keys={"labels"="app-labels","planning"="app-planning","readonly"="app-readonly","repos"="app-repos"}`
(HCL object literals, keys sorted, values the short names: the text after `/cryptoKeys/`).
OpenTofu parses a map variable's environment value as HCL. `TF_VAR_state_keys` and
`TF_VAR_app_keys` join `dropped` in `env.go`, so a caller's values never reach OpenTofu, in any
stage. Through the environment rather than `-var`: the `tofu` arguments the specs fix stay as
they are, and the names are not secret (the saved plan records variable values anyway). In
Apply both the new plan and the `show` and `apply` calls get them (only the plan reads them).

### 6. Settings

`KEYRING` (form `projects/<project>/locations/<location>/keyRings/<ring>`, the existing
`keyringForm`, message `KEYRING must be projects/<project>/locations/<location>/keyRings/<ring>`)
joins the settings every command checks before any call: `stage plan`'s, `stage plan-run`'s run
settings (so before any stage), and `stage apply`'s general ones (it leaves stage 2's own
check). `STATE_KEY` and `STATE_KEY_<N>_<NAME>` are not read; `keySetting`, `stateKeyForm` and
`keyFormMessage` go. `STATE_KEY*` stays among the variables removed from `gcloud`'s and
OpenTofu's environment, so main's settings have no effect. The project of `KEYRING` is not
compared with `SEED_PROJECT` (the ring lives in the seed project, but nothing in the specs asks
for the check).

### 7. Workflows

`plan.yaml`'s `stage plan-run` step sets `SEED_PROJECT`, `STATE_BUCKET` and
`KEYRING: ${{ vars.GCP_KMS_KEYRING }}`; `apply.yaml`'s `stage apply` step drops the three
`STATE_KEY_*` lines and keeps `KEYRING`. So "Apply gets the same inputs as Plan" (spec
`stage-apply`) still holds, `KEYRING` included. Header comments say the keys are found by label.

## Risks / Trade-offs

- [The bootstrap program and stage 0 disagree for a while] The program (spec
  `bootstrap-program`) still leaves the `plan` environment no access on the key ring, and its
  sweep removes any binding naming the `plan` environment on the ring, so after it runs, Plan
  stops at "can't list the keys" until the later change makes it grant `tacklerKeyLister`. That
  change also has to settle how the custom role comes to exist, since the program creates
  nothing. → Nothing runs for real before the cut-over; the later change comes before it. On
  main's live organization the `plan` environment still holds `roles/cloudkms.viewer` on the
  ring until the program removes it.
- [Plan sees every key's name and labels, the App keys' included] → Accepted by the owner as
  metadata; no key material, no versions' public keys, no use of a key.
- [`gcloud kms keys list` may need more than `cloudkms.cryptoKeys.list`] → First-run check
  (Decision 3), recorded in `docs/owner-review.md`.
- [Repository variables `GCP_STATE_KEY_*` stay set but unread] → Harmless; the owner deletes
  them at the cut-over (docs/design.md says they are no longer read).
- [Stage 2's Apply lists the ring several times (state key, then each App key)] → A few extra
  read calls; unifying with `internal/apptoken` is not worth the churn here.

## Migration Plan

No live object changes: nothing is planned or applied for real before the cut-over. At the
cut-over, `GCP_KMS_KEYRING` must be set (it already is, for Apply) and stage 0's grant, or the
bootstrap program's after its change, must be in place before the first Plan. Rollback: revert
the commit; the `GCP_STATE_KEY_*` variables still exist.
