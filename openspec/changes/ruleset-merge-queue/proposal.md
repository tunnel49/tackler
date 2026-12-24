## Why

Several pull requests are open on loom at once, and each merge moves `main` under the others. GitHub's merge
queue is to merge them in turn, as a trial ([loom#560](https://github.com/tunnel49/loom/issues/560)). GitHub
offers it only in a repository's own ruleset, which Tackler manages, and Tackler's provider can't write that
rule. A queue turned on by hand would be removed by the next Apply.

Task: [tackler#391](https://github.com/tunnel49/tackler/issues/391).

## What Changes

- `github_repository_ruleset` gets the optional attribute `merge_queue`, with the seven settings that GitHub's
  rule has, under GitHub's names. All seven are written in the configuration, so that a plan shows each and none
  is a default of Tackler's.
- Without it, a ruleset holds no merge queue, as today. One turned on by hand then shows in a plan as `merge_queue`
  to remove, no longer as a name in `rules`.

No configuration changes, so no Apply follows. Loom gets its queue in
[tackler#392](https://github.com/tunnel49/tackler/issues/392).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-provider`: adds "A ruleset has a merge queue only where configured", modifies "The provider is Tackler's
  own and offers its nine resources only" (the attribute).

## Impact

- `internal/githubprovider`, its tests in `tests/behaviour/github-provider` and the fake GitHub API in
  `internal/testsupport`. Nothing under `tofu/` or `config/`.
- The settings: `merge_method` (`MERGE`, `SQUASH` or `REBASE`), `grouping_strategy` (`ALLGREEN` or `HEADGREEN`),
  and the whole numbers `max_entries_to_build`, `max_entries_to_merge`, `min_entries_to_merge`,
  `min_entries_to_merge_wait_minutes` and `check_response_timeout_minutes`. The provider's GitHub library has a type
  for them already. GitHub checks the values, and its refusal is shown as for any other ruleset change.
- The rulesets already in the state don't have the attribute. They must plan no change, since Apply stops when its
  plan differs from the approved one.
- The change `app-installation-repositories` ([tackler#384](https://github.com/tunnel49/tackler/issues/384)) restates
  the requirement about the nine resources too, with a tenth. Whichever of the two is built second first gets that
  requirement restated from the spec as it is then, or it would undo the other's.
