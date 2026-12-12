## Why

Stage 1 (`1-resman`) decides where each unit lives and what stage 2 may do there; its identities
have power only inside the folder `units`. The rebuild has stage 0 only, so a Plan run has nothing
after it and stage 2 has nowhere to put projects (change request 7). Stage 0 already hands the
`units` folder's ID on (`stage-0-hands-on-units`, request points 5 and 6); this change is the rest.

## What Changes

- New stage `tofu/1-resman/`: one folder per unit in `config/gcp/units.yaml`, directly inside the
  folder `units`, the unit's name as display name. Main's one unit, `weave`, stays.
- Stage 1 gets the `units` folder's ID only from what stage 0 hands on
  (`outputs/0-bootstrap.json`), and the bucket and seed project as the settings it declares.
- On each unit folder, `tackler-workloads-rw` gets main's four roles
  (`resourcemanager.projectCreator`, `resourcemanager.projectIamAdmin`,
  `serviceusage.serviceUsageAdmin`, `resourcemanager.folderViewer`), and nothing outside unit
  folders.
- **Main's three viewer roles for `tackler-workloads-ro` on each unit folder go**: no read-only
  identity gets anything from stage 1 (Plan reads nothing live).
- Stage 1 hands the unit folders' IDs on to stage 2 as `outputs/1-resman.json`, nothing secret.
- A plan that would destroy or replace a unit folder fails, naming the unit (new compared with
  main; owner to review, A7).
- Stage 0: `tackler-resman-rw` may write only `outputs/1-resman.json` under `outputs/` (today all
  of `outputs/`), and reads `outputs/0-bootstrap.json`, which Apply's new plan needs.
- Labels (request point 8): stage 1 makes nothing that takes labels (folders take none, bucket
  objects carry no labels), so no labelled object and no scenario yet.

## Capabilities

### New Capabilities

- `unit-folders`: stage 1's folders for the units, stage 2's access to them, what stage 1 hands
  on to stage 2, and that a plan never deletes a unit folder.

### Modified Capabilities

- `stage-access`: modifies "Read-write identities keep main's access" (stage 1 writes only its
  own handed-on object and reads stage 0's).
- `stage-code`: modifies "A stage reads nothing live while it is planned" (stage 1 reads only
  what stage 0 handed on) and "A stage's access is tested without Google Cloud" (stage 1 too).

## Impact

- New `tofu/1-resman/` and its stage tests under `tests/behaviour/stages/`; new
  `config/gcp/units.yaml` (from main).
- `tofu/0-bootstrap/access.tf` (resman-rw's `outputs/` grants) and the tests' grant address list.
- On an organization where stage 0 was applied before, stage 0 shows a change first (the narrowed
  grant); stage 1 is planned in the run after its Apply.
- `docs/design.md`, `docs/owner-review.md`, `CLAUDE.md`.
