## Why

A GitHub environment decides who has to approve a run before it goes on, and from which branches. Ours are set by
hand, and nothing shows when one changes. Of two of Tackler's own, `apply` and `app-import`, nobody has even written the
settings down ([settings-by-hand.md](../../../docs/settings-by-hand.md)). Tackler's provider has no resource for them.

Task: [tackler#475](https://github.com/tunnel49/tackler/issues/475).

## What Changes

- New resource `github_repository_environment`: one environment of one repository, with its reviewers, whether
  people may approve their own run, whether administrators may skip the approval, and its branches.
- An environment that exists is imported, never made again over the live one.
- Tackler never deletes an environment. Taken out of the configuration, it stays on GitHub as it is.
- The rule on `PUT` requests allows this one, since GitHub has no other call for an environment.

Secrets and variables of an environment stay outside Tackler.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-provider`: adds the requirements about environments, and the resource to "The provider is Tackler's own and
  offers only the resources listed".
- `object-writes`: replaces "Only the image push, a ruleset and topics are written with a PUT" by one that also
  allows an environment.

## Impact

- `internal/githubprovider`, `internal/testsupport/githubapi` (the fake has no environments yet),
  `tests/behaviour/github-provider/` and `docs/design.md`.
- No stage uses the resource yet, so there is nothing to apply. No App needs a new permission.
- The unbuilt change `app-installation-repositories` replaces the same requirement of `object-writes`. Whichever is
  built second is brought up to date first.
