## Why

An independent security review of the sign-in service (`cmd/signin`, `internal/signin`, PR #107)
found ways to lock the approver out, to keep a token alive past the service's control, and to
learn about the setup without signing in. This change fixes them before the service is deployed
(`signin-deploy`). Findings, by severity:

- **H1** 100 anonymous `GET /signin` fill the in-memory table of sign-ins under way for 10
  minutes; the approver then gets 429.
- **M3** A callback that finishes after the service was told to stop makes a session nobody
  revokes.
- **M4** A revocation that fails (the secret can't be read, GitHub fails) is only logged: the
  token stays live up to 8 hours and the user believes they signed out.
- **M5** The HTTP server has no read, write or idle limits and no header size limit.
- **L1** Outgoing calls follow redirects; on 307/308 the body (client secret, verifier, token)
  would be sent again to the new address.
- **L2** Pages for visitors who aren't signed in show Google's and GitHub's messages (project,
  secret name, account).
- **L3** The installed Apps are read page after page without a limit, the reading goes on when
  the browser has left, and answers are read without a size limit.
- **L4** A token whose session ID can't be made (the random source fails) isn't revoked.
- **L5** Upstream text with line breaks can forge log lines.
- **L6** Sign-out relies on `SameSite=Strict` only.

## What Changes

- **Sign-ins under way keep nothing on the server (H1).** The state, the PKCE verifier and the
  start time travel in the pre-sign-in cookie, sealed (encrypted and authenticated) with a key
  the service makes from its random source when it starts. No cap and no 429 any more: any
  number of sign-ins started takes no memory and doesn't block the approver's. A restart cancels
  sign-ins under way (new key). A state stays single-use: the service remembers the hash of each
  state a callback used, until that state would have expired anyway (design.md).
- **Stopping (M3).** Once told to stop, a callback makes no session; a token it got is revoked at
  once and the page says to sign in again.
- **Failed revocations are retried (M4).** Each session keeps the App client ID its token
  belongs to. A revocation that fails is tried again at each sweep and at stop, until the token's
  own 8 hours are over. A sign-out whose revocation failed says so instead of a plain sign-out.
- **Server limits (M5).** Header, request, write and idle timeouts and a header size limit; the
  write timeout outlasts the longest request.
- **No redirects, bounded answers (L1, L3).** An outgoing call never follows a redirect: a
  redirect answer is an upstream failure. Every upstream answer is read up to 1 MiB. At most 5
  pages of installed Apps are read (500 Apps), and the reading stops when the browser leaves.
- **Upstream text only for the signed-in approver (L2).** Narrows `upstream-errors`: the log
  still holds every upstream message; a page shown to a visitor without a session no longer
  holds it, but says sign-in isn't available and gives a reference and the time, which the log
  line holds too. The service's own texts (the App isn't set up and which workflow sets it up;
  the secret can't be read) stay on the page: they hold nothing from upstream. Signed-in pages
  (the installed Apps) still show the upstream text.
- **The session ID (L4).** When it can't be made, the token is revoked.
- **Log lines (L5).** Upstream text in a log line is quoted, so its line breaks can't start a
  line.
- **Sign-out from the service's own pages only (L6).** `POST /signout` is refused when
  `Sec-Fetch-Site` is present and not `same-origin`, or `Origin` is present and not the service's
  own address.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `web-sign-in`:
  - modified: "Signing in starts GitHub's web flow with state and PKCE" (the sealed cookie),
    "A callback without its valid state is refused" (an altered cookie, a restart),
    "Only the approver gets a session" (a session ID that can't be made; no upstream text on the
    page), "A session ends after 8 hours, after an idle hour, on sign-out and at stop" (a
    callback while stopping), "The signed-in page lists the organization's installed Apps"
    (5 pages, the browser leaving), "Each sign-in is logged, and no secret is" (quoted upstream
    text);
  - removed: "Sign-ins under way are bounded" (no cap, no 429);
  - added: "Sign-ins under way keep nothing on the server", "A failed revocation is tried
    again", "Sign-out only from the service's own pages", "Outgoing calls follow no redirect and
    read at most 1 MiB", "The server limits its connections".
- `upstream-errors`: modified "The sign-in service shows the upstream reason": the upstream
  message is shown on the page only to the signed-in approver; a visitor without a session gets
  a reference that the log line also holds. This narrows what the page shows.

## Impact

- `internal/signin` (the pre-sign-in cookie, the callback, sessions and revocations, outgoing
  calls, the HTTP server's limits), `cmd/signin/main.go` (uses the package's server).
- Test support: the fake GitHub answers a redirect on a path; the fake Secret Manager can stop
  failing.
- `tests/behaviour/signin/` (new and changed scenarios), `docs/design.md`, `CLAUDE.md`.
- No new dependency (AES-GCM from the standard library).
