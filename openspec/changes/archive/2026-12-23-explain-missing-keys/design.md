## Decisions

1. **One Markdown file for a key, `config/keys/<name>.md`.** The runs show the file's own text, so there
   is no second copy to keep in step. Its head has `secret`, `lifetime-days` and, when a stage reads the
   key, `stage`. It isn't in the YAML that declares the secret: the commands use only Go's standard
   library, which reads no YAML, and the two secrets are declared in two different stages. A comment
   there points to the file.
2. **`{seed}` and `{versions}`.** The seed project is a setting, so a file writes `{seed}`. `{versions}` in the
   text becomes the console's page for the secret's versions, where a value is added.
3. **Plan lists versions, it doesn't read one.** `gcloud secrets versions list` gives each version's state
   and when it was made. `roles/secretmanager.viewer` allows that and no value. It is granted on the
   folder `units`, so a new key in any unit's project needs no grant of its own, and on `temporal-admin-key`
   in the seed project, whose other secrets Plan can't see.
4. **The expiry is counted, not read.** Google doesn't know when another service's key expires. The steps
   say which lifetime to choose, and the version's age is compared with it.
5. **A plan that waits for a key keeps its plan ID.** Apply reads the key again and changes nothing without
   it, so no new Plan is needed once the key is there. `3-weave` is the last stage: nothing waits behind it.
6. **Not being able to look doesn't stop Plan.** The run page says so with gcloud's message. A secret that
   doesn't exist yet is passed over: the stage that makes it comes first.
