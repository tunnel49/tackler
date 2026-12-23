## Why

Loom's automation finds its repositories by the topic `loom`, which loom's repo-setup adds.
Tackler is to take that over (tackler#221). Issue: tackler#313.

## What Changes

- `github_repository_settings` gets an optional `topics`: the repository's whole set of topics.
  It follows the rules of the optional settings beside it.
- `config/github/repos.yaml` sets the topics as they are today: `loom` on loom and temple, none on
  tackler (loom's repo-setup would otherwise take tackler for one of its repositories).
- `object-writes` allows one more `PUT` to the GitHub API: a repository's topics. GitHub has no
  call for one topic.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "A repository's topics are set where configured" and "Topics Tackler
  doesn't manage are left as they are"; modifies "A label is read first and only differences are
  written" (the allowed `PUT`) and "The provider is Tackler's own and offers its eight resources
  only" (the new attribute).
- `github-repo-settings`: adds "Loom's repositories have the topic loom".
- `object-writes`: replaces "Only the image push writes whole objects to a registry" with "Only the
  image push, a ruleset and topics are written with a PUT", and modifies "A Status field's
  options are written as one list that keeps their IDs" (topics are the other whole list).

## Impact

`internal/githubprovider`, `internal/testsupport/githubapi`, `tofu/2-github/modules/repos`,
`config/github/repos.yaml`, their tests, `docs/design.md` and `CLAUDE.md`. No new App permission:
topics need Administration write, which the repos App has. The first Plan after the merge shows
three updates in place in stage 2.
