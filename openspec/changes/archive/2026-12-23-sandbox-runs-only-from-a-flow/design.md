## Context

A build runs its Temporal Worker in a job of `build.yaml`, which starts `sandbox.yaml` with the job's own
token. So the run of a step says who started it, and GitHub signs that in the job's identity token. Read
from real tokens on 2026-12-23, on a branch of loom-e2e:

| Started by | `event_name` | `actor_id` | `run_attempt` |
|---|---|---|---|
| a workflow's own token | `workflow_dispatch` | `41898282` (`github-actions[bot]`) | `1` |
| a session | `workflow_dispatch` | the session's account | `1` |
| a workflow's own token, then run again by a session | `workflow_dispatch` | `41898282` | `2` |

## Decisions

- **In the provider's condition, not in a grant.** The sandbox reaches the key and the Claude token through its
  environments. One condition covers all of them, also what is granted later, and Google's message says that
  the condition refused the run. A mapped attribute as Tackler's own `attribute.approved` would need every
  grant changed.
- **A first attempt only, for a run a flow started.** A re-run keeps the original actor, so without this a
  person could repeat a step outside its flow.
- **Not GitHub's rules for who may start a workflow.** They block the start itself, which is better, but list
  actors and events separately, so the push that starts `trial` would need everyone who merges on the list, and
  then they could start a step too. No App may write the organization's settings (decision 0005), so they would
  also be set by hand.

## Risks

- A workflow of loom's made for the purpose, also one on a branch, can start the sandbox with its own token and
  looks the same to Google. That takes a deliberate push. An App that only `build.yaml` can sign in as would
  close it: its ID would take the place of `41898282`.
- If GitHub changed the ID of `github-actions[bot]`, builds would fail in their first step, with Google's
  message. Reverting takes an Apply.
