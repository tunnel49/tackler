# Design

## Context

The App import today redeems a manifest code for one of four Apps and imports the private key
into that App's Cloud KMS key; before redeeming it finds a key for every manifest and makes an
import job, so a Google failure leaves the code usable. The sign-in App (proposal.md) is the
first App with no key: what the service needs is its client ID and client secret.

## Goals / Non-Goals

**Goals:** one place for the sign-in App's credentials that stage code makes but never fills;
the same "check Google before the code" guarantee for it; the M3 checks for every App.

**Non-Goals:** the service's read of the secret, the service account and the deployment
(`signin-deploy`); the bootstrap page (a loom PR, see proposal.md Impact).

## Decisions

1. **One secret, one JSON version holding client ID and secret.** The service reads one
   version and gets both values from the same App, so they can't drift apart (a new App gives a
   new pair together), and no `signin.client-id` file or PR is needed. Alternatives: the client
   ID in a `.client-id` file and only the secret in Secret Manager (two places to keep in step,
   one more PR per App), or two secrets (two reads, a window where they disagree).

2. **A fixed secret ID, `github-app-signin`, like the Gandi secrets.** Not found by label as the
   App keys are: a secret ID is not permanent the way a KMS key name is, so an opaque kept name
   buys nothing, and the service (change 3) gets the name as a setting. The secret carries no
   version in stage code, so nothing of its value reaches a plan or state.

3. **app-import may add versions and nothing else on the secret** (Secret Manager's version
   adder role). It can't read a version, so a compromised import run can't take the current
   secret. The plan environment and read-only identities get nothing on it.

4. **Ask Google whether the run may add a version, rather than trying it**, before the code is
   redeemed. Adding a placeholder version would leave a version without a valid value that the
   service would read as the latest. The version adder role can't read the secret's metadata,
   so the check is Secret Manager's permission test on the secret: an answer without the
   add-version permission (also what a missing secret looks like to this identity, unless Google
   answers not found) stops with the code kept. The check runs on every import, whichever App
   was chosen, because the App is known only after the code is redeemed. For the same reason the
   key lookup and the import job also run for a sign-in code; the lookup skips only the sign-in
   App's own (absent) key.

5. **The sign-in App is known by its manifest's role, `signin`.** No field is added to the
   manifest to mark "no key": the bootstrap page sends the manifest to GitHub as it is.

6. **The value reaches Google without a file or an argument.** Unlike the KMS import, which
   needs the key in a private file, the version's value never touches the disk or a command
   line (both are readable by other processes or logged); how it is handed over comes out of
   TDD. The PEM and webhook secret are dropped as soon as GitHub's answer is read. The
   behaviour tests check the recorded calls' arguments and the absence of files.

7. **M3 checks compare GitHub's answer with the manifest field by field**: `public` must be
   false, no webhook URL (the manifest's `hook_attributes` absent), callback URLs and redirect
   URL equal to the manifest's (both absent for the four existing Apps). Each refusal names
   GitHub's value and says to delete the App and create it again.

## Risks / Trade-offs

- [GitHub's documented manifest-conversion answer may not hold `public`, a webhook URL or the
  callback addresses] → a field the answer doesn't hold can't be compared and is not treated as
  a difference (refusing on absence would refuse every App). If GitHub's answer turns out to
  lack them, the M3 check gives no protection; the owner decides whether to add a read of the
  App's settings (signed as the App with the PEM still in memory) in a later change.
- [The callback URL holds the seed project's number, in a public-facing config file] → a
  project number is an identifier, not a credential; Cloud Run's address shows it anyway. The
  implementer needs the number from the owner (repository variable `GCP_SEED_PROJECT_NUMBER`).
- [The permission test passes but the add fails after redemption] → the stop says the code is
  used up and to recreate the App (spec "A version the sign-in secret refuses says the code is
  used").

## Migration Plan

Apply stage 0 (the secret and the grant) before the first sign-in import; until then every
import stops before the code at the new check, with the code kept. Nothing to roll back: the
secret has no version until an import adds one.
