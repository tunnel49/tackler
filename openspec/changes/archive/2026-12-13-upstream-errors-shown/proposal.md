## Why

The first real run of the App import stopped with "the keys of key ring t49-mf7yig can't be listed" and nothing else: Google's own reason was dropped, so nobody could tell what was wrong. Worse, it had already redeemed GitHub's one-time code, so the App it was for was left without a key and had to be deleted. Tackler's commands replaced upstream messages (gcloud, OpenTofu, GitHub) with their own words in many places; stage-apply's spec even required it. An error that hides its cause makes every failure a guessing game.

## What Changes

- Every Tackler command passes the upstream program's or API's own message on when a call fails: gcloud's and OpenTofu's standard error (never their standard output, which can hold a token or a state), GitHub's error message and status, and the transport's reason when GitHub can't be reached. Credentials, secrets and tokens are still never shown.
- An `::error::` annotation keeps every line of the message (line breaks escaped), not only the first.
- The App import checks everything on Google's side first (the App keys on the ring, a new active import job) and only then redeems GitHub's one-time code, so a failure there leaves the code usable; its error says so.
- **BREAKING** for stage-apply's spec: a credential that can't be obtained now shows GitHub's or Google's reason (still no credential or secret).

## Capabilities

### New Capabilities
- `upstream-errors`: failures of gcloud, OpenTofu and GitHub reach the log with the upstream message.

### Modified Capabilities
- `stage-apply`: a credential that can't be obtained shows the upstream reason.
- `app-key-import`: Google's side is checked before the code is redeemed; refusals import nothing (they may follow a Cloud KMS read).

## Impact

`internal/run` (`Result.Failed`), new `internal/annotate` and `internal/ghanswer`; `internal/stage`, `internal/apptoken`, `internal/appimport`, `internal/operator`, `internal/planid`; their tests; CLAUDE.md (the rule).
