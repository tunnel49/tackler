# Design

## Context

See proposal.md for why. The specs (`web-sign-in`, the added `upstream-errors` requirement) fix
what the service does seen from outside. This file records the choices they leave open. Changes
`signin-app-secret` (the App and its secret) and `signin-deploy` (Cloud Run, image, stage code)
follow; nothing here depends on them, and the fakes stand in for what they will provide.

## Goals / Non-Goals

**Goals:** the program the image will run, tested in-process against fakes.

**Non-Goals:** the Dockerfile and image build, stage code, the App manifest, the import of the
secret, a custom domain (#101), more than one instance, any page beyond sign-in and the list of
installed Apps.

## Decisions

1. **A Go command with its logic in an internal package, stdlib only.** As every other Tackler
   command: the command is thin, the logic is testable in-process. Behaviour tests start the
   service's handler with what it depends on passed in: the base URLs of GitHub's web flow,
   GitHub's API, the metadata server and Secret Manager; the settings; a clock; a random source;
   a log writer; and a way to tell it to stop. Names and shapes of these come out of TDD. The
   fake GitHub API (`internal/testsupport/githubapi`) grows the web flow, `GET /user`, the
   organization's installations and user-token revocation; the metadata server and Secret
   Manager get small fakes of their own.

2. **Settings come from the environment.** `APPROVER_GITHUB_ID`, `GITHUB_ORG`, `SERVICE_URL`
   (the service's own address, from which the one `redirect_uri` is made) and `SIGNIN_SECRET`
   (the secret's full name, `projects/<p>/secrets/<name>`), plus Cloud Run's `PORT`. Change 3
   sets them. Alternative: flags; environment variables are what Cloud Run passes most simply and
   what the other commands already read.

3. **Sessions and pending sign-ins in memory, one instance.** A map behind a lock, keyed by a
   random ID (32 bytes from the injected random source, base64url). Nothing is persisted, so a
   restart ends every session; the owner signs in again. This needs Cloud Run's maximum of one
   instance (change 3). Alternatives: an encrypted cookie holding the token (the token would
   leave the server, which #9's review rules out); Firestore or Memorystore (a store to secure,
   for one user). The ID in the cookie is not the token and is compared in constant time.

4. **Ending sessions: on each request and by a sweep each minute.** Expiry is checked on every
   request that carries the cookie, and a sweep driven by the injected clock ends sessions past
   their idle or absolute limit with no request, so a token is revoked within about a minute of
   its session's end. On stop (SIGTERM from Cloud Run, which leaves 10 seconds) the service stops
   taking requests and revokes every live token before it returns. Revocation is
   `DELETE /applications/{client_id}/token` with the App's client ID and secret as basic
   authentication; a failure is logged with GitHub's message and the session ends anyway (the
   token expires at GitHub after 8 hours on its own, matching the session's limit).
   Alternative: revoke only lazily on the next request; a token could then outlive its session
   by days if nobody comes back.

5. **The callback ends on a same-site navigation, not a redirect.** The return from github.com
   is a cross-site navigation. A `SameSite=Strict` cookie set on its answer is stored, but a 302
   from there keeps the navigation cross-site in some browsers, so the next hop to `/` would come
   without the session cookie and look signed out. The callback therefore answers 200 with a
   small page that holds a meta refresh to `/` and a plain link (no script, which the CSP forbids
   anyway); that navigation starts on the service's own page and is same-site.
   For the same reason the pre-sign-in cookie is `SameSite=Lax`: a `Strict` cookie is not sent
   on the cross-site return from GitHub, so the state could never be matched. It is still
   `__Host-`, `HttpOnly`, `Secure`, lives 10 minutes and is cleared by the callback.

6. **Sign-in starts with a link, sign-out with a form.** `GET /signin` answers with a redirect
   to github.com. A form `POST` would not work: the CSP's `form-action 'self'` also governs the
   redirect that follows a form's submission, so the browser would block the hop to github.com.
   Starting a sign-in changes nothing on the server but a pending entry that expires on its own,
   so a `GET` is safe. Sign-out ends a session, so it is a `POST` to the same origin, protected by
   the `SameSite=Strict` cookie.

7. **The secret is read each time it is needed.** The client ID and secret are read from Secret
   Manager (`versions/latest:access`) with a metadata-server token whenever the service needs
   them: at `/signin`, at the callback (exchange, and revocation of a refused user), and at each
   revocation. Neither is kept between uses. A new version (an App created again, a rotated
   secret) takes effect at once, without a restart, and the secret is in memory only for the
   length of a request. The cost, two small calls to Google per use, doesn't matter for one user.
   Any 404 on the latest version counts as "not set up" (Secret Manager gives 404 both for a
   secret with no version and for a missing secret); Google's own message is shown with it.

8. **PKCE and state.** `state` and the verifier are each 32 random bytes, base64url; the
   challenge is the base64url SHA-256 of the verifier. The pending entry holds the state, the
   verifier and its time, keyed by the pre-sign-in cookie's value; the callback takes the entry
   out before checking anything else, so a state is used once even when the callback fails
   later.

9. **Log lines are plain text on standard error.** Cloud Run collects them. One line per
   callback with the GitHub user ID and the result; upstream failures with their message
   (`ghanswer.Message` for GitHub's answers, Google's `error.status` and `error.message` for
   Secret Manager). Not `annotate.Error`: that format is for the Actions run page.

## Risks / Trade-offs

- [Sessions lost on restart or a new revision] → The owner signs in again; their tokens are
  revoked on the stop that came first. Accepted for a page one person uses.
- [A second instance would not know the first one's sessions] → Change 3 limits the service to
  one instance (`signin-deploy` must keep it so).
- [A revocation fails and the token lives on] → Logged with GitHub's message; GitHub expires a
  user token after 8 hours.
- [`GET /signin` can be triggered by another site] → It only makes a pending entry that expires
  in 10 minutes; nothing is exchanged without the browser's own pre-sign-in cookie.
