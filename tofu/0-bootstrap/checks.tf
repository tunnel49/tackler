# The configuration can't widen a read-only identity (docs/design.md, Access): every identity
# named under stages: in config/gcp/org-setup/ must be one of the three read-write identities.
# Nor can it give a person a role: every entry under groups: is a group's address. Nor can it
# hold an address: the only entry under contacts: is alerts. Messages name the file.
# A failed precondition fails the whole plan, so nothing is planned. The built-in provider makes
# no remote call.

locals {
  read_write_identities = [for k, sa in local.service_accounts : k if sa.mode == "rw"]
  read_only_identities  = [for k, sa in local.service_accounts : k if sa.mode == "ro"]
  configured_entries = flatten([
    for scope, identities in try(local.org.stages, {}) : [
      for identity, _ in identities : { scope = scope, identity = identity }
    ]
  ])
  read_only_entries = [for e in local.configured_entries : e if contains(local.read_only_identities, e.identity)]
  unknown_entries = [
    for e in local.configured_entries : e
    if !contains(concat(local.read_write_identities, local.read_only_identities), e.identity)
  ]
  # Under groups:, only a group's bare address: one with a member type (user:, serviceAccount:,
  # ...) is refused (design.md of stage-0-organization-baseline, Decision 4).
  group_entries = flatten([
    for scope, groups in try(local.org.groups, {}) : [
      for group, _ in groups : { scope = scope, group = group }
    ]
  ])
  typed_group_entries = [for e in local.group_entries : e if strcontains(e.group, ":")]
  # Under contacts:, only alerts, which stands for the address the stage is given.
  other_contacts = [for c, _ in try(local.org.contacts, {}) : c if c != "alerts"]
}

resource "terraform_data" "config" {
  input = local.configured_entries

  lifecycle {
    precondition {
      condition     = length(local.read_only_entries) == 0
      error_message = join("\n", [for e in local.read_only_entries : "config/gcp/org-setup/${local.setup_files[e.scope]} gives ${e.identity} a role under stages: read-only identities hold no role beyond their own state"])
    }
    precondition {
      condition     = length(local.unknown_entries) == 0
      error_message = join("\n", [for e in local.unknown_entries : "config/gcp/org-setup/${local.setup_files[e.scope]} names ${e.identity} under stages: not an identity of Tackler"])
    }
    precondition {
      condition     = length(local.typed_group_entries) == 0
      error_message = join("\n", [for e in local.typed_group_entries : "config/gcp/org-setup/${local.setup_files[e.scope]} names ${e.group} under groups: roles go to a group, named by its address only"])
    }
    precondition {
      condition     = length(local.other_contacts) == 0
      error_message = join("\n", [for c in local.other_contacts : "config/gcp/org-setup/organization/.config.yaml names ${c} under contacts: the only contact is alerts, the address the stage is given"])
    }
  }
}
