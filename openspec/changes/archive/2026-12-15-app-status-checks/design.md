# Design

## Context

`statuses()` returned on the first failed check. The page needs every check's answer.

## Decisions

### Decision 1: Checks are evaluated in order; one that can't run is `–`

Order: Created, Key imported, Installed, Right repositories, Permissions. Created is the GitHub question (an installed App is created). Key imported is asked only for a created App other than the sign-in App (the sign-in App keeps no key: always `–`). Installed is read from the installed Apps list. Right repositories and Permissions are read only for an installed App; Right repositories means all repositories for an App of `APP_MANIFESTS` and any for the sign-in App, which needs none of them. A failed check doesn't stop the later ones that don't depend on it; the next step is the first failed check's links, as before.

### Decision 2: Marks as text, class for colour

A cell is `<td class="yes">✓</td>`, `no` / `✗`, `na` / `–`, `unknown` / `? <message>`. The mark is text, so it reads without CSS and in a screen reader's table.

## Risks / Trade-offs

- Eight columns are wide on a phone; the table scrolls in its own box (PR 163's style sheet).
