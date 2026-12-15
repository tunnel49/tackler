# Design

## Decision 1: Plan's rule, one source

`stage.BlockedBy(role)` returns the modules of `stage.Credentialed` whose own App is `role`, or every module when `role` is `readonly`, in `Credentialed`'s order. `leftOut` (Plan) applies the same rule module by module. The sign-in service imports `internal/stage` for this function only: the package is standard library only, so the image gains no dependency.

The App's role comes from `APP_KEYS`: its label is `app-<role>` (stage 2 writes it from `config/github/apps/<role>.json`), so the role is the label with `app-` removed. No new setting is needed.
