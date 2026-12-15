# Design

## Decisions

### A list of manifests in one setting, the sign-in App's apart

`SIGNIN_MANIFEST` stays as it is: the service checks its callback against its own address,
which the other Apps don't have. The others come in one JSON array, `APP_MANIFESTS`, read by
stage 2 with `fileset` over `config/github/apps/*.json`, so a new App needs no stage code
change. An environment variable holds up to 32 KiB on Cloud Run; four manifests are under 2 KiB.

### The App is sealed with the setup's state

The return from GitHub carries only `code` and `state`. The App is put into the setup cookie
next to the state, so the code page names the App the browser started, and nothing in the
return's address can name another (a mismatch would still be caught by the import, which checks
GitHub's answer, but the page should never show a wrong string).

### `/setup` without `app` stays the sign-in App's page

The sign-in App is created first, before anyone can sign in, and docs link to `/setup`. Keeping
that page as it is (plus links) avoids a second click on the very first step.

## Risks

- Creating a module App that already exists on GitHub fails on GitHub's side (the name is taken);
  the owner deletes the old App first. Slice 2 of #147 shows which Apps exist.
