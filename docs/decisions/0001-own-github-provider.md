# 0001 — Tackler keeps its own GitHub provider

Date: 2026-12-23 · Status: accepted (first chosen 2026-12-10, confirmed 2026-12-23)

## Context
Tackler manages GitHub with an OpenTofu provider of its own (`internal/githubprovider`, about 2,400
lines). A published one exists, [`integrations/github`](https://github.com/integrations/terraform-provider-github),
called the official provider here. Whether to use it has been looked into three times, because the
first answer and its reasons were never written down in this repo. `docs/design.md` gave only one
reason, which doesn't hold.

### What was considered

| Option | Why not |
|---|---|
| The official provider for everything | It has no Projects, organization issue types, or who may open issues and pull requests. The findings below apply too |
| The official provider for what it covers, our own for the rest | Both would manage the same repositories, and the official one writes every setting it knows. The findings below apply too |
| A fork of the official provider, or our additions sent to it | We would carry its whole code, or wait for its releases |
| Pulumi | Its GitHub provider is built from the official one, so it has the same gaps |
| Hosted settings services, Ansible, our own Bash | Survey in [loom#137](https://github.com/tunnel49/loom/issues/137) |

### What each round found

**1. Survey, 2026-12-10 ([loom#137](https://github.com/tunnel49/loom/issues/137)).** From documentation;
nothing was run.
- The official provider lacked issue types, Projects, and who may open issues.
- Its releases were slow: merged crash fixes waited
  ([#3651](https://github.com/integrations/terraform-provider-github/issues/3651)).
- A read-only token can't see merge settings or bypass lists, so a plan would show differences
  that aren't real. loom#137 kept this only as a point for our own provider to handle, not as a
  reason against the official one.
- Chosen: one provider of our own for all of GitHub, and no mix of two.

**2. Two reviews, the night of 2026-12-23.** One compared resource lists and code. The other also ran
version 6.13.0 against a small stand-in for GitHub: import, plan, apply, plan again.
- Labels, repositories, topics, rulesets and environments are all covered, and the run was clean.
- Both suggested switching, for those parts.
- The stand-in showed every setting to every token. GitHub doesn't, so the run couldn't show the
  problem that round 1 had predicted.

**3. Trial, the same night.** Version 6.13.0 with OpenTofu 1.13.11, against a stand-in that hides from
each token what GitHub's documentation says it hides. Read-only token for the plan, write token for
the apply, both made by Tackler's own code (`internal/apptoken`). Tackler's provider was run in the
same situations.

| | Official provider | Tackler's provider |
|---|---|---|
| Plan of a repository that already matches, read-only token | Shows merge settings as changed, every time | No changes |
| What an update of a repository sends | Every setting it knows, from the state | Only what changed |
| Hidden merge settings ignored in the code, then the wiki turned on | Also sent all merge methods off and `delete_branch_on_merge` off. The plan showed only the wiki | Sent only the wiki |
| One ruleset setting changed, bypass list hidden from the plan | Also sent an empty bypass list. The plan didn't show it | Leaves the list out of the request |
| A ruleset option it doesn't know | Dropped from the update, not shown | A rule it can't write is shown by name; an option of a rule isn't |
| Repository the token can't see | Plans to create it and its labels again | The plan fails |
| Environment reviewers removed by hand | "No changes" ([#3609](https://github.com/integrations/terraform-provider-github/issues/3609)) | Has no environments |
| Merge setting changed by hand | Lost among the false changes | Not noticed: keeps the recorded value |

- GitHub shows merge settings over REST only to a token with `contents: write`
  ([REST documentation](https://docs.github.com/en/rest/repos/repos#get-a-repository),
  [#3382](https://github.com/integrations/terraform-provider-github/issues/3382)). Plan runs on
  every branch, so it can't have that.
- Since 2026-11-25 the official provider takes pull requests only from its collaborators. Fixes for the
  hidden settings ([#3741](https://github.com/integrations/terraform-provider-github/pull/3741)), hidden
  bypass lists ([#3688](https://github.com/integrations/terraform-provider-github/pull/3688)) and unknown
  ruleset options ([#3715](https://github.com/integrations/terraform-provider-github/pull/3715)) were
  closed unmerged that day.

## Decision
- **Tackler's own provider stays the only one that manages GitHub,** in the planned rewrite
  ([#321](https://github.com/tunnel49/tackler/issues/321)) too.
- The reasons are that it plans correctly with a read-only token, sends only what changed (a ruleset
  and a list of topics can only be sent whole), fails when it can't see a repository, and can be fixed
  when we need it.
- **"Only code Tackler owns gets wide access" is no longer a reason.** Google's provider has wider
  access, and a provider can do only what its token allows.

## Consequences
- We maintain the code, and every new GitHub setting is work for us.
- Our provider doesn't notice a merge setting changed by hand. GraphQL is reported to show these
  settings to anyone who can read the repository (#3741 above). We haven't tried it.
- Moving a resource to another provider later is cheap: a `removed` block with `destroy = false` and
  an `import` block in the same plan moved a label and a ruleset with no writes to GitHub. A `moved`
  block fails between providers.

### Reconsider when
- a release of the official provider fixes #3382 and #3609, keeps a bypass list it can't see
  ([#3687](https://github.com/integrations/terraform-provider-github/issues/3687)), and keeps or shows
  ruleset options it doesn't know; or
- GitHub shows merge settings to read-only tokens; or
- keeping our provider up costs more than the problems above.

Then run round 3's table again before switching. A resource list, or a stand-in that shows
everything to every token, doesn't answer the question.

### Not tested
- Everything in round 3 ran against a stand-in, not GitHub with our Apps. What GitHub hides is from its
  documentation and the upstream issues.
- That GitHub keeps a bypass list left out of a request was also seen live, on loom-e2e
  ([#334](https://github.com/tunnel49/tackler/pull/334)).
