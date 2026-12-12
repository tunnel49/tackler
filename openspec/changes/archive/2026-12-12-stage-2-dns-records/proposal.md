## Why

tunnel49.net's DNS is at Gandi, and its records (mail, domain verification, later each unit's
services) belong with the rest of the setup. Stage 2 has its labels and unit projects parts,
and Apply already reads the Gandi write token only when the approved plan changes the `dns`
module (request 4b), but no `dns` module exists yet. This change adds it, as main has it, with
an empty configuration: nothing is managed until the owner lists a record set.

## What Changes

- `config/gandi/dns.yaml` lists, per zone, record sets: a name, a type, a lifetime (3600 seconds
  when not listed, as main) and every value of that name and type together, because Gandi stores
  them as one set. It stays `{}` here, with main's comment, plus a warning: list only names that
  have no records at Gandi yet, since creating a set over an existing one replaces its values
  (taking existing records over needs the adopt mode, tackler issue 48).
- Stage 2 makes each zone's listed record sets match, one object per name and type. It updates
  a changed set in place, deletes only a set it made that left the configuration, and leaves
  every set it doesn't list alone.
- Each zone the configuration lists gets one public marker, `_tackler` TXT
  `"managed-by=tackler repo=tunnel49/tackler"`, since Gandi records take no labels. An empty
  configuration manages no zone and makes no marker.
- A zone listing the same name and type twice, or the marker's own name and type, is refused
  when the stage is checked, naming the entry, and nothing is planned.
- The Gandi provider is main's community `go-gandi/gandi`, pinned exactly to main's `2.3.0`, from
  the OpenTofu registry; the lock file holds that registry's hashes.
- A module `dns` holds the Gandi resources, with one Gandi provider configuration (alias `dns`,
  token the ephemeral input `token_gandi`) and no other credential, as each GitHub module has
  only its own.
- Stage 2 is planned with the placeholder `none` as the Gandi token and calls Gandi not at all
  (already in stage-plan and plan-run); Apply's per-module credentials are unchanged (already in
  stage-apply: `gandi-read` for the new plan, `gandi-write` only when the approved plan changes
  `dns`). Record values are public and may show in plans; the token is ephemeral and masked.
- Spec `object-writes` says so: a Gandi record set is written whole, because Gandi has no call
  for a single value; that is allowed.
- Labels and unit projects keep working unchanged.

## Capabilities

### New Capabilities

- `dns-records`: stage 2's DNS at Gandi: the configuration, which record sets are made, changed
  and deleted, the `_tackler` marker, refused duplicates, the pinned provider, and planning
  without Gandi.

### Modified Capabilities

- `object-writes`: modifies "Tackler never replaces a whole policy or object" (a Gandi record set
  is written whole, and that is allowed; no other Gandi resource).
- `stage-code`: adds "The dns module holds only the Gandi credential".

`stage-plan`, `plan-run` and `stage-apply` already name the `dns` module, the Gandi token and the
two Gandi secrets; they don't change. `github-labels` and `unit-projects` don't change.

## Impact

- `tofu/2-workloads/`: the `go-gandi/gandi` provider (2.3.0, exact) in versions.tf and the lock
  file (OpenTofu registry hashes), its aliased configuration, the input `token_gandi`, the `dns`
  module call; `modules/dns`.
- `config/gandi/dns.yaml` (new, empty, with its comment).
- `tests/behaviour/stages/` (DNS scenarios with their own `dns.yaml`, the module-credential
  check for Gandi); the local test mirror needs the Gandi provider (container-local).
- `docs/design.md`, `docs/owner-review.md`, `CLAUDE.md`.
- Two things the provider must do can only be seen on the first real run (design.md).
