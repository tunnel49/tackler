# Settings made by hand

These settings are made by a person in a web page, since no code sets them yet or can. Nothing notices when one
changes, so this list holds what it takes to set each one again.

- **Whoever changes a setting by hand changes its row here** in a pull request the same day: the value, the
  reason and the date. A new one gets a new row.
- A row goes away when code takes the setting over.
- Never write a key or another secret here, only where it is kept.

How sure a value is, as of 2026-12-25:
**Read back** = read from GitHub's API that day. **Written down** = the value we wanted, from our docs or issues;
Claude's sessions can't read the live one. **Unknown** = nobody has written the value down.

## Organization rulesets
On the [rulesets page](https://github.com/organizations/tunnel49/settings/rules). All active. By hand because no App may administer the organization ([ADR 0005](decisions/0005-no-app-with-organization-admin/adr.md)). Reasons: [weave ADR 0016](https://github.com/tunnel49/weave/blob/main/docs/decisions/0016-merge-rules-for-the-organization/adr.md) and [weave#38](https://github.com/tunnel49/weave/issues/38). To be taken over by [tackler#118](https://github.com/tunnel49/tackler/issues/118), which needs [tackler#260](https://github.com/tunnel49/tackler/issues/260).

| Ruleset | Value, read back | Set |
|---|---|---|
| [`approval`](https://github.com/organizations/tunnel49/settings/rules/30332837) | Branches: default, `environment`, `environment/*`. Pull request with 1 approval, dismissed on push, squash only, extra approval for unattributed changes on. Code owners, approval of the last push and resolved conversations off. **Keep it alone in its ruleset:** the merging App is to skip this one only | 2026-12-23 |
| [`protected-branches`](https://github.com/organizations/tunnel49/settings/rules/30116132) (was `default-branch`) | Same branches. No deletion, no force push, linear history. Pull request with 0 approvals, conversations resolved, squash only, dismissal on push on, extra approval for unattributed changes on. **0 is right only while `approval` is active.** `check-code-owners` finds this ruleset by its number, `30116132`: if it is made again, change the number in `internal/codeownerscheck` | 2026-12-21, changed 2026-12-23 |
| [`release-tags`](https://github.com/organizations/tunnel49/settings/rules/30156213) | All tags: no deletion, no update, no force push | 2026-12-21 |

Written down, since the API doesn't show it to us: they target all repositories, and `protected-branches` and `release-tags` have an empty bypass list. `tunnel49-loom-merge` is to go on the list of `approval`, for pull requests only, and on no other ([loom#615](https://github.com/tunnel49/loom/issues/615)).

## Other organization settings
Written down in loom's [setup guide](https://github.com/tunnel49/loom/blob/main/docs/setup.md#org-settings-by-hand), with the reasons. Date not recorded.

| Setting | Value | Taken over by |
|---|---|---|
| [Actions](https://github.com/organizations/tunnel49/settings/actions) | All repositories. Allowed: GitHub's own actions and `anthropics/*, tunnel49/*, oven-sh/setup-bun@*`. Fork pull requests: approval for all external contributors. `GITHUB_TOKEN` reads only, and Actions may not create or approve pull requests | [tackler#80](https://github.com/tunnel49/tackler/issues/80), [tackler#265](https://github.com/tunnel49/tackler/issues/265) |
| [Member privileges](https://github.com/organizations/tunnel49/settings/member_privileges) | Members create no repositories. **Base permission: our texts disagree.** The guide says Read, [tackler#80](https://github.com/tunnel49/tackler/issues/80) says Write for now, for the sessions' account | [tackler#80](https://github.com/tunnel49/tackler/issues/80) |
| [Two-factor sign-in](https://github.com/organizations/tunnel49/settings/security) | Required | nothing yet |
| [Teams](https://github.com/orgs/tunnel49/teams) | `maintainers` (people only) and `agents` (bot accounts only) | [tackler#131](https://github.com/tunnel49/tackler/issues/131) |
| [Actions secrets](https://github.com/organizations/tunnel49/settings/secrets/actions) | `CLAUDE_CODE_OAUTH_TOKEN` and `PACKAGES_READ_TOKEN`. The guide says how to make each again | [loom#210](https://github.com/tunnel49/loom/issues/210), [tackler#227](https://github.com/tunnel49/tackler/issues/227) |
| Issue fields (Settings → Planning → Issue fields) | Capture kind is pinned to the type Capture. Story kind to Story and Task kind to Task are wanted, but not confirmed. Only then does GitHub show them on such an issue by itself. The fields themselves are in [issues.yaml](../config/github/issues.yaml) | GitHub has no API for it |

## GitHub Apps
On the [installed Apps page](https://github.com/organizations/tunnel49/settings/installations). Permissions are in the manifests: [Tackler's](../config/github/apps), [loom's](https://github.com/tunnel49/loom/tree/main/apps). GitHub has no API to change an App's permissions, so a person sets and accepts them. [tackler#156](https://github.com/tunnel49/tackler/issues/156) is to report differences.

| App | Set by hand | State |
|---|---|---|
| `tunnel49-loom-finalize` | Installed on **all repositories** ([ADR 0009](decisions/0009-apps-on-all-repositories/adr.md), [tackler#383](https://github.com/tunnel49/tackler/issues/383)). Trust policy `finalize`: `tunnel49/loom`, `.github/workflows/sandbox.yaml`, `main`, only `workflow_dispatch`, claim `job_workflow_ref` = `tunnel49/loom/.github/workflows/finalize.yaml@refs/heads/main` | Set on 2026-12-25, and seen working on tackler ([PR 419](https://github.com/tunnel49/tackler/pull/419)). Not seen yet on temple, weave and starling |
| `tunnel49-loom-merge` | Installed on **`loom-e2e` and `loom` only**, never tackler: it is to skip the approval wherever it is installed. Policy `merge`: `tunnel49/loom`, `.github/workflows/factory-merge.yaml`, `main`, only `workflow_dispatch` | Installed by 2026-12-24. The policy's event isn't confirmed. The list moves to [tackler#385](https://github.com/tunnel49/tackler/issues/385) |
| `tunnel49-loom-sessions` | Installed on **all repositories**. Trust policy `loom/build`: `tunnel49/loom`, `.github/workflows/build.yaml`, `main`, only `workflow_dispatch`. Has no private key, and never gets one | Made on 2026-12-27. Seen working on 2026-12-28, on `loom-e2e` ([run](https://github.com/tunnel49/loom/actions/runs/52304823255)) |
| `t49-tackler-tracking`, `t49-tackler-plan` | All repositories. Have **Issue fields**: write and read, to manage the issue fields ([tackler#436](https://github.com/tunnel49/tackler/issues/436)) | Granted on 2026-12-27; the Apply that made the fields used both |
| `t49-tackler-repos` | All repositories. Gets **Contents: read**, to create repositories from a template ([tackler#249](https://github.com/tunnel49/tackler/issues/249)) | Asked for, not confirmed. Needed before [PR 252](https://github.com/tunnel49/tackler/pull/252) is applied |
| `tunnel49-loom-intake` | Issues: read today. Gets **Issues: write** before the build of [loom#721](https://github.com/tunnel49/loom/issues/721) is merged, or GitHub undoes the Status it sets. Trust policy: `tunnel49/loom`, `.github/workflows/intake.yaml`, `main`, only `issues`, `workflow_run`, `schedule` and `workflow_dispatch` | Issues: not yet, as of 2026-12-25. Policy set on 2026-12-27, and seen working from `workflow_run` ([run](https://github.com/tunnel49/loom/actions/runs/52172157816)), `schedule` ([run](https://github.com/tunnel49/loom/actions/runs/52236950675)) and `issues` ([run](https://github.com/tunnel49/loom/actions/runs/52241225275)) |
| `tunnel49-loom-app-setup` | Device flow on. Installed on `loom` and `temple` | Written down |
| `tunnel49-loom-audit-dispatch` | Installed on `temple` only. Trust policy: `tunnel49/loom`, `.github/workflows/audit-dispatch.yaml`, `main`, only `workflow_run`, `schedule` and `workflow_dispatch` | Installation written down. Policy set on 2026-12-27, and seen working from `workflow_run` ([run](https://github.com/tunnel49/loom/actions/runs/52172135578)) and `schedule` ([run](https://github.com/tunnel49/loom/actions/runs/52214265648)) |
| `tunnel49-temple-audit` | Installed on all repositories. Trust policy `temple/audit`: `tunnel49/temple`, `.github/workflows/audit.yaml`, `main`, only `workflow_dispatch` | Installation written down. Policy set on 2026-12-27, and seen working ([run](https://github.com/tunnel49/temple/actions/runs/52180855560)) |
| `tunnel49-weave-renovate` | Installed on **all repositories**. Permissions: [its manifest in weave](https://github.com/tunnel49/weave/blob/main/renovate/app.json). Trust policy `weave/renovate`: `tunnel49/weave`, `.github/workflows/renovate.yaml`, `main`, only `schedule` and `workflow_dispatch`. Has no private key, and never gets one | Made on 2026-12-29. Seen working that day from `workflow_dispatch`, on loom, tackler, temple, weave and dialekt ([run](https://github.com/tunnel49/weave/actions/runs/52562644921)) |
| `tunnel49-weave-approve` | Installed on loom, dialekt and loom-e2e only. Permissions: [its manifest in weave](https://github.com/tunnel49/weave/blob/main/renovate/approve-app.json). Trust policy `weave/renovate`: the same as the App above. Has no private key, and never gets one | Made on 2027-01-02. Seen working that day from `workflow_dispatch`, on dialekt ([run](https://github.com/tunnel49/weave/actions/runs/53266467981)). That it is on no other repository isn't read back |
| Claude, Tackler's other Apps, loom's setup, planning, readonly and intake Apps | All repositories | Written down |

## Repositories
| Setting | Value | Why | Taken over by |
|---|---|---|---|
| Pages source: [loom](https://github.com/tunnel49/loom/settings/pages), [weave](https://github.com/tunnel49/weave/settings/pages) | GitHub Actions. Read back: both have a site; the source isn't shown | Their workflows publish it | [tackler#359](https://github.com/tunnel49/tackler/issues/359) |
| Pages source: [starling](https://github.com/tunnel49/starling/settings/pages), called `recordings` until 2026-12-25 18:34 UTC | GitHub Actions, set on 2026-12-25. Its workflow still [published](https://github.com/tunnel49/starling/actions/runs/51830163908) after the rename; the source itself isn't shown | [loom#652](https://github.com/tunnel49/loom/issues/652) | [tackler#359](https://github.com/tunnel49/tackler/issues/359) |
| Environments [in loom](https://github.com/tunnel49/loom/settings/environments) that Tackler leaves out | `copilot`, `plan`, `warp`. The first is GitHub's own. No workflow names the other two any more | Left over, except `copilot` | nothing: `plan` and `warp` can be deleted by hand |
| loom-e2e's settings and its ruleset `backup` | Not in Tackler's configuration, unlike the other repos. Read back: collaborators only for pull requests, branches deleted after a merge, all merge methods, no auto-merge, no wiki. `backup` on `backup/*`: no update, no deletion | Set by loom's old setup workflow | nothing yet |

## The Weave project
- [Built-in workflows](https://github.com/orgs/tunnel49/projects/2/workflows): the wanted state is in [design.md](design.md#the-weave-projects-built-in-workflows-set-by-hand), and nothing checks it. Its filter for Auto-archive, `is:closed,merged updated:<@today-14d`, was still to be set on 2026-12-24 ([loom#82](https://github.com/tunnel49/loom/issues/82)). GitHub's API can't switch these workflows.
- Sort order of the views: **unknown**. It is lost whenever a view is made again. GitHub's API takes it only when a view is made, and Tackler's provider doesn't set it. Which fields a view shows is in [projects.yaml](../config/github/projects.yaml).
- Which Status columns a board shows needs nothing by hand: it follows from the view's filter, in [projects.yaml](../config/github/projects.yaml) ([tackler#412](https://github.com/tunnel49/tackler/issues/412)).

## Google Cloud, Temporal and Grafana
| Setting | Value | Why by hand |
|---|---|---|
| [Admin groups](https://admin.google.com/ac/groups) | `gcp-organization-admins` and `gcp-billing-admins`; only admin accounts as members. Their roles are in code | Tackler doesn't manage groups |
| [Billing export](https://console.cloud.google.com/billing) | Standard and detailed usage cost, to the project `t49-prod-audit-logs-0`, dataset `billing_export` | No API ([bootstrap.md](bootstrap.md)) |
| [Budget](https://console.cloud.google.com/billing/budgets) for the whole billing account | **To be set, as of 2026-12-29.** Monthly, all projects and services, credits not counted, $10. Mail to the billing admins at 50, 90 and 100% of what is spent, and at 100% of what is forecast. It warns and stops nothing | Until it moves to code: [tackler#501](https://github.com/tunnel49/tackler/issues/501) |
| [Spend cap](https://docs.cloud.google.com/billing/docs/how-to/budgets-spend-caps) on Cloud Run | **To be set, as of 2026-12-29.** On the project `t49-prod-iac-core-0`, $5 a month, half of the budget above. Google then pauses Cloud Run there until the next month | The OpenTofu provider has no setting for it ([tackler#493](https://github.com/tunnel49/tackler/issues/493)) |
| Seed project | Made by hand; its place in the folder `foundation` and its billing account aren't changed by code | It has to exist before Tackler |
| [Temporal](https://cloud.temporal.io) | Project `weave`, its ID in [temporal.yaml](../config/weave/temporal.yaml). Service account `tackler-weave`: Read-Only on the account, Project Admin on `weave` | Making them takes a higher role than Tackler has ([ADR 0002](decisions/0002-temporal-provider/adr.md)) |
| Tackler's Temporal key | Google secret `temporal-admin-key`, renewed yearly. [Its file](../config/keys/temporal-admin-key.md) has the steps, and Plan warns 30 days ahead | Only a person can make it |
| The factory's Claude key | Google secret `claude-token` in loom's project, read only by loom's environment `act`. Added in Google Cloud's console under [Secret Manager](https://console.cloud.google.com/security/secret-manager), New version ([loom.yaml](../config/gcp/project-factory/folders/weave/loom.yaml)). When it was made and when it ends: **unknown** | Only a person can make it |
| [Grafana Cloud](https://tunnel49.grafana.net) | Stack `tunnel49`, region EU Germany, made on 2026-12-25 for [weave#52](https://github.com/tunnel49/weave/issues/52). Free plan intended, once the 14-day trial ends. It replaced a first one in Sweden | A person signs up for the account |
| Tackler's Grafana key | Token `tackler-weave-2026-12`, **without an expiry date**, on the access policy `tackler-weave`, which covers the stack `tunnel49` only. Kept in the Google secret `grafana-admin-key`, added on 2026-12-25. [Its file](../config/keys/grafana-admin-key.md) has the scopes and how to rotate it | Only a person can make the first one. It gets no expiry as long as a person rotates it ([ADR 0010](decisions/0010-tackler-makes-grafana-keys/adr.md)) |
| Grafana's key for Claude | Added on 2026-12-31. The API token of the scheduled task "Look into a Grafana alert" at Claude, without an expiry date. Nothing uses it since 2027-01-01, until it is decided what sets up our alerts ([weave#126](https://github.com/tunnel49/weave/issues/126)). Kept in the Google secret `claude-thread-key`. [Its file](../config/keys/claude-thread-key.md) has the steps | Claude makes it only on its own page, and shows it once |
