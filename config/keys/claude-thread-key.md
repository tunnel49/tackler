---
secret: projects/{seed}/secrets/claude-thread-key
stage: 3-weave
---
# Grafana's key for Claude

When an alert holds, our Grafana calls Claude with this key, and Claude starts a thread that looks into it. The key starts that
one scheduled task and nothing else.

1. Open [Claude's scheduled tasks](https://claude.ai/code/routines), then **Look into a Grafana alert** and **Edit**.
2. In the **Trigger** row, choose **+** and **API**, then **Generate token**. Claude shows the token once.
3. Paste it at once in [Google Cloud's console]({versions}), under **New version**.

To renew it, choose **Regenerate** in step 2, and do step 3. The old key stops working at once, so alerts reach nobody until
Grafana has the new one: change `key_since` in `config/weave/grafana.yaml` to that day in a pull request, and apply it.
