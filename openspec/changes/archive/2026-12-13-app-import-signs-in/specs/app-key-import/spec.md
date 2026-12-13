## ADDED Requirements

### Requirement: The import acts as the job's Google sign-in
The App import SHALL run every Cloud KMS call with the job's environment, so that it acts as the Google sign-in the workflow made and uses the workflow's settings for gcloud.

#### Scenario: The import acts as the job's Google sign-in
- **WHEN** the App import runs with the sign-in's credential file and `CLOUDSDK_PYTHON` in its environment
- **THEN** every gcloud call it makes has both in its environment
