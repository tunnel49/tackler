## Why

An App that may skip the approval of pull requests is installed only on the repositories where that is
allowed, so its installation is a limit. A person sets that by hand today, with no review and no record.
Since 2026-10-13 GitHub lets an App's own token add a repository to another App's installation and remove
it, with the repository permission `installation_repositories: write`.

Task: [tackler#384](https://github.com/tunnel49/tackler/issues/384).

## What Changes

- New resource `github_app_installation_repository`: one repository in one App's installation, given by
  the installation's number (`installation`) and the repository's name (`repository`).
- Applying it adds that repository; taking it out of the configuration removes that repository. No other
  repository of the installation is touched, listed or written.
- The rule on `PUT` requests allows this one, which adds a single item and replaces nothing.

## Limits to hold to

- **The two requests** are `PUT` and `DELETE` on
  `/user/installations/{installation_id}/repositories/{repository_id}`, without a body. `repository_id` is
  the number `id` in the answer of `GET /repos/{owner}/{repo}`. `PUT` answers 204, or 304 for not modified;
  both are a success. `DELETE` answers 204, and 422 when the repository is the installation's last one or
  the App is installed on all repositories.
- **An App's token can't read which repositories another App's installation holds.** So nothing looks it up,
  and a repository removed by hand isn't noticed.
- **A refused removal always fails,** also with 404. GitHub's 404 may mean that the installation can't be
  seen, and then an App that may skip an approval would still be installed there.
- **No import.** Adding a repository that is already there changes nothing, so applying takes it over.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-provider`: adds "A repository is added to an App's installation as configured", "What an
  installation holds is taken from the state", "A repository is removed from an installation only when
  taken out" and "GitHub's refusals about an installation say what to check"; replaces "The provider is
  Tackler's own and offers its nine resources only" by the same with ten.
- `object-writes`: replaces "Only the image push, a ruleset and topics are written with a PUT" by a
  requirement that also allows this `PUT`.

## Impact

- `internal/githubprovider`, `internal/testsupport/githubapi` (which has neither request yet),
  `tests/behaviour/github-provider/`, `docs/design.md` (the provider's resources and the fake).
- The tests in `tests/behaviour/github-provider/` run `tofu` and skip themselves where it is missing. They
  run in ci.
- No stage uses the resource and no App has the permission yet, so there is nothing to apply. Both come
  with [tackler#385](https://github.com/tunnel49/tackler/issues/385).
