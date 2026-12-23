---
secret: projects/{seed}/secrets/temporal-admin-key
stage: 3-weave
lifetime-days: 365
---
# Tackler's key for Temporal Cloud

Tackler sets up the namespaces and service accounts in Temporal's project `weave` with it. Only an approved
Apply run reads it.

1. The first time, open the project `weave` at [Temporal Cloud](https://cloud.temporal.io), its **Identities** page and
   **Service Accounts**, and create one: name `tackler`, role **Project Admin**.
2. Create an API key for that service account, expiring in one year. Temporal shows the key once.
3. Paste it at once in [Google Cloud's console]({versions}), under **New version**.

To renew it, do steps 2 and 3 again. The next Apply takes the newest version. Then delete the old key at
Temporal and disable its version in Google Cloud.
