## Why

A stage's providers are named in two places: in its committed dependency lock, and as copies in the
sealed plan that Apply runs. The copies make the sealed plan about 55 MB and need code of their own to
pack, check and place. The committed lock, which is reviewed with the rest of the code, is enough.

## What Changes

- The sealed plan holds the saved plan, the record and, for stage 2, the modules left out. A provider
  or a dependency lock in it is refused.
- Apply runs `tofu init -lockfile=readonly` in its checkout before it uses OpenTofu for anything else.
  Google's and HashiCorp's providers come from the registry with the hashes in the committed lock, and
  Tackler's own from the build Apply already makes of the checked-out code.
- Plan's `tofu init` gets `-lockfile=readonly` too, so a provider missing from the lock stops Plan
  instead of Apply.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `stage-apply`: Apply initialises the stage itself.
- `stage-plan`, `plan-run`: Plan keeps to the committed lock, and seals no provider.
- `plan-id`: only the saved plan, the record and stage 2's modules left out are opened.

## Impact

`internal/planid`, `internal/stage`, the Plan workflow's upload step, docs. The code is in the sign-in
image too, so its digest changes and stage 2 shows that change. Plan IDs made before this are refused:
run Setup · Plan again.
