# dns — DNS records in Gandi LiveDNS, one resource per name and type (an rrset: all its values
# together). Token: a Gandi personal access token restricted to the managed domains' DNS,
# released from Secret Manager only to the job that needs it (docs/design.md, Gandi).
#
# Adopting a zone: list every rrset that exists (an apex TXT often holds SPF and verification
# values together), add import blocks (tofu/2-workloads/imports.tf), and check the plan shows only imports.

terraform {
  required_providers {
    gandi = {
      source = "go-gandi/gandi"
    }
  }
}

variable "zones" {
  description = "Map of zone (domain) to a list of { name, type, ttl, values }."
  type = map(list(object({
    name   = string
    type   = string
    ttl    = optional(number, 3600)
    values = list(string)
  })))
}

locals {
  rrsets = merge([
    for zone, records in var.zones : {
      for r in records : "${zone}/${r.name}/${r.type}" => merge(r, { zone = zone })
    }
  ]...)
}

# Gandi records carry no labels or comments, so each managed zone gets one marker record:
# `_tackler TXT "managed-by=tackler repo=tunnel49/tackler"`. It is public, like all DNS.
resource "gandi_livedns_record" "marker" {
  for_each = var.zones

  zone   = each.key
  name   = "_tackler"
  type   = "TXT"
  ttl    = 3600
  values = ["\"managed-by=tackler repo=tunnel49/tackler\""]
}

resource "gandi_livedns_record" "this" {
  for_each = local.rrsets

  zone   = each.value.zone
  name   = each.value.name
  type   = each.value.type
  ttl    = each.value.ttl
  values = each.value.values
}
