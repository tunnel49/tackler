## Why

Fabric FAST runs each stage as its own pair of IaC service accounts, `iac-<stage>-ro` and
`iac-<stage>-rw` (FAST v61.0.0, `iac-0`'s `service_accounts`). Tackler's are
`tackler-<stage>-ro`/`-rw`, and a service account's ID can't be renamed, so the FAST accounts
are made beside the old ones and each stage moves to them later (tackler#153, #172, Task
tackler#195). FAST's three state buckets came first (change `fast-state-buckets`).

## What Changes

- Stage 0 makes six service accounts in the seed project, with FAST's display names:
  `iac-org-ro`/`-rw` (stage 0, which takes in stage 1 when the two become `0-org-setup`),
  `iac-pf-ro`/`-rw` (stage `2-project-factory`) and `iac-github-ro`/`-rw` (the GitHub and
  sign-in stage, which FAST doesn't have; its name is Tackler's, `docs/fast.md`).
- The `plan` environment may act as each new read-only account, and only approved Apply runs as
  each new read-write account, as for the old ones.
- Each pair may encrypt and decrypt with its stage's state key (`iac-org-*` with stage 0's).
- No state place and no role beyond the key yet: grants on FAST's buckets (a managed folder per
  later stage) and each stage's roles come in the next steps of #172. Nothing uses the accounts.
- No FAST `iac-org-cicd-*` accounts: Tackler's GitHub runs act as the IaC accounts directly
  through workload identity, so there is no CI/CD account in between (recorded in `docs/fast.md`).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: modified "The plan environment can act as the read-only identities and list
  the keys" and "Only approved runs act as a read-write identity, sign with an App's key or read
  a Gandi token" (the new accounts join); added "FAST's IaC accounts use only their stage's key".
- `stage-code`: added "Stage 0 makes FAST's IaC service accounts".

## Impact

- `tofu/0-bootstrap/` (the accounts and grants), stage 0's tests, `docs/fast.md`, `docs/design.md`.
- Live: one Apply of stage 0 adds six service accounts and their grants. Nothing that exists changes.
