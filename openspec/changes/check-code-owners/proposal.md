## Why

GitHub reads `CODEOWNERS` from the branch a pull request goes to. A repository with a settings branch therefore has
several copies, and nothing keeps them the same. loom's `environment` had no copy, so
[loom PR 938](https://github.com/tunnel49/loom/pull/938) asked nobody for a review, and nothing had pointed that out.

Task: [tackler#449](https://github.com/tunnel49/tackler/issues/449).

## What Changes

- New command `check-code-owners`. For each repository in `config/github/repos.yaml` it compares the code owners file of
  every branch that the organization's ruleset `protected-branches` covers with the one on the default branch.
- A copy that is missing or differs goes on one issue in tackler, with the repository, the branch and a link. So does
  what couldn't be read, as not checked and with GitHub's own message.
- Each run replaces the issue's text, and closes the issue when everything is in order. A run that finds nothing and has
  no issue to close says nothing. The command writes nothing else.
- If the ruleset can't be read, the run fails and the issue stays as it is.

## The workflow is added by a person

The factory's agent can't change workflow files, so this change's specs and tasks hold neither the workflow nor a test
of it. Until a person adds it, in this pull request or after it, nothing runs the command. It is like
`.github/workflows/sweep-branches.yaml`, with:

- a `schedule` once a night and `workflow_dispatch` without inputs, and no other trigger;
- one job with `contents: read` and `issues: write`, in a concurrency group of its own that cancels nothing, so that two
  runs don't both open an issue;
- the steps checkout, `./.github/actions/install-toolchain`, and `go run ./cmd/check-code-owners` with `GITHUB_TOKEN` set
  to `${{ github.token }}`.

## Limits to hold to

- **The requests that read,** all with the job's own token:

| Request | What the answer holds |
|---|---|
| `GET /repos/{owner}/{repo}/rulesets/30116132`, asked of tackler itself | The organization's ruleset. `conditions.ref_name` has the lists `include` and `exclude`; today `include` is `~DEFAULT_BRANCH`, `refs/heads/environment` and `refs/heads/environment/*` |
| `GET /repos/{owner}/{repo}` | `default_branch` |
| `GET /repos/{owner}/{repo}/branches?per_page=100&page={n}` | A list with each branch's `name` and `commit.sha` |
| `GET /repos/{owner}/{repo}/contents/{path}?ref={commit}` | The file, with its `sha`. That is made from the content alone, so two copies with the same `sha` are the same. 404 when the commit has no such file |

- **A 404 means a missing file only for the last request,** once the repository and its branches have been read. For the
  others it is something that can't be read.
- **The ruleset is found by its number,** `30116132`, which the command holds. If the ruleset is ever made again, the runs
  fail with GitHub's 404 until the number is changed.
- **The commands use only Go's standard library, which reads no YAML.** The command needs only the names in `repos.yaml`,
  which are its keys without indentation. Any other line without indentation stops the run, unless it is blank or a
  comment, so no repository is left out unnoticed.
- **The issue is kept as `cmd/manual-issue` keeps its own:** it is the open one found by its title
  and its author `github-actions[bot]`. It gets no label.

## Capabilities

### New Capabilities

- `code-owners-check`: the command `check-code-owners`: which repositories and branches it checks, what it reports, and the
  issue it keeps.

### Modified Capabilities

None.

## Impact

- New `cmd/check-code-owners` with its logic in `internal/`, and `tests/behaviour/check-code-owners/`.
- `internal/testsupport/githubapi`: the fake serves neither a repository's `default_branch` nor its files yet. It already
  has rulesets, branches and issues.
- `docs/design.md` and `docs/settings-by-hand.md`.
- No stage or configuration changes, so there is nothing to apply.
- The fake follows the table above, not a recorded answer. So the workflow's first run, started by hand, is the first
  test against GitHub itself.
