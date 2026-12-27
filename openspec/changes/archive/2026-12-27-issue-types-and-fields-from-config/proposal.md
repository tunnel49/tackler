## Why

Issues are to say more about themselves, such as a Story's kind and a Task's size, while their writer only writes the
text. Something can fill that in once the fields exist. The organization's issue types and fields were set by a workflow
in loom, which isn't built on any more: such settings belong here, where a change shows in a plan before it is applied.

Task: [tackler#436](https://github.com/tunnel49/tackler/issues/436), part of
[tackler#168](https://github.com/tunnel49/tackler/issues/168).

## What Changes

- `config/github/issues.yaml` lists the organization's issue types and issue fields, and stage 2 makes and keeps them.
- Six fields are new: Story kind, Task kind, Size, Certainty, Pillar and Behind it. Capture kind exists and is taken
  over with its values.
- The types in use are taken over unchanged: Theme, Capture, Proposal, Story, Bug and Task. Goal is taken over and
  turned off, since Themes have its role.
- The App `t49-tackler-tracking` may write issue fields, and `t49-tackler-plan` may read them.

## Limits to hold to

- **The types are imported, the fields are not.** Creating a type that exists fails at GitHub, so each has an `import`
  block and a description. `github_issue_field` takes a field over by its name when it is created. Plan therefore shows
  Capture kind as one to create, since it can't ask GitHub.
- **Both are part of the module `planning`**, whose credential is that App's.
- GitHub gives an App a token only with permissions that were granted to it, so both are granted on GitHub before the
  Apply.

## Capabilities

### New Capabilities

- `github-issues`: the issue types and issue fields that stage 2 plans, adopts and leaves alone.

### Modified Capabilities

- `github-labels`: what a plan without GitHub proposes includes the issue types and fields.

## Impact

- `config/github/issues.yaml`, `config/github/apps/`, `tofu/2-github`, `catalog/` and `docs/`.
- Live, one Apply of `2-github`: seven types imported, Goal changed, six fields made and Capture kind taken over. The
  sign-in service is deployed again, since it holds the Apps' manifests.
- loom's planning workflow stops managing both afterwards ([loom#920](https://github.com/tunnel49/loom/issues/920)).
  Until then its next applied run would turn Goal on again.
