# dns: DNS record sets in Gandi LiveDNS, from config/gandi/dns.yaml. Only the Gandi provider
# configuration the stage gives it (gandi.dns, token token_gandi).

terraform {
  required_providers {
    gandi = {
      source = "go-gandi/gandi"
    }
  }
}

variable "zones" {
  description = "Zone (domain) to its record sets: name, type, lifetime and values."
  type        = any
}

locals {
  # One record set per zone, name and type: all its values together. A zone written with
  # nothing after it (null) has none. The same zone, name and type twice fails the plan here, as
  # OpenTofu refuses a duplicate key, naming it. DNS compares names and types whatever their
  # letter case, so the key holds the name in lower case and the type in upper case.
  rrsets = merge([
    for zone, records in var.zones : {
      for r in records : "${zone}/${lower(r.name)}/${upper(r.type)}" => {
        zone   = zone
        name   = r.name
        type   = r.type
        ttl    = lookup(r, "ttl", 3600)
        values = r.values
      }
    } if records != null
  ]...)
}

# Gandi records carry no labels, so each managed zone gets one marker record set saying that
# Tackler manages it. It is public, like all DNS.
resource "gandi_livedns_record" "marker" {
  for_each = var.zones

  zone   = each.key
  name   = "_tackler"
  type   = "TXT"
  ttl    = 3600
  values = ["\"managed-by=tackler repo=tunnel49/tackler\""]

  lifecycle {
    precondition {
      condition     = !contains(keys(local.rrsets), "${each.key}/_tackler/TXT")
      error_message = "zone ${each.key}, record set _tackler TXT: this is the marker stage 2 writes in each zone; take the entry out of config/gandi/dns.yaml."
    }
  }
}

resource "gandi_livedns_record" "this" {
  for_each = local.rrsets

  zone   = each.value.zone
  name   = each.value.name
  type   = each.value.type
  ttl    = each.value.ttl
  values = each.value.values
}

output "records" {
  description = "The record sets planned, keyed \"<zone>/<name>/<type>\"."
  value       = gandi_livedns_record.this
}

output "markers" {
  description = "The markers planned, keyed by zone."
  value       = gandi_livedns_record.marker
}
