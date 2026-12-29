## Why

Tackler's workflows run in three environments: `plan`, `apply` and `app-import`. They are set by hand, and nothing shows
when one changes. The settings of `apply` and `app-import` aren't written down anywhere.

Task: [tackler#476](https://github.com/tunnel49/tackler/issues/476).

## What Changes

- New file `config/github/environments.yaml`: per repository, its environments by name, each with its reviewers,
  whether people may approve their own run, whether administrators may skip the approval, and its branches. All four
  are written out for each environment.
- Its first entries are `plan`, `apply` and `app-import` of `tackler`, with the settings they have today.
- The live environments are imported as they are, so the Apply writes nothing to GitHub.

**Tackler manages its own `apply` too.** Changing it takes an approved pull request and an Apply that the approver
starts, like any other change. The environment isn't what protects Apply: Google is
([ADR 0004](../../../docs/decisions/0004-starting-apply-is-the-approval/adr.md)).

**No environment has to have a reviewer.** GitHub takes only people and teams there, so a reviewer makes a person
necessary for every run. A person approves in Tackler in two other places: a pull request to `main`, and starting Apply
or App import, which Google checks. So a reviewer that an environment has today protects nothing more. It is taken over
as it is, so that the import writes nothing, and taking it out afterwards is a change of one line.

The environments of loom and temple follow in [tackler#324](https://github.com/tunnel49/tackler/issues/324).

## Capabilities

### New Capabilities

- `github-environments`: the environments stage `2-github` manages, and how the live ones are taken over.

### Modified Capabilities

None.

## Impact

- `config/github/environments.yaml`, `tofu/2-github` (the module `repos`, `import` blocks and descriptions), their
  tests, `docs/design.md`, and the two rows in `docs/settings-by-hand.md`, which go away.
- It needs the change `repository-environments` first, then an Apply of `2-github`. If a live environment isn't as
  described, that Apply stops before it writes anything.
- The live settings have to be read from GitHub's settings page before this is written.
