# Tackler makes the keys to Grafana Cloud with one key of its own

**Decided:** a person makes one key at Grafana Cloud, Tackler's own. Every other key there is made by an Apply, which puts it in Secret
Manager and makes a new one each year. Access policies are made with Grafana's provider, and keys with a program of ours.

**For your change**
- Don't make a token with the Grafana provider: it would be in the state.
- Give each user of Grafana Cloud an access policy of its own, for our one stack, with only the scopes it needs.
- Tackler's own key is in the secret `grafana-admin-key`. Only Apply reads it, so Plan can't see what is live at Grafana.
- It has no expiry date as long as a person rotates it. Whoever stole it would use it at once and could make keys that outlive it,
  while a missed renewal would stop Tackler. Once Tackler rotates it itself, it gets one. After a leak, delete it at Grafana.
- Treat that key as if it could do anything at Grafana Cloud: whether it can give out more rights than it has isn't documented.

**Turned down**
- Making each key by hand: someone has to remember it every year.
- The provider's token resource (5.3.0): it has no form that stays out of the state.

**Look again when** Grafana's provider can hand on a token without keeping it, or Grafana Cloud accepts a sign-in without a stored key.

**Evidence:** 2026-12-25, from the provider's schema and Grafana's documentation. Nothing was tried at Grafana yet. The same way works for Temporal
Cloud ([0002](../0002-temporal-provider/adr.md)).
