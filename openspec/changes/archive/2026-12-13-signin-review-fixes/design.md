# Design

## Context

See proposal.md for the review's findings. The archived `signin-web-service` design still holds;
this file records only the choices this change makes. Its Decisions 3 (pending sign-ins in
memory) and 8 (the pending entry taken out before anything is checked) are replaced by 1 and 2
below.

## Decisions

1. **The sign-in under way is sealed in its cookie (H1).** At start the service reads a 32-byte
   key from its random source (the injected one, crypto/rand by default) and makes an AES-256-GCM
   cipher. `GET /signin` seals the state, the verifier and the start time with a fresh 12-byte
   nonce (from the same source) and puts nonce and sealed bytes, base64url, in `__Host-signin`
   (`Max-Age=600`, as before). The callback opens it; a cookie that doesn't open (altered, made
   under another key, i.e. before a restart) is refused like a missing one. Then the state is
   compared in constant time and the age checked against the time inside the seal, not the
   cookie's `Max-Age`, which the browser alone enforces.
   Alternatives: an HMAC-signed cookie (the state and verifier would be readable in the cookie;
   the verifier is the PKCE secret, so it must not be); keeping the table but bounding it per
   client (Cloud Run hides the client's address behind its front end; any cap can be filled).

2. **A state stays single-use: a set of used states, bounded by time (H1, "A reused state is
   refused").** A sealed cookie could be replayed until it expires. The code is single-use at
   GitHub, so a replay would most likely fail at the exchange, but that relies on GitHub and
   still costs calls; the spec keeps the refusal. The service keeps the SHA-256 of each state a
   callback used, with the time that state expires (start + 10 minutes), and the sweep forgets
   it after that. Only a callback that carries a cookie this process sealed can add an entry, and
   each such callback costs the caller a `GET /signin` and the service three upstream calls, so
   the set grows no faster than sign-ins are really attempted and empties within 10 minutes.
   An entry is added once the cookie opens and its state matches, before any upstream call, so a
   callback that fails later still uses its state.

3. **Stopping is a flag set under the sessions' lock (M3).** `Stop` sets it before it collects
   the sessions to revoke; the callback checks it and adds its session under the same lock, so a
   session is either seen by `Stop` or never made. A callback that finds the flag revokes its
   token at once (with the App it already read) and answers 503.

4. **Failed revocations are kept to try again (M4).** A session keeps its token, the client ID
   it was got under, and the time it was got. A revocation that fails goes to a list of pending
   revocations (the same three values). Each sweep, and `Stop` within its bound, tries each
   again: it reads the secret, and if the secret's client ID is no longer the token's (the App
   was made again), that is the failure's reason and it stays pending. An entry whose token was
   got more than 8 hours ago is dropped with a log line: GitHub has expired the token. The token
   stays in memory only, as before.

5. **The server's limits (M5).** The package makes the `http.Server` (`cmd/signin` stays thin):
   headers 10 s, whole request 15 s (requests have no body), write 60 s, idle 120 s, headers
   16 KiB. The longest request is the callback: the metadata token, the secret, the exchange,
   `GET /user` and a revocation, five calls of at most 10 s each. The installations page reads
   at most 5 pages (500 Apps, far more than the organization has) so it fits as well.

6. **No redirects, bounded bodies (L1, L3).** The client's `CheckRedirect` returns
   `http.ErrUseLastResponse`, so a 3xx comes back as an answer and fails each call's status
   check with its status. Every body is read through `io.LimitReader` of 1 MiB. The listing of
   installations uses the request's context, so it stops when the browser leaves.
   Revocations use a context of their own: they must finish even when the browser has gone.

7. **A reference for pages without a session (L2).** The reference is the time (UTC, to the
   second) and a counter the process increments for each failure, e.g. `2026-12-13T09:00:00Z
   #3`. It needs no random value, so it works even when the random source has failed (L4), and
   it is not secret. The log line holds the same reference and the upstream message.

8. **Log lines quote upstream text (L5)** with Go's `%q`, which escapes line breaks and control
   characters and keeps printable text (quotes are escaped with a backslash).

## Risks / Trade-offs

- [A restart cancels sign-ins under way] → The user starts again; it was already the case that a
  restart ends every session.
- [Each `GET /signin` still reads the secret (two calls to Google)] → An anonymous flood costs
  calls but no memory and doesn't lock the approver out. Cloud Run's concurrency limit bounds it;
  not addressed here.
- [A token whose secret stays unreadable] → Retried for 8 hours, then GitHub expires it; the log
  says so.
