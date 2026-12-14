# Design

## Context

See proposal.md for why. Spec `state-maintenance` fixes what is checked and what ci does; this
file records the choices it leaves open. Today ci (`.github/workflows/ci.yaml`, job `ci`, the
ruleset's required check) runs one list of steps on every pull request and on pushes to
`spec-first`. The stage text checks in `tests/behaviour/stages/` read `tofu/<stage>/**/*.tf` with
comments stripped (`readStageAt`, `uncommented`, `blocks`). `tofu/2-workloads/moved.tf` holds
only commented-out examples; no `.tf` under `tofu/` holds a live `import`, `moved` or `removed`
block.

## Goals / Non-Goals

**Goals:** the rules checked on every run; the maintenance track decided and checked by one
command tested in-process; ci's required check still reported on every pull request.

**Non-Goals:** planning or approving an `import` (see proposal); checking that a `moved` or
`removed` address names a real object (Plan does that, against the state); cleaning out applied
blocks; formatting rules for `maintenance.tf`.

## Decisions

### 1. One implementation of the rules, as a text check, used twice

The rules (spec requirements on placement, kinds, dated comment, `import` placement, `removed`
lifecycle) are written once, in the new command's `internal/` package, as a check over a tree's
`tofu/` that returns problems as `<file>:<line>: <why>`. The stage text checks call it on the
repository (so every normal run checks them, through the behaviour tests); the maintenance track
calls it on the pull request's head. The dated comment needs the raw lines, so this check reads
the files itself rather than through the comment-stripping `uncommented`.

- Over `tofu validate`: validate needs `tofu init` with every provider, Tackler's provider built
  from the checkout for stage 2: the heavy work the maintenance track exists to skip, and it
  doesn't check any of the rules (dates, file placement, `destroy = false`) anyway.
- Over an HCL parser: the tools are standard library only.

### 2. OpenTofu reads each maintenance.tf on the maintenance track

A text check can miss a syntax error (an unclosed brace), and on the maintenance track no
behaviour test parses the stage. So the track has OpenTofu read each `maintenance.tf` under
`tofu/` without providers or a backend, writing nothing (`tofu fmt` without writing, through
`run.Runner`; exact flags in the TDD loop). It fails on a syntax error, with OpenTofu's standard
error; it does not fail on mere formatting (not asked for by the owner). `tofu` is already
installed by the `install-toolchain` step, which stays on both tracks. On the normal track the
stage tests' `tofu init`/`tofu test` read the code.

### 3. The track is decided from the merge base, with git through `run.Runner`

The command reads the event name, the base commit and the head commit from its environment (the
workflow sets them in the step's `env:` from `github.event_name`,
`github.event.pull_request.base.sha` and `github.event.pull_request.head.sha`; nothing from the
event is written into a `run:` line). For anything but `pull_request` it hands on `normal`
without calling git. For a pull request it compares the head with the merge base of the two
commits (`git diff` three-dot, with renames detected), so changes the base branch gained later
don't count. The changed files come from git's raw listing (`--raw -z`: status, modes and
paths, NUL-separated and never quoted), not from the patch's headers, which git quotes for a
name with characters other than ASCII, `"` or `\`. Every changed path decides the track: all
`maintenance.tf` under `tofu/` (and at least one) → maintenance; anything else → normal. On
the maintenance track the listing is checked (no deleted or renamed file, no changed mode),
then the patch (zero context lines) is read for the listed files only, by their exact
`diff --git a/<from> b/<to>` header; any other header stops the decision with neither track.
The patch must have no `-` line, and each run of added lines must start and end outside any
block of the head's file and be made of whole blocks with their comments. The checkout fetches enough history for the merge base
(`fetch-depth: 0` on `actions/checkout`, since the PR's merge ref is a merge of base and head;
or a fetch of the base commit — chosen in the TDD loop, with a workflow text test).

A failure of git or OpenTofu stops the command with `annotate.Error` and the program's standard
error, and the step fails, so the job fails: the decision fails closed and never falls back to
either track.

### 4. One job, steps skipped by condition, rather than a separate workflow

The ruleset requires the check `ci`. A workflow filtered by paths, or a second workflow for
maintenance pull requests, would leave `ci` pending (never reported) on a pull request it
doesn't run for, and two jobs can't both be the required `ci`. A job-level condition would
report `ci` as skipped, which passes the ruleset without having checked anything. So job `ci`
always runs; the track step runs first after the toolchain, hands on `track` (`maintenance` or
`normal`) through `GITHUB_OUTPUT`, and the four heavy steps say
`if: steps.<id>.outputs.track != 'maintenance'`. A failed track step fails the job before them.
The cheap steps (checkout, toolchain, the `.yaml` check, the content-time stamping, the cache)
run on both tracks; the Go cache and Node set-up may be skipped too where only the heavy steps
need them.

### 5. The run page

The command writes to `GITHUB_STEP_SUMMARY` on the maintenance track: a heading that says
`maintenance pull request`, then one line per added block (file, kind, address(es), its dated
comment line), taken from the added lines of the diff. On the normal track it writes no
summary: the heavy steps that run are the page.

### 6. Migration of `tofu/2-workloads/moved.tf`

It holds no live block, so it is renamed to `tofu/2-workloads/maintenance.tf` in this change (a
normal pull request), its guidance comments kept and updated: blocks are dated, live in
`maintenance.tf`, and a maintenance pull request only adds. `config/github/labels.yaml`'s rename
note names `tofu/2-workloads/maintenance.tf`. CLAUDE.md's layout entry `moved` becomes
`maintenance`.

## Risks / Trade-offs

- [A maintenance pull request merges without the behaviour tests] → it can only add dated
  `import`/`moved`/`removed` blocks that OpenTofu can read; a wrong address fails at Plan, which
  changes nothing, and Apply still needs the sealed plan.
- [A `removed` block can't name one instance (`from` with a key is refused by OpenTofu 1.13.11:
  "Resource instance address with keys is not allowed")] → forgetting one label or one project
  of a `for_each` is not possible with a block; out of scope here, noted in owner-review.
- [A pull request that only removes applied blocks fails ci] → cleanup is deferred by the owner;
  until then blocks are removed in a normal pull request.
- [The track step runs the pull request's own copy of the command] → a pull request that
  changes the command could make it say `maintenance`; but it could as well edit `ci.yaml`,
  which `pull_request` also takes from the pull request, so this adds no new way around ci: the
  operator's review of what changed stays the guard, as today. An honest command sees such a
  pull request change files other than `maintenance.tf` and takes the normal track.

## Migration Plan

Lands as one normal pull request: the command, the workflow change, the stage check, the rename
of `moved.tf`, docs. Rollback is reverting it; no state or live object is touched.
