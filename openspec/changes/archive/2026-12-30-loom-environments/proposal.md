## Why

loom's environments decide which runs reach the factory's keys and sign-ins, and they are set by hand. Read on 2026-12-30,
four of them (`prepare`, `act`, `finalize`, `build`) are open to every branch, while loom's design and
`docs/settings-by-hand.md` say `main` only. Google refuses every other branch by itself, so nothing was open, but the
environments should say the same.

This is for [tackler#324](https://github.com/tunnel49/tackler/issues/324). temple has no environments.

## What Changes

- Stage 2 takes over eight environments of loom. `repo-setup`, `planning`, `readonly` and `github-pages` stay as they are.
- `prepare`, `act`, `finalize` and `build` are limited to `main` in the same Apply. Their workflows run only there.
- `copilot`, which GitHub made, and `plan` and `warp`, which no workflow uses any more, are left out.

## Capabilities

### Modified Capabilities
- `github-environments`: loom's environments are configured, and one that is taken over may be limited to `main` at once.

## Impact

- One Apply of stage `2-github`: eight imports, four of them with a change.
