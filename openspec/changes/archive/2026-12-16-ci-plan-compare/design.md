# Design

## Context

ci (`.github/workflows/ci.yaml`) checks out the whole history and hands `BASE_SHA` and
`HEAD_SHA` to `cmd/ci-track`. The stage tests (`tests/behaviour/stages/`) already plan stages
under `tofu test` with `mock_provider`, and PR 178 compared such plans by address and
configured values. The requirements are in `specs/plan-compare/spec.md`.

## Goals / Non-Goals

**Goals:** the comparison in ci, from the commits alone, with no recorded plan in the
repository.

**Non-Goals:** comparing with the live organization (that is Plan's job); a stage removed by
the pull request (only the head's stages are compared); comparing outputs.

## Decisions

### Decision 1: A command of its own, a step of its own

`cmd/plan-compare`, logic in `internal/plancompare`, run by a ci step after the track and only
on a pull request's normal track. Alternative: inside `ci-track`. ci-track decides the track
before the heavy steps and must stay fast and runs on maintenance pull requests too; the
comparison is a heavy step, so it sits with them.

### Decision 2: Both trees from git archive

The merge base is `git merge-base BASE_SHA HEAD_SHA`; both trees, the merge base's and the head's
(`HEAD_SHA`, not ci's merge commit, so the comparison is of the pull request alone), are
written by `git archive --format=tar --output=<file> <commit>` into a temporary directory and
extracted there. Alternative: `git worktree add`. It writes into `.git/` and must be removed
even when the run stops; an archive leaves the checkout untouched and is the same for both
trees. git runs through the injected `run.Runner`, so the behaviour tests fake it.

### Decision 3: Planning a stage

For each stage of the head and each tree: a work tree with the tree's `tofu/<stage>/` and
`config/`, the head's scenario `tests/behaviour/stages/<stage>/whole-plan.tftest.hcl` in the
stage's `tests/` (its `terraform_data.BOOTSTRAP_TARGETS` marker replaced with that tree's
`bootstrap.targets`, as the stage tests do), `tofu init -backend=false`, then `tofu test -json
-verbose` on that file; each run's plan is a `test_plan` line. tofu gets this process's
environment without credentials, inputs or tofu settings (as the stage tests drop them), a
plugin cache shared by every init, a fixed throwaway `TF_ENCRYPTION` (nothing is written:
`tofu test` keeps its state in memory), and for `tofu test` every proxy at a closed port, so
nothing leaves. Real tofu runs in the behaviour tests, on small stages of `terraform_data`
(built in, nothing to download).

### Decision 4: Tackler's provider, per tree

A stage whose code requires Tackler's provider gets it built from its tree's code
(`providerbuild.Build`, once per tree) into a mirror of its own, named by that tree's
`TF_CLI_CONFIG_FILE`; so a pull request that changes the provider plans with its own at the
head and the old one at the merge base. Other stages keep the caller's CLI configuration.

### Decision 5: What is compared

PR 178's comparison: per run, objects by address; an object's actions and the values of the
attributes its block sets (the configuration's expressions for that block, module instance keys
dropped); other attributes are what a stand-in provider makes up. A changed object lists the
attribute names whose values differ (and "actions" when they do). Values are never written.

### Decision 6: Stage 2's scenario uses the real seed project number

Stage 2's plan fails unless `config/github/apps/signin.json`'s callback is the service's own
address, made from the seed project number. The stage tests rewrite the copied manifest; the
comparison doesn't touch the trees, so stage 2's scenario gives the number the repository's
manifest names (public already).

### Decision 7: The title

`PR_TITLE` from `github.event.pull_request.title` through `env:`; a refactor is a title
matching `^refactor(\([^()]*\))?!?: `.

## Risks / Trade-offs

- [ci takes longer: six inits and six plans, two provider builds] → the plugin cache is shared
  and Go's build cache is kept by ci; measured on the first pull requests.
- [A scenario that no longer fits the merge base after a big change] → reported, not a failure,
  except for a refactor, which must keep planning the same.
