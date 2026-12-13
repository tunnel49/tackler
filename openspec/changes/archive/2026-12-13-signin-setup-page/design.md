## Context

See proposal.md for why. The sign-in service (`internal/signin`) already seals the sign-in under
way in its `__Host-signin` cookie with AES-256-GCM under a key made at start (Decision 1 of
`signin-review-fixes`), sends the same five headers on every answer, and holds no script. The
spec left three choices open.

## Goals / Non-Goals

**Goals:** the sign-in App is created from the service's own origin; GitHub's one-time code is
shown only to the browser that pressed Create.

**Non-Goals:** redeeming the code (that stays with `Setup · Import an App key`); creating the
other Apps here (they keep loom's page); deploying the service or passing the setting (change
`signin-deploy`).

## Decisions

1. **A wrong `SIGNIN_MANIFEST` stops the service at start**, rather than `/setup` saying it
   isn't configured. Every other setting already works this way; a revision that doesn't start
   fails the deploy where it is seen, while a page would show the fault only to whoever visits
   `/setup`. The cost: a broken manifest takes the sign-in down too, but the setting comes from
   a checked-in file through stage 2. The check is the one that ties the manifest to this
   service: its `callback_urls` is exactly `[<SERVICE_URL>/callback]`, so a manifest meant for
   another address (or another App) can't be offered here.
2. **The manifest is re-encoded.** The service parses the setting as a JSON object, sets
   `redirect_url` to `<SERVICE_URL>/setup` (overriding any value), and encodes it once,
   indented; that one text is both shown and posted, so what the owner reads is what GitHub
   gets. html/template escapes it in the `<pre>` and in the field's value.
3. **The setup state reuses the sign-in's seal, bound to its cookie.** The state and the time
   are sealed under the same start-time key, with the cookie's name as GCM's additional data, so
   a setup cookie can't stand in for a pre-sign-in cookie or the other way round (the
   pre-sign-in cookie is sealed the same way under its own name). A restart cancels a setup
   under way, as it does a sign-in. The setup cookie lives an hour, GitHub's life for the code.
   The state is not marked used: a reload of the return page shows the code again, which is
   harmless (the code was in the address already, and GitHub takes it once), and keeps the
   server free of any table for setups.
4. **The policy depends on the path.** `/setup` gets `form-action` with GitHub's web address
   (the origin the service is given for GitHub's web flow), in place of `'self'`, and nothing
   else changes; every other path keeps the global policy. The return page, which has no form,
   carries the same policy as the Create page: one rule per path is simpler to check.
5. **The import workflow's address is fixed in the page**
   (`https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml`); the App's name in
   the steps comes from the manifest's `name`.

## Risks / Trade-offs

- [Anyone can load `/setup` and press Create] → GitHub asks an organization owner to confirm,
  and the App made is the manifest's; its key is useful only once imported by
  `Setup · Import an App key`, which an operator runs.
- [The code is shown in a page] → only to the browser holding the sealed state; `no-store` and
  `no-referrer` keep it out of caches and of the next site's `Referer`; never logged.
