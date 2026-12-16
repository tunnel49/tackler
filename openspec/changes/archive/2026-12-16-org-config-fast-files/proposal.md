## Why

Tackler follows Fabric FAST's layout (tackler#153). The organization policies are already in
FAST's files (`organization/org-policies/<service>.yaml`). The rest of `config/gcp/org.yaml`
is the next small move: same content, FAST's places, no rule changes.

## What Changes

- `config/gcp/org.yaml` is split into FAST's dataset files under `config/gcp/org-setup/`
  (FAST v61.0.0, `datasets/classic`):
  - `cicd.yaml`: `approver_github_id`.
  - `projects/core/log-0.yaml`: the logs project's display name (`name`) and the audit bucket's
    retention (`log_buckets.audit-logs.retention`), FAST's keys.
  - `organization/.config.yaml`: `contacts`, the groups' roles on the organization (`groups`),
    the read-write identities' roles on the organization (`stages`).
  - `projects/core/iac-0.yaml` (the seed project), `folders/units/.config.yaml` and
    `billing-accounts/default.yaml`: the `stages` roles there; the billing account's file also
    the groups' roles there.
- Grants keep Tackler's keys (`groups`, `stages`), not FAST's `iam_by_principals`: FAST's is
  authoritative, Tackler only adds members (`docs/fast.md`).
- Stage 0 and stage 2 read the new files. Same values, same addresses: the next Plan shows no
  change. The refusals name the file the entry is in.

## Capabilities

### Modified Capabilities

- `stage-access`, `stage-code`, `bootstrap-targets`, `signin-service`: requirements naming
  `config/gcp/org.yaml` name `config/gcp/org-setup/` (or the file in it).

## Impact

`config/gcp/`, `tofu/0-bootstrap/` (`locals.tf`, `checks.tf`, comments), `tofu/2-workloads/signin.tf`,
the stage test harness (a scenario brings its own `org-setup/` directory) and the scenarios'
configuration fixtures, docs.
