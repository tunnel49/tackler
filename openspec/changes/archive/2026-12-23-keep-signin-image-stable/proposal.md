## Why

The sign-in program uses one small rule of Plan's, which modules an App that isn't ready blocks, and
with it gets all of `internal/stage` and what that uses. So nearly every change to Plan or Apply gives
the sign-in image a new digest, and stage 2 then has a change to apply although nothing in the sign-in
service changed.

Task: [#186](https://github.com/tunnel49/tackler/issues/186).

## What Changes

- The module table and that rule move into a small package of their own, `internal/appmodules`, that
  Plan, Apply and the sign-in service use. Nothing they do changes.
- A test changes every other package of Tackler and checks that the image keeps its digest.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `signin-image`: adds "Only a change to the sign-in program changes the image".

## Impact

- `internal/appmodules` (new), `internal/stage`, `internal/signin`.
- The move itself gives the image a new digest once, so the next Apply of stage 2 redeploys the service.
