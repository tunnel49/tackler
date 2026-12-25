---
secret: projects/{seed}/secrets/grafana-admin-key
stage: 3-weave
lifetime-days: 365
---
# Tackler's key for Grafana Cloud

Tackler makes the other keys to our stack `t49v02e4g` with it. It can make keys, so only an approved Apply run
reads it.

1. The first time, open [Grafana Cloud](https://grafana.com), then **Security**, **Access Policies** and
   **Create access policy**. Give it the name `tackler-weave` and, as its realm, only the stack `t49v02e4g`. Its scopes are
   `accesspolicies:read`, `accesspolicies:write`, `accesspolicies:delete`, `stacks:read` and `stack-service-accounts:write`.
2. Choose **Add token** on that policy, with an expiration date a year from now. Grafana shows the token once.
3. Paste it at once in [Google Cloud's console]({versions}), under **New version**.

To renew it, do steps 2 and 3 again. The next Apply takes the newest version. Then delete the old token at
Grafana and disable its version in Google Cloud.
