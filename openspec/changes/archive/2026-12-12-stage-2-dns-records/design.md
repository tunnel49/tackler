## Context

See proposal.md (Why). Stage 2 has Tackler's GitHub provider, `hashicorp/google` and
`hashicorp/random`; Plan and Apply already hand it the Gandi token (`none` at Plan, `gandi-read`
for Apply's new plan, `gandi-write` only when the approved plan changes `dns`). Main has the
`dns` module with an empty configuration, the community provider `go-gandi/gandi` 2.3.0, one
record set per name and type, and the `_tackler` marker per zone.

## Goals / Non-Goals

**Goals:** the rules a first DNS record follows (spec `dns-records`), with labels, unit projects
and Apply's per-module credentials unchanged.

**Non-Goals:** listing a real record (the owner's to add); taking over existing records (tackler
issue 48, the adopt mode); putting the Gandi tokens into Secret Manager (by hand, outside this
change); Gandi resources other than record sets.

## Decisions

### 1. Main's community provider at main's version, hashes from the OpenTofu registry

`go-gandi/gandi` pinned exactly to `2.3.0`, as main (also the newest release the OpenTofu
registry lists today). The lock file carries the OpenTofu registry's hashes for it, taken from
its metadata (`opentofu/registry`, `providers/g/go-gandi/gandi.json`: one `h1:` per platform and
the `zh:` sums of the release's SHA256SUMS), as stage 2 does for `hashicorp/google` and
`hashicorp/random`; never from HashiCorp's registry.

- Over a provider of Tackler's own, as for GitHub: only record sets are managed, which the
  community provider covers one name and type per object, and main and the request keep it.
  The cost is the two unproven points below.

### 2. The marker's name and type can't be listed

An entry for `_tackler` `TXT` is refused like a duplicate, rather than merged into the marker or
allowed to override it: the marker's value is fixed (it says the zone is Tackler's), and two
objects writing one record set would undo each other on every apply.

### 3. Plan configures the provider with `none`

The Gandi provider configuration is made in every plan, also when no zone is listed, with the
placeholder token. The scenario "Stage 2 is planned with the Gandi provider and no network"
shows that configuring it and planning from an empty state calls nothing (checked by hand
while proposing: `tofu plan -refresh=false` with token `none` and every proxy closed reports no
changes).

## To check on the first real run

The provider is not ours, so these can't be shown with stand-ins; main lists the first two as
unproven too. Each goes in `docs/owner-review.md`.

- A plan from a state that holds record sets, refresh off, calls Gandi not at all (the plan
  configures the provider with `none`; a call would fail it, not leak).
- A saved plan applies with the Gandi token given only at Apply (the token is ephemeral, so the
  plan doesn't keep it and OpenTofu takes it again at apply).
- Gandi gives back what was written: if it rewrites a value (quotes around TXT, a trailing dot,
  letter case), Apply's new plan, made against the live record, differs from the sealed one and
  Apply refuses. A refusal there is safe, and the value is then written as Gandi returns it.

## Risks / Trade-offs

- Making a record set over one that exists at Gandi replaces its values → the configuration's
  comment says to list only free names until issue 48; Apply already refuses a plan that imports.
- A changed name or type is a delete and a create, not an update → a short gap for that name;
  record sets are cheap to remake and hold no history, so no `moved` block is asked for.
- Record values are public and show in plans and on the run page → nothing secret belongs in a
  record; the token is ephemeral and masked as every module credential.
- Owner review: the refusal of an entry for the marker is new compared with main.
