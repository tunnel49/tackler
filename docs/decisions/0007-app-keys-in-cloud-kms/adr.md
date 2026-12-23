# The Apps' private keys are in Google Cloud KMS

**Decided:** the private key of each of Tackler's GitHub Apps is imported into Cloud KMS. A job has KMS sign for
it through its Google sign-in, so the key never reaches a runner. The sign-in App keeps no private key at all.

**For your change**
- First see if the App can do without a key, by trusting the job's own identity
  ([tackler#337](https://github.com/tunnel49/tackler/issues/337)).
- If it needs one: one key in KMS per App, for signing only. Don't put it in Secret Manager.
  [weave/ADR-0012](https://github.com/tunnel49/weave/blob/main/docs/decisions/0012-secrets-in-google-secret-manager/adr.md)
  is for secrets that a job has to read.
- Ask for a token with only the rights the change needs. It lasts an hour.

**Turned down**
- Secrets of a GitHub environment, or 1Password: the key is on the runner for a moment, where other code in the
  job could copy it, and an App's key doesn't expire.
- [octo-sts](https://github.com/octo-sts/app): an outside App with broad rights, or a service to run.
- A YubiKey that signs: can't be reached from a job.

**Look again when** tackler#337 is done.

**Evidence:** 2026-12-11, seven options compared in [tackler PR 1](https://github.com/tunnel49/tackler/pull/1)'s
design.
