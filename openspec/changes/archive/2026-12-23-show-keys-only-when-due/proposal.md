# Show the steps for a key only when it is due

## Why
The runs show the steps to make Tackler's Temporal key although it is there: gcloud leaves the time zone out of the
times it lists, so the key's age can't be read. And when a run can't look, it puts gcloud's whole message on the run
page and in the pull request, with steps nobody has to follow.

## What Changes
- The versions are listed in the one format in which gcloud gives whole times.
- When a run can't tell, the run page has one line with the reason in short, and the log has the whole message. The
  steps are shown only for a key that is missing or about to expire.

## Capabilities

### Modified Capabilities
- `hand-made-keys`: what is shown when a run can't look for a key.

## Impact
`internal/stage`. No stage's code changes.
