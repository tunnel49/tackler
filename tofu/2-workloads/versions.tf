# Root 2, workloads: GitHub (our provider), DNS at Gandi and each unit's projects (FAST
# stages 2 and 3, merged). Google calls run as tackler-workloads-ro / -rw, which have roles only
# on unit folders. docs/design.md, Roots.
terraform {
  required_version = "~> 1.13"

  required_providers {
    # Our own provider, built from cmd/terraform-provider-github and loaded from a filesystem mirror (no registry).
    # It is the only provider that talks to GitHub here (docs/design.md).
    github = {
      source  = "tunnel49.local/tackler/github"
      version = "0.0.1"
    }
    # Gandi LiveDNS (community provider). Other systems may use their own providers; GitHub
    # is only ever managed by ours (loom#137).
    gandi = {
      source  = "go-gandi/gandi"
      version = "2.3.0" # exact: providers run with org admin, so a new version comes in by PR
    }
    google = {
      source  = "hashicorp/google"
      version = "8.12.0" # exact, as in 0-bootstrap
    }
    # Random suffixes for project IDs, which are unique across all of Google.
    random = {
      source  = "hashicorp/random"
      version = "3.9.1" # exact, as above
    }
  }

  # State in the Cloud Storage bucket in t49-seed, under this root's prefix (docs/design.md,
  # State). The workflow passes the bucket (-backend-config); credentials are this root's
  # access token in GOOGLE_OAUTH_ACCESS_TOKEN (cmd/root). Nothing here is secret.
  backend "gcs" {
    prefix = "2-workloads"
  }

  # Keys and methods come from TF_ENCRYPTION, set by cmd/root (internal/root). `enforced` makes
  # OpenTofu stop rather than write an unencrypted state or plan when that is missing.
  encryption {
    state {
      enforced = true
    }
    plan {
      enforced = true
    }
  }
}
