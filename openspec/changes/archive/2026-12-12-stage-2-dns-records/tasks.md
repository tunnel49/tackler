## 1. Test list (one red-green-refactor cycle each, in this order; the list changes as the design emerges)

- [x] 1.1 Local runs have the Gandi provider: stage 2 now needs `go-gandi/gandi` 2.3.0 (exact, design.md Decision 1). The registry is blocked here, so the local mirror (`/home/user/tofu-mirror`, configuration `/home/user/tofu-mirror.tfrc`) must hold it unpacked under `registry.opentofu.org/go-gandi/gandi/2.3.0/linux_amd64/` (the linux_amd64 zip from the provider's GitHub release, its SHA-256 checked against the OpenTofu registry's metadata, as for `hashicorp/random` 3.9.1), and the configuration's `include`/`exclude` must name `registry.opentofu.org/go-gandi/*`. Done while proposing (container-local; SHA-256 `6c8a9092…14f5` and `h1:9kqWL+eFk/ogrQSltL9zVqjMcOqbvs3EgIJEeyNPb8U=` match the metadata). CI goes direct. Check that the existing stage 2 scenarios still run and pass once the provider is required
- [x] 1.2 dns-records, Scenario "Main's configuration manages no zone" (labels and unit projects scenarios keep passing)
- [x] 1.3 dns-records, Scenario "The provider's version is exact and locked" (lock hashes from the OpenTofu registry's metadata: every platform's `h1:` and the release's `zh:` sums; never HashiCorp's registry)
- [x] 1.4 stage-code, Scenario "The dns module holds only the Gandi credential"
- [x] 1.5 stage-code, Scenario "Stage 2 has no default Gandi provider configuration"
- [x] 1.6 stage-code, Scenario "Code that would borrow the Gandi credential fails the check" (outside any module, labels given it, no alias, token `token_labels`)
- [x] 1.7 dns-records, Scenario "Each listed record set is planned" (a scenario's own `dns.yaml` with the test zones, as unit-projects does with `units.yaml`)
- [x] 1.8 dns-records, Scenario "A record set without a lifetime gets an hour"
- [x] 1.9 dns-records, Scenario "Each listed zone gets the marker"
- [x] 1.10 dns-records, Scenario "A zone listed with no record set still gets the marker"
- [x] 1.10a dns-records, Scenario "A zone written with nothing after it is a zone with no record set" (found in 1.10: `example.net:` is YAML null, and the plan fails today on `for` over null; decided for the owner: taken as no record set, like `example.net: []`)
- [x] 1.11 dns-records, Scenario "A new value updates the record set in place"
- [x] 1.12 dns-records, Scenario "A new lifetime updates the record set in place"
- [x] 1.13 dns-records, Scenario "A record set taken out is deleted, the others kept"
- [x] 1.14 dns-records, Scenario "A zone taken out loses what stage 2 made in it"
- [x] 1.15 dns-records, Scenario "The same name and type twice is refused"
- [x] 1.16 dns-records, Scenario "An entry for the marker is refused"
- [x] 1.16a dns-records, Scenario "The same name and type in another letter case is refused"
- [x] 1.16b dns-records, Scenario "An entry for the marker in another letter case is refused"
- [x] 1.17 dns-records, Scenario "Stage 2 is planned with the Gandi provider and no network" (real provider from the mirror, stand-in Google, proxies closed)
- [x] 1.18 dns-records, Scenario "The configuration warns about existing records"
- [x] 1.19 object-writes, Scenario "The only whole write to Gandi is a record set"
- [x] 1.20 Existing scenarios still hold with the real `tofu/2-workloads/` (it now declares `token_gandi` and needs the Gandi provider): stage-code "Module tokens are ephemeral inputs" now covers `token_gandi`, "Stage 2 reads only what stage 1 handed on" and "No stage uses an authoritative IAM or ACL resource" cover the `dns` module; plan-run "Stage 2 is initialised with the built provider and nothing fetched" (its registry stand-in now also serves `go-gandi/gandi`, locally from the mirror, in CI with what `tofu init` installed; check on the PR's ci run); stage-plan's and stage-apply's stage 2 scenarios with the real stage laid over them (the Gandi token as the `dns` module's credential: `none` at Plan, `gandi-read` for the new plan, `gandi-write` only when `module.dns` changes); whole suite green: `go test -count=1 ./...`, `openspec validate --all --strict`

## 2. Documentation

- [x] 2.1 Update `config/gandi/dns.yaml` (main's comment, plus the warning of 1.18; stays `{}`), `docs/design.md` (stage 2's DNS part: record sets, the marker, the pinned provider, the `dns` module's one credential, planning without Gandi; the old worry that the plan's Gandi token can write is gone, since Plan holds none), `docs/owner-review.md` (the refused marker entry; the three points of design.md "To check on the first real run"; existing records need issue 48; the Gandi tokens go into Secret Manager by hand) and `CLAUDE.md` (layout: `config/gandi/dns.yaml`, `modules/dns`, the Gandi provider in stage 2 and its lock; the local mirror holds `go-gandi/gandi`)
