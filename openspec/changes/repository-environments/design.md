## Summary

An environment says who has to approve a run, and from which branches a run may come. Today a person sets that on a
page. With this change, Tackler can hold it as configuration. An environment that already exists is taken over as it
is, and if it matches, nothing is written. So there is no moment without protection. And if somebody changes it by
hand? Then the next Apply sees the difference and stops, before it changes anything.

## Choices

- **An environment is never deleted.** Its secrets would go with it, and Tackler can't make them again. A run that
  names a missing environment also makes GitHub create it, without any protection. So one that is taken out of the
  configuration is only forgotten by Tackler.
- **Making one never touches one that exists.** GitHub has a single request for both, so Tackler looks first, and
  asks for an import if the environment is there.
- **Whether administrators may skip the approval is always written down.** GitHub turns it on when nothing is said.
- **Reviewers may be empty.** GitHub takes only people and teams as reviewers, so each one makes a person necessary for
  every run. An environment is useful without any: it still limits the branches and holds secrets.
- **Reviewers are people, by login.** A team would need one more permission on the App. We have no use for it yet.
- **What Tackler has no setting for is refused, not dropped.** The request replaces the whole environment, so a
  wait timer that Tackler ignored would disappear without anyone seeing it in a plan.

## What GitHub does

Read from GitHub's published API description on 2026-12-29, and from the code of `go-github` v93 where it says so. None
of it has been tried on a live environment.

- `GET /repos/{owner}/{repo}/environments/{name}`: `protection_rules` is a list. The type `required_reviewers` holds
  `prevent_self_review` and `reviewers`, each with a `type` (`User` or `Team`) and a `reviewer` with `login`. The type
  `wait_timer` holds `wait_timer`, and `branch_policy` holds nothing we need. Without reviewers there is no `required_reviewers`, and
  self-review isn't prevented. `can_admins_bypass` stands beside
  the list (`go-github`; the description leaves it out).
- `deployment_branch_policy` is `null` when every branch may use the environment. With `custom_branch_policies` true,
  the branches are in `GET …/environments/{name}/deployment-branch-policies`: `branch_policies`, each with an `id`, a
  `name` and a `type` (`branch` or `tag`). With `protected_branches` true, the branches are those with protection.
- `PUT` on the same address makes or changes it. Its body holds `wait_timer`, `prevent_self_review`, `reviewers` (`type`
  and the number `id`), `can_admins_bypass` (`go-github`) and `deployment_branch_policy`. What is left out goes back to
  GitHub's default. A person's number is `id` in `GET /users/{login}`.
- `POST …/deployment-branch-policies` with `name` and `type` adds one branch, and `DELETE …/{id}` takes one away.
  With `custom_branch_policies` true and no branch in the list, no run gets in.
- In a public repository, anyone may read an environment. Writing needs `administration: write`, which the App
  `t49-tackler-repos` has.

## Risks

- `can_admins_bypass` isn't in GitHub's description of the request. So the environment is read again after each
  write, and the apply fails if it isn't as configured.
- An environment of a private repository would need `actions: read` on two Apps. All repositories we manage are public.
