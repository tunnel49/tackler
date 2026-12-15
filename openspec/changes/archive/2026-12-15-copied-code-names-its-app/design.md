# Design

## Context

The import already learns from GitHub's conversion answer which App a code is for; the `app`
input only named the run and caught a wrong pick. #143 moves the App into the copied string.

## Decisions

### `<App name>:<code>`, not a JWT or JSON

The string is copied on one device and pasted into a workflow input, often on a phone. A colon
can't occur in an App name or in GitHub's code, so the first colon splits it unambiguously.
A JWT (proposal [tackler#145](https://github.com/tunnel49/tackler/issues/145)) would carry the
same two values with a claim name each; that proposal isn't decided, and moving to it later is a
change of the parser only.

### The App part is required

A bare code is refused rather than accepted with the App learned from GitHub. Accepting it
would leave two input forms to keep working; the setup page is the one place codes come from.
Until #147 the old App bootstrap page (outside tackler) still shows a bare code: the owner puts
the App's name and a colon in front by hand. No such import is expected before #147 (the four
module Apps exist already).

### The App's name in the log, not the run name

GitHub expressions can't split a string, and the run name must never hold the code, so the run
name is a fixed text. The import writes the App's name as its first log line, before any call,
so a run that stops early still says which App it was for.

## Risks

- An old bookmark or note that says "pick the App" is stale; docs/bootstrap.md is updated.
