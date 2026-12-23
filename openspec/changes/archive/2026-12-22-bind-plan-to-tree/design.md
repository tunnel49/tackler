## Context

GitHub's record of a workflow run, which `check-run` already reads, holds `head_commit.tree_id`,
the tree of the commit the run is of.

## Decisions

1. **The whole repository's tree**, `git rev-parse --verify HEAD^{tree}` in the checkout, through
   the injected `run.Runner`. A subtree (`tofu/`, `config/`) would be looser: the plan also depends
   on the Go code and the workflows. `HEAD`'s tree, not the working directory's: Plan and Apply
   write only untracked or stage-local files (`.terraform/`, `plan.tfplan`).
2. **Two comparisons, as before with the commit.** `check-run` uses the tree GitHub names, so the
   code that sealed the plan is known to be `main`'s before anything is fetched. A record is
   written by the run itself and can claim any tree, so `open`'s comparison alone would not show
   that.
3. **The record's field is `tree_sha`, replacing `head_sha`.** The record is read strictly, so a
   seal made before this change is refused as malformed. It would be refused anyway: `main` has
   moved.
4. **A run whose record names no tree is refused** as one that can't be read, never compared with
   an empty value.
