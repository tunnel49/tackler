---
secret: projects/t49-ja2hvq/secrets/temporal-api-key
lifetime-days: 365
---
# Loom's key for Temporal Cloud

Loom's builds sign in to the namespace `loom` with it. Its service account, `loom-build`, is made by
stage `3-weave`, so apply that first.

1. On [Temporal Cloud's API keys](https://cloud.temporal.io/keys), choose **Create API Key** for the
   service account `loom-build`, expiring in one year. Temporal shows the key once.
2. Paste it at once in [Google Cloud's console]({versions}), under **New version**.

To renew it, do both steps again. The next build takes the newest version. Then delete the old key at
Temporal and disable its version in Google Cloud.
