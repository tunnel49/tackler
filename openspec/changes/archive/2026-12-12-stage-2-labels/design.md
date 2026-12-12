# Design

## Context

See proposal.md. The provider exists (`github-provider`, its design's Decisions 2 and 3: a
filesystem mirror, `GITHUB_API_URL`); `stage plan` and `stage apply` already give stage 2 a
token per module through `TF_VAR_token_<module>` (`none` at Plan) and pass `GITHUB_API_URL`
through. What is left open: how Plan installs the provider, where stage 2 gets the owner, how
labels are keyed, and where point 5 is checked.

## Goals / Non-Goals

**Goals:** stage 2's labels part, planned by Plan and applied by Apply with the labels module's
own credential.

**Non-Goals:** units, DNS, `repos`, `planning` (later requests); adoption (tackler#48); A9.

## Decisions

1. **The provider is built in the Plan workflow, before the Google sign-in, into a packed
   mirror.** As main (`cmd/build-provider`), a step builds `cmd/terraform-provider-github` into
   a packed filesystem mirror (a zip) and points OpenTofu at it with a CLI configuration that
   installs only `tunnel49.local/*` from there and everything else directly. Packed, because
   `tofu init` unpacks a packed mirror into `.terraform/providers/` as a real file, while from an
   unpacked mirror it may be linked (check when applying), and a link would not survive the sealed artifact into Apply's job.
   **Departs from main**: main built after the sign-in; here the build (which downloads Go
   modules) runs before it, as install-toolchain does, so no credential is in the job while
   anything is fetched. Alternative: `stage plan-run` builds it itself; rejected, it runs after
   the sign-in. Apply builds it the same way, before its own sign-in (spec `stage-apply`), or its
   `tofu init` of stage 2 fails. The tool is standard library
   only (`cmd/build-provider`, logic in `internal/providerbuild`): it reads `GITHUB_WORKSPACE`,
   writes the mirror and its CLI configuration under `RUNNER_TEMP`, and appends
   `TF_CLI_CONFIG_FILE=<path>` to `GITHUB_ENV`. Checked with tofu 1.13: from the packed mirror,
   `tofu init` puts the provider in `.terraform/` as a regular file.

   The provider's version has one source, the `version` of its entry in
   `tofu/2-workloads/versions.tf`: the tool and both test harnesses read it there
   (`providerbuild.Version`), and `tofu init` writes it to the lock. **The committed lock pins
   the version with no hashes**: a hash is of one build, and the build's bytes differ with the
   code, the Go toolchain and the checkout path, so a committed hash would fail `tofu init` on
   any other build. `tofu init` records the hash of the build at hand, which the sealed plan
   carries into Apply. Apply builds again, so the same commit must build the same bytes: `go
   build -trimpath -buildvcs=false` (no checkout path, no VCS stamp, whose `vcs.modified`
   changes with any untracked file in the workspace), and the zip entry carries no time.

2. **The owner is a declared setting, `owner` from `GITHUB_REPOSITORY_OWNER`.** Main passed
   `github.repository_owner` from the workflow as `var.owner`. Here it joins `stage-plan`'s
   settings table, so Plan and Apply give it alike and nothing in the workflows changes; it is
   the owner `stage apply` already makes the App tokens on, so the two can't disagree.
   Alternative: an owner in `config/github/`; rejected, a second source that could differ from
   the installation the tokens are for.

3. **Labels keyed by `<repository>/<name>`, as main.** The configuration is a map of repository
   to label name; the module flattens it to that key. A rename therefore changes the key and
   needs a `moved` block (the rename note), documented in `labels.yaml` and in a commented
   example in `tofu/2-workloads/`, as main's `moved.tf`. Alternative: a stable key per label in
   the configuration; rejected, it departs from main's file and still needs discipline. A9
   (fail a plan that deletes a label unless meant) stays an owner option.

4. **Point 5 is checked by the stage tests, not at Plan.** A text check of `tofu/2-workloads/`
   in `tests/behaviour/stages/`, as stage-code's other rules, with planted violations so it
   can't read nothing. OpenTofu also helps: the provider requires `owner` and `token`, so a
   resource left on an implicit default configuration fails validation; the check doesn't rely
   on it, since `mock_provider` would hide it.

## Risks / Trade-offs

- [Mock of our provider] `tofu test`'s `mock_provider` takes the schema from the installed
  provider, so the stage tests need Tackler's provider in a mirror (tasks.md says how).
- [Rename without note] still deletes and recreates the label (issues lose it); only the
  configuration's comment guards it until the owner decides A9.
- [First Apply] the empty state of stage 2 exists from the bootstrap; the first Plan proposes
  creating `tackler:smoke` only, which needs the labels App installed on tackler.
