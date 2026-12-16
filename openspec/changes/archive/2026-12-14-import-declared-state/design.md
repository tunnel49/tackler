## Context

See proposal.md for why. Plan runs as each stage's read-only identity, reads only the stage's
state and plans with refresh off; Apply runs as the read-write identity, plans again against the
live objects and applies only when that plan agrees with the sealed one (specs `stage-plan`,
`plan-run`, `stage-apply`). Change `sealed-untaint` added the mechanism this change reuses: Plan
pulls the stage's state (`tofu state pull`, decrypted, never shown), changes it in memory, pushes
it into a scratch copy of the stage beside it under `tofu/` with a local backend, plans there with
`-refresh=false`, moves the plan file to the stage and seals it from the real stage directory.
Change `maintenance-blocks` put `import` blocks in the stage's own `maintenance.tf`, checked by
`citrack.Check`. Today the import finder (`internal/stage`) reads every code file's `import`
blocks and refuses a `to` that isn't one literal address; Apply refuses any plan that imports.

## Goals / Non-Goals

**Goals:** an import is planned from the state and a committed description alone, sealed with
the plan, and carried out by Apply only when the live object is exactly what was described; no
state is written before every check has passed, except an untaint in the same stage, which
`sealed-untaint` writes before the new plan (Decision 5, step 2).

**Non-Goals:** producing descriptions (by hand, or a helper or run that reads the object: usage,
a later change if wanted); import in Tackler's provider (`github_label` has none, spec
`github-provider`); `import` blocks with `for_each`; `-generate-config-out` (the resource must be
in the code); removing applied blocks and descriptions (deferred, as for blocks).

## Decisions

### Decision 1: A description is a JSON file per object in the stage's `imports/` directory, paired by address

`tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json`, one per object:

```json
{
  "to": "google_cloud_run_v2_service.tackler",
  "id": "projects/example-seed/locations/europe-north1/services/tackler",
  "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
  "schema_version": 0,
  "attributes": { "...": "every attribute and block, as OpenTofu's state holds them" }
}
```

- `attributes` is exactly an instance's `attributes` in a state file (format version 4): every
  attribute and nested block of the type, nulls included, in OpenTofu's JSON encoding. So a
  description can be cut from a state (that is how a helper would make one, and how the
  real-OpenTofu test makes one), and Apply can compare it with what the new plan reads, which
  `tofu show -json` gives in the same encoding (`change.before`).
- `provider` is the provider configuration address as the state writes it for that resource
  (root form `provider["<source>"]`, with `.<alias>` for an aliased one; a resource in a module
  that receives a provider is written with the root's address). It is not resolved from the code
  by Plan: that would mean reimplementing OpenTofu's provider inheritance in a text reader.
  Apply checks it against the provider the new plan used (`provider_name`), so a wrong one fails
  before anything is written.
- `to` and `id` hold no control character: the run pages list both, and a line break would
  break out of their Markdown. A description is a regular file in a directory that is one: a
  link (to a file outside the checkout, or a device) is refused as a file in the wrong place.
- Placement: a directory, so OpenTofu never reads the files (it reads only `*.tf`, `*.tf.json`,
  `*.tofu`, `*.tofu.json` in the stage directory itself), and the stage directory stays
  readable. The date in the name is for cleanup, as the block's dated comment is; the name is
  free (lower-case letters, digits, dashes). Not tied to the block's comment date.
- Pairing is by the `to` address: one block, one description, same `to` and the same `id`
  (which must then be a literal string in the block). Alternatives rejected: a comment in the
  `import` block naming the file (one more thing to parse and keep in step, and comments are not
  code); naming the file after the address (addresses hold `"`, `[`, `]`); one file per stage
  with all descriptions (a maintenance PR must only add, so a second import would change a
  file).
- Sensitive attributes. A description is committed to a public repository, so a type whose
  schema marks any attribute sensitive is refused at Plan (and its value never appears). Such an
  object can't be imported this way (for example a service account key or a secret version);
  that is acceptable because Tackler never needs to adopt one (they are created, or the secret
  lives outside the state). Alternative not taken: let a description leave sensitive attributes
  out and skip them in Apply's comparison; it breaks "a complete description". Recorded for the
  owner. A non-sensitive attribute is public in the PR exactly as the code is.

### Decision 2: Seeding the state copy

Plan reads the state once (`tofu state pull`, as for an untaint: it serves the "already in the
state" check too), adds each described object, and pushes the result into the scratch copy; with
objects to untaint as well, the same copy also has those taints cleared. The added instance:

- Resource: `mode` `managed`, `type` and `name` from the last resource step of `to`, `module`
  the module path before it (`module.unit["weave"].module.project["example"]`, omitted at the
  root), `provider` from the description. When the state already has that resource (another
  key of the same `for_each`), the instance joins its `instances`; else a new resource is
  appended.
- Instance: `index_key` from `to`'s last index (a string or a number; omitted when none),
  `schema_version` and `attributes` from the description, `sensitive_attributes` `[]`, no
  `private`, no `dependencies`, no `status`.
- The pulled state's `lineage` is kept and its `serial` raised by one, so the push to the empty
  local backend is a normal write. Nothing goes to the real backend.
- An object already in the state is never seeded (its block is a no-op, as today). The copy is
  planned with the `import` blocks present: OpenTofu then still checks each block's `to` names a
  resource in the code, and since the object is in the copy it imports nothing. A plan of the
  copy that still imports is refused as any plan that adopts.
- `import` blocks are only in the stage's own `maintenance.tf` (spec `state-maintenance`), but
  `to` may point into a module; the address carries the module path, so no other handling.

### Decision 3: Plan checks a description against the providers' schema, read offline

After `tofu init` (which Plan already runs with the sealed lock), Plan runs
`tofu providers schema -json` in the stage: it needs no credential and reads nothing live. For
each needed description: the type must be in the schema of the provider the description names
(the source in its `provider`), `schema_version` must equal the schema's `version` for the type,
the attribute names must be exactly the schema's attributes plus its nested block types, and no
attribute (nested ones included) may be `sensitive`. Messages name the object, the file and the
attribute names. Text-only checks (form, pairing, dates) run before any call, as the import
finder does; the schema check runs after init and before the copy is made.

Rejected: no completeness check at Plan (a description missing an attribute would be seeded as
null and the sealed plan would show a change the live object doesn't need; Apply would then
refuse, after the approval). Checking at Plan keeps a wrong description from reaching the
approver.

### Decision 4: The seal, the opened plan and Apply's setting

- The record (`plan-meta.json`) gains `imports`, always present: a list, sorted by address, of
  `{"to", "id", "description", "sha256"}` (`description` the file's path from the repository's
  top, `sha256` of its bytes). A seal made before this change can't be opened anyway (main has
  moved).
- `plan-id open` refuses a record without a well-formed `imports` list, and reads each recorded
  description from the checkout (it already runs there, at the planned commit) and refuses one
  missing or not hashing to the record. The check is defence in depth: the commit check already
  makes the checkout the planned one. It writes `imports`, the addresses separated by single
  spaces (as `untaint`; no Tackler address holds a space).
- apply.yaml passes it to `stage apply` as `IMPORTS` through `env:`. `stage apply` reads the
  IDs and attributes from the descriptions in the checkout, paired by `to`, with the same
  text checks as Plan, before any call.

### Decision 5: Apply's order and comparison

1. Before any call: settings, `IMPORTS`' form, each address's block and description (Decision 4).
2. As today: the key, the read-write access, the state generation equal to the planned one; for
   stage 2 the read credentials; then any untaint (spec `stage-untaint`).
3. The new plan, refresh on, from the checkout's code, which holds the `import` blocks: OpenTofu
   imports and reads each object during the plan, writing nothing.
4. Imports: the set of `(address, id)` the new plan imports must equal the sealed set; the
   approved plan must import nothing.
5. Live against description, per imported object: the new plan's `provider_name` must be the
   description's provider source; the keys of `change.before` must equal the description's
   attribute keys; each attribute's value must be equal as JSON values (objects by key, lists in
   order, numbers by value, `null` different from `{}`/`[]`/`""`). Differences are listed by the
   top-level attribute name only.
6. Comparison as today, except that for a sealed address the new plan's `importing` (with the
   sealed ID) is not a difference, and the approved plan's change for it (no-op or update) is
   compared with the new plan's on actions and planned values as for any object.
7. Stage 2 write credentials (only for modules with changes; an import alone needs none: the
   state is written with the read-write Google identity), the image push, then `tofu apply` of
   `fresh.tfplan`, which writes the imports into the state with the rest.

There is no separate `tofu import` before the plan: that would write the state before the
checks, and a refused Apply would leave the object adopted.

The one write before the checks is an untaint in the same stage (step 2): it is part of the
approved plan and is written before the comparison, as change `sealed-untaint` decided (its
Decision 2). A later stop, such as a live object that differs from its description, then says
what was untainted and that nothing was imported; the untaint stays, and a new Plan is needed.

## Risks / Trade-offs

- [A seeded state may not plan like an imported one] A provider can keep data on import that a
  description can't hold (`private`, set by `ImportState`), or set an attribute only on import
  or read (the Google provider sets virtual fields such as `deletion_protection` to their
  default on import). A description cut from a state holds those as written, so the seeded plan
  matches; a hand-written one that misses them is refused by the schema check (missing) or by
  Apply (differs), never applied wrongly. Proven with real OpenTofu for Tackler's provider in a
  stage test (`liveStage`, fake GitHub API). For `hashicorp/google` the stage tests use
  `mock_provider` and can't show it (no credentials, and the provider configures even with
  refresh off): checked on the first real import, listed in `docs/owner-review.md`. If it
  differs, Apply refuses for a difference, which is safe.
- [The live object changes between Plan and Apply] Apply refuses (differs from its
  description); a new description in a pull request and a new Plan are needed.
- [A wrong `provider` in a description] Apply refuses before writing (Decision 5).
- [Descriptions are public] Sensitive types are refused; anything else is as public as the code.
- [`github_label` can't be imported] Tackler's provider has no import; Apply's plan then fails
  with OpenTofu's error (nothing written). Import for labels is its own change.
- [Applied descriptions stay] Like applied blocks; a description whose object is in the state is
  ignored by Plan and Apply, and still paired by the rules, so both are removed together later.

## Migration Plan

No stage code or access change. Lands as one normal pull request. To import: a pull request with
the `import` block in the stage's `maintenance.tf` and its description in `imports/` (with the
resource's code when it is new: a normal pull request), then Setup · Plan, read the listed
imports and the plan, then Setup · Apply with the plan ID.
