terraform {
  required_version = "~> 1.12"

  required_providers {
    # Our own provider, built from provider/ and loaded from a filesystem mirror (no registry).
    # It is the only provider that talks to GitHub here (docs/design.md).
    tackler = {
      source  = "tunnel49.local/tunnel49/tackler"
      version = "0.0.1"
    }
  }

  # State lives on the orphan branch `state` of this repo, checked out at ../.state by the
  # workflow and committed back after apply. The workflow's concurrency group is the lock.
  backend "local" {
    path = "../.state/tackler.tfstate"
  }

  # Keys and methods come from TF_ENCRYPTION (.github/actions/encryption). `enforced` makes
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
