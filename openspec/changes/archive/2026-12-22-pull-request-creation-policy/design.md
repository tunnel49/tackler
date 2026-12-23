## Context

Plan reads the state only (`-refresh=false`); Apply plans again reading the live objects and
applies only if both plans agree. The live state records no `pull_request_creation_policy`, and
loom and temple already have `collaborators_only` on GitHub.

## Decision: a setting the state doesn't record is not read

If the read filled the setting in, Apply's plan would show no change for loom and temple while the
sealed plan shows one, so the first Apply after every new setting would stop and need a second
Plan and Apply. Instead the read leaves an unrecorded setting unrecorded. Both plans then show it
being set, Apply writes it (the same value where GitHub has it already), and from then on it is
read and compared.

The same rule covers a repository that doesn't configure the setting: nothing is recorded, so
nothing is compared. An import records none either, and Apply then sets the configured value.

Not chosen: an optional and computed attribute. It records the live value of a setting nobody
configured, and still makes the two plans disagree.
