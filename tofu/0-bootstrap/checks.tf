# The configuration can't widen a read-only identity (docs/design.md, Access): every identity
# named under stages: in config/gcp/org.yaml must be one of the three read-write identities.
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
}

resource "terraform_data" "config" {
  input = local.configured_entries

  lifecycle {
    precondition {
      condition     = length(local.read_only_entries) == 0
      error_message = join("\n", [for e in local.read_only_entries : "config/gcp/org.yaml gives ${e.identity} a role under stages.${e.scope}: read-only identities hold no role beyond their own state"])
    }
    precondition {
      condition     = length(local.unknown_entries) == 0
      error_message = join("\n", [for e in local.unknown_entries : "config/gcp/org.yaml names ${e.identity} under stages.${e.scope}: not an identity of Tackler"])
    }
  }
}
