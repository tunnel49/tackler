## Why

The second real App import stopped at its first Cloud KMS call with gcloud's own message, "You do not currently have an active account selected": the import ran gcloud with an empty environment, so gcloud never saw the job's Google sign-in (or the Python that wraps the key). Thanks to the order fixed before, the code was not used.

## What Changes

- The App import runs gcloud with the job's environment, so gcloud acts as the job's Google sign-in and uses the interpreter the workflow sets.

## Capabilities

### Modified Capabilities
- `app-key-import`: a scenario that the import acts as the job's Google sign-in.

## Impact

`internal/appimport`; its behaviour test.
