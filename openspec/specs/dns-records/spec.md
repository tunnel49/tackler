# dns-records Specification

## Purpose

Stage `2-workloads`' DNS at Gandi: `config/gandi/dns.yaml` lists each zone's record sets, and
stage 2 makes them match it, marks each zone it manages, leaves every other record set alone,
and plans without calling Gandi.

In the scenarios, "the test inputs" are state bucket `example-state`, billing account
`0A0A0A-1B1B1B-2C2C2C`, owner `tunnel49` and the placeholder `none` as every module's token and
as the Gandi token, with a stand-in `outputs/1-resman.json` handing on the unit `weave`. "The
test zones" is a DNS configuration listing, for zone `example.net`, the record set `www` of type
`A` with lifetime 300 and values `192.0.2.10` and `192.0.2.11`, and the record set `@` of type
`TXT` with no lifetime and the value `"v=spf1 -all"`; and for zone `example.org`, the record set
`www` of type `CNAME` with lifetime 600 and the value `www.example.net.`. "Planned" and
"applied" mean with a stand-in Gandi provider unless a scenario says otherwise. "The marker" of
a zone is the record set `_tackler` of type `TXT` with lifetime 3600 and exactly the value
`"managed-by=tackler repo=tunnel49/tackler"`.

## Requirements

### Requirement: Stage 2 makes each listed record set
For each record set a zone lists in `config/gandi/dns.yaml`, stage 2 SHALL plan exactly one
record set in that zone with the listed name, type, lifetime (3600 seconds when none is listed)
and all the listed values together, and SHALL plan no other record set but the zones' markers.

#### Scenario: Each listed record set is planned
- **WHEN** stage 2 is planned with the test inputs and the test zones
- **THEN** exactly five record sets are planned: `www` `A` in `example.net` with lifetime 300 and the values `192.0.2.10` and `192.0.2.11`, `@` `TXT` in `example.net` with the value `"v=spf1 -all"`, `www` `CNAME` in `example.org` with lifetime 600 and the value `www.example.net.`, and the marker in each of the two zones
- **AND** the plan deletes and replaces nothing

#### Scenario: A record set without a lifetime gets an hour
- **WHEN** stage 2 is planned with the test inputs and the test zones
- **THEN** `@` `TXT` in `example.net` is planned with lifetime 3600

#### Scenario: Main's configuration manages no zone
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gandi/dns.yaml`
- **THEN** the plan succeeds and plans no record set, the marker included

### Requirement: A changed record set is corrected in place
When a listed record set's values or lifetime change, stage 2 SHALL plan to update that record
set in place, and nothing else.

#### Scenario: A new value updates the record set in place
- **WHEN** stage 2 is applied with the test inputs and the test zones, then planned again with the value `192.0.2.12` added to `www` `A` in `example.net`
- **THEN** the plan updates that record set in place, its values becoming `192.0.2.10`, `192.0.2.11` and `192.0.2.12`, and proposes no other change

#### Scenario: A new lifetime updates the record set in place
- **WHEN** stage 2 is applied with the test inputs and the test zones, then planned again with the lifetime of `www` `CNAME` in `example.org` changed to 1800
- **THEN** the plan updates that record set in place, changing its lifetime only, and proposes no other change

### Requirement: Only a record set stage 2 made and that left the configuration is deleted
Stage 2 SHALL plan to delete a record set only when it is in the stage's state and no longer in
the configuration. A record set not in the state SHALL be left alone. A zone taken out of the
configuration loses its marker and every record set stage 2 made in it.

#### Scenario: A record set taken out is deleted, the others kept
- **WHEN** stage 2 is applied with the test inputs and the test zones, then planned again with `@` `TXT` taken out of `example.net`
- **THEN** the plan deletes that record set and proposes no other change

#### Scenario: A zone taken out loses what stage 2 made in it
- **WHEN** stage 2 is applied with the test inputs and the test zones, then planned again with zone `example.org` taken out of the configuration
- **THEN** the plan deletes `www` `CNAME` and the marker in `example.org` and proposes no other change

### Requirement: Each managed zone carries the marker
Every zone the configuration lists SHALL get the marker `_tackler` TXT
`"managed-by=tackler repo=tunnel49/tackler"`, which says publicly that Tackler manages the zone,
since Gandi records take no labels. No other zone SHALL get it.

#### Scenario: Each listed zone gets the marker
- **WHEN** stage 2 is planned with the test inputs and the test zones
- **THEN** the marker is planned in `example.net` and in `example.org`, once each

#### Scenario: A zone listed with no record set still gets the marker
- **WHEN** stage 2 is planned with the test inputs and a configuration listing only zone `example.net`, with no record set
- **THEN** exactly one record set is planned: the marker in `example.net`

#### Scenario: A zone written with nothing after it is a zone with no record set
- **WHEN** stage 2 is planned with the test inputs and a configuration listing only zone `example.net`, written with nothing after it (`example.net:`)
- **THEN** exactly one record set is planned: the marker in `example.net`

### Requirement: A record set listed twice is refused
A configuration that lists the same name and type twice in one zone, or lists the marker's own
name and type, whatever their letter case (DNS compares names and types case-insensitively),
SHALL be refused when the stage is checked, naming the zone, name and type, and nothing SHALL be
planned.

#### Scenario: The same name and type twice is refused
- **WHEN** stage 2 is planned with the test inputs and the test zones with a second `www` `A` entry in `example.net`, with the value `192.0.2.20`
- **THEN** the plan fails with a message that names `example.net`, `www` and `A`, and nothing is planned

#### Scenario: An entry for the marker is refused
- **WHEN** stage 2 is planned with the test inputs and the test zones with an entry `_tackler` `TXT` in `example.org`
- **THEN** the plan fails with a message that names `example.org`, `_tackler` and `TXT`, and nothing is planned

#### Scenario: The same name and type in another letter case is refused
- **WHEN** stage 2 is planned with the test inputs and the test zones with a second entry `WWW` `a` in `example.net`, with the value `192.0.2.20`
- **THEN** the plan fails with a message that names `example.net`, `www` and `A`, in any letter case, and nothing is planned

#### Scenario: An entry for the marker in another letter case is refused
- **WHEN** stage 2 is planned with the test inputs and the test zones with an entry `_TACKLER` `txt` in `example.org`
- **THEN** the plan fails with a message that names `example.org`, `_tackler` and `TXT`, in any letter case, and nothing is planned

### Requirement: The configuration says what may be listed
`config/gandi/dns.yaml` SHALL say that one entry holds every value of its name and type, and
that a name which already has records at Gandi must not be listed until Tackler can take
existing records over, because making a record set over an existing one replaces its values.

#### Scenario: The configuration warns about existing records
- **WHEN** `config/gandi/dns.yaml` is read as text
- **THEN** it says that one entry holds all values of a name and type and that listing only a new value removes the others
- **AND** it says not to list a name that already has records at Gandi, because they would be replaced

### Requirement: The Gandi provider is pinned
Stage 2 SHALL use the community Gandi provider `go-gandi/gandi` at exactly one version, `2.3.0`,
installed from the OpenTofu registry and checked against the hashes the committed dependency
lock holds for it. A new version SHALL come in only by a change to the stage's code.

#### Scenario: The provider's version is exact and locked
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** it requires `go-gandi/gandi` with the version constraint `2.3.0` and nothing looser
- **AND** its dependency lock names `registry.opentofu.org/go-gandi/gandi` at version `2.3.0`, with at least one hash

### Requirement: Stage 2's DNS is planned without Gandi
Stage 2 SHALL plan its record sets from the configuration and the state alone with the Gandi
provider configured with the placeholder token `none`, sending no request to Gandi.

#### Scenario: Stage 2 is planned with the Gandi provider and no network
- **WHEN** stage 2 is initialised with the pinned Gandi provider, Tackler's provider built from this repository and a stand-in Google provider handing on the unit `weave`, and planned with the test inputs, the test zones, an empty state and refresh off, with every network proxy pointing at a closed port
- **THEN** the plan succeeds and proposes creating exactly the five record sets of "Each listed record set is planned"
