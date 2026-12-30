## Why

Tackler's sign-in page creates GitHub Apps and shows their state. Nobody uses it: it last created an App on
2026-12-15, and newer Apps are made with GitHub's own form. Yet its address is open to the internet, where anybody can
call it as often as they like.

Task: [tackler#496](https://github.com/tunnel49/tackler/issues/496).

## What Changes

- Google lets in no call from the internet, and asks every other caller for a login with a right that nobody has.
- The service, its App, its secret and the Apps' keys in Cloud KMS stay, so the opposite change switches it on again.
- Links to the page, also those in Plan's messages about an App that isn't ready, lead nowhere until then.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `signin-service`: replaces "Anyone can reach the service without an access grant" by "The service is switched off".

## Impact

- `tofu/2-github/signin.tf`, two settings of one object. No new right is needed.
- One Apply of `2-github`.
