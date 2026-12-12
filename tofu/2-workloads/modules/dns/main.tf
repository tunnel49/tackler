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

output "records" {
  description = "The record sets planned, keyed \"<zone>/<name>/<type>\"."
  value       = {}
}
