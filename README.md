# Tackler's settings for this organization

This branch holds only settings, no code, and shares no history with `main`. Plan, Apply and App
import read it. It has `main`'s protection: every change goes through an approved pull request.

A change here starts no Plan. The next one uses it, and Apply refuses a plan that no longer matches.

`bootstrap.env` holds what the bootstrap run printed (`docs/bootstrap.md` on `main`): the project, state
bucket, key ring, sign-in provider, organization and billing account; and `ALERT_EMAIL`, the address
Google's security, billing and outage mail goes to. None is secret.
