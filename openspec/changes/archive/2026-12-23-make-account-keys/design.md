## Decisions

1. **A program of ours makes the key, not `temporalcloud_apikey`.** That resource keeps the key in the
   state, and any branch's Plan can read a state.
2. **`terraform_data` with a `local-exec` provisioner runs it.** OpenTofu then plans it, orders it after the
   account and records that it was done. When it fails, OpenTofu marks the object tainted, and the next
   plan makes a new key. A resource in a provider of ours would do the same with far more code.
3. **The program takes its two tokens from OpenTofu's environment,** which it inherits. Named in the
   provisioner, they would be ephemeral values, for which OpenTofu hides the program's messages.
4. **Renewal is a trigger that changes once a year,** on 2 July. Plan doesn't ask Temporal, so it can't see
   when a key expires. A key lasts 18 months (548 days): half a year to apply the change. An
   ephemeral resource was no choice: it would make a key at every plan.
5. **The old key isn't deleted.** What uses it reads the newest version when it starts next, and it expires by itself.
6. **The grant is on the folder `units`, in the configuration** like the other stages' roles, so a secret for another
   application's key needs none of its own. `roles/secretmanager.secretVersionAdder` reads nothing.
