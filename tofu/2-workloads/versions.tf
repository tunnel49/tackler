# Stage 2, workloads: GitHub through Tackler's own provider, Gandi DNS, and Google (docs/design.md, Stage 2).
terraform {
  required_version = "~> 1.13"

  required_providers {
    # Tackler's own provider, built from cmd/terraform-provider-github and installed from a
    # filesystem mirror, never from a registry. The only provider that talks to GitHub here.
    github = {
      source  = "tunnel49.local/tackler/github"
      version = "0.0.1"
    }
    # Gandi LiveDNS, main's community provider (design.md of stage-2-dns-records, Decision 1).
    # Its lock hashes come from the OpenTofu registry's metadata (opentofu/registry,
    # providers/g/go-gandi/gandi.json), never from HashiCorp's registry.
    gandi = {
      source  = "go-gandi/gandi"
      version = "2.3.0" # exact, as main: a new version comes in by PR
    }
    google = {
      source  = "hashicorp/google"
      version = "8.12.0" # exact, as stages 0's and 1's: a new version comes in by PR
    }
    # The random part of a project's ID, as on main (design.md of stage-2-unit-projects,
    # Decision 1). Reads and writes nothing live.
    random = {
      source  = "hashicorp/random"
      version = "3.9.1" # exact, as main
    }
  }

  # Bucket from `stage` (-backend-config). Credentials: the stage's access token in
  # GOOGLE_OAUTH_ACCESS_TOKEN, set by `stage`.
  backend "gcs" {
    prefix = "2-workloads"
  }

  # The key and method come from TF_ENCRYPTION, which `stage` sets (key provider and method
  # both named "stage", the stage's state key in Cloud KMS).
  encryption {
    state {
      enforced = true
    }
    plan {
      enforced = true
    }
  }
}
