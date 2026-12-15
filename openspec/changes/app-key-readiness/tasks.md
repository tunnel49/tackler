## 1. Service

- [ ] 1.1 Scenario "A setting is missing" (KEYRING, APP_KEYS, APP_IMPORT_URL)
- [ ] 1.2 Scenario "APP_KEYS doesn't name every App"
- [ ] 1.3 Scenario "An installed App whose key isn't imported"
- [ ] 1.4 Scenario "An App not installed whose key isn't imported"
- [ ] 1.5 Scenario "The key is read as the service's own identity"
- [ ] 1.6 Scenario "Cloud KMS can't tell"
- [ ] 1.7 Scenario "The sign-in App's key isn't asked"

## 2. Stages

- [ ] 2.1 Scenario "The service's account reads the sign-in secret and lists the keys" (stage 0)
- [ ] 2.2 Scenario "The service is given the key ring, the App keys' labels and the import page" (stage 2; every stage 2 test file and test command gets `kms_key_ring`)

## 3. Wrap-up

- [ ] 3.1 web-sign-in's conventions: Cloud KMS is a fake, every App's key has an enabled version unless a scenario says otherwise (main spec, at archive)
- [ ] 3.2 docs/design.md, docs/bootstrap.md, CLAUDE.md
