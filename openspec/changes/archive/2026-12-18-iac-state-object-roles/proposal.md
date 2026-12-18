## Why

Change `fast-iac-state-places` gave FAST's IaC accounts FAST's roles on their state places:
`roles/storage.admin` for each read-write account, FAST's custom `storageViewer` for each
read-only one. A state needs only reading, writing, deleting and listing objects (the lock
object included), which `roles/storage.objectUser` covers, as it does for the `tackler-*`
accounts. `storage.admin` also lets an account change its place's settings and access policy or
delete the bucket, and on the shared `iac-outputs` lets one stage overwrite another's handed-on
file. Those grants are not applied yet. Task tackler#199, under tackler#172.

## What Changes

- Read-write IaC accounts hold `roles/storage.objectUser` on their own place (`iac-org-state`
  for `iac-org-rw`, the managed folder `2-project-factory/` for `iac-pf-rw`), read-only ones
  `roles/storage.objectViewer`.
- FAST's custom role `storageViewer` is no longer made.
- The GitHub and sign-in stage's place: a managed folder `2-github/` in `iac-stage-state`, its
  FAST-pattern name (the stage directory is renamed when it moves, tackler#174), with the same
  object roles for `iac-github-rw`/`-ro`.
- `iac-outputs`: only `iac-pf-ro` and `iac-pf-rw` read it (`objectViewer`), as the project
  factory is the stage that reads a handed-on value today. No one writes it yet: who writes
  which file is decided when the handed-on files move and get their names (tackler#173), each
  writer then limited to its own file.
- Kept difference in `docs/fast.md`: Tackler grants object roles, not FAST's `storage.admin`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: "FAST's IaC accounts reach their state places" is replaced by "FAST's IaC
  accounts reach only their state's objects".
- `stage-code`: "Stage 0 makes FAST's read-only storage role and the project factory's managed
  folder" is replaced by "Stage 0 makes the later stages' managed folders".

## Impact

- `tofu/0-bootstrap/` (grants, the custom role removed), stage 0's tests, `docs/fast.md`,
  `docs/design.md`.
- Live: nothing of change `fast-iac-state-places` was applied, so the next Apply of stage 0
  adds two managed folders and eight grants, and changes nothing that exists.
