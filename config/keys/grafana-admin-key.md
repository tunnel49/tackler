---
secret: projects/{seed}/secrets/grafana-admin-key
stage: 3-weave
---
# Tackler's key for Grafana Cloud

Tackler makes the other keys to our stack `tunnel49` with it. It can make keys, so only an approved Apply run
reads it.

1. The first time, open [Grafana Cloud](https://grafana.com), then **Security**, **Access Policies** and
   **Create access policy**. Give it the name `tackler-weave` and, as its realm, only the stack `tunnel49`. Its scopes are
   `accesspolicies:read`, `accesspolicies:write`, `accesspolicies:delete`, `stacks:read` and `stack-service-accounts:write`.
2. Choose **Add token** on that policy, without an expiration date. Name it after the month, such as
   `tackler-weave-2026-12`, since a name can't be used twice. Grafana shows the token once.
3. Paste it at once in [Google Cloud's console]({versions}), under **New version**.

To rotate it, do steps 2 and 3 again. The next Apply takes the newest version. Then delete the old token at
Grafana and disable its version in Google Cloud.
