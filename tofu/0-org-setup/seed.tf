# The seed project's objects that say who may do what: identity pool and provider, key ring and
# keys, state bucket, Gandi secrets and every stage's service accounts. Every name comes from an
# input or is main's fixed name; nothing is named anew (docs/design.md, Stage 0).

locals {
  description = "Managed by Tackler (tunnel49/tackler, stage 0-org-setup)."
  # projects/<seed>/locations/<location>/keyRings/<name>
  key_ring_location = element(split("/", var.kms_key_ring), 3)
  key_ring_name     = element(split("/", var.kms_key_ring), 5)
}

# The seed project itself, made by hand before the bootstrap run (taken into the state by
# the bootstrap run, or by tofu/0-org-setup/maintenance.tf for the live organization). Stage 0
# sets its display name (FAST's) and labels only: it never moves the project that holds its own
# state or changes its billing (design.md of change seed-project-in-stage-0, Decision 1).
resource "google_project" "seed" {
  project_id = var.seed_project
  name       = local.org.seed_project
  # managed-by and tackler-stage come from the provider's default_labels. Classes
  # (docs/design.md): Tackler's own, as the live seed project was labelled by hand.
  labels          = { tackler-role = "seed", integrity-tier = "control", data-class = "internal" }
  deletion_policy = "PREVENT"
  # Changed only once iac-org-rw may update it (access.tf, iac_org_seed_updater).
  depends_on = [google_project_iam_member.iac_org_seed_updater]
  lifecycle {
    prevent_destroy = true
    ignore_changes  = [folder_id, org_id, billing_account, auto_create_network]
  }
}

# The APIs stage 0's objects use, turned on in the seed project, one object per API. Every
# resource in the seed project depends on them, so a run on a new seed project turns them on
# first. Removing one from this list, or destroying it, never turns its API off, nor the APIs
# that depend on it. serviceusage must already be on to turn anything on (new projects have it);
# it is listed so that it stays managed.
resource "google_project_service" "seed" {
  for_each = toset([
    "iam.googleapis.com",
    "iamcredentials.googleapis.com",
    "sts.googleapis.com",
    "cloudkms.googleapis.com",
    "storage.googleapis.com",
    "secretmanager.googleapis.com",
    "cloudresourcemanager.googleapis.com",
    "cloudbilling.googleapis.com",
    "serviceusage.googleapis.com",
    "orgpolicy.googleapis.com",
    "logging.googleapis.com",
    "essentialcontacts.googleapis.com",
    "artifactregistry.googleapis.com",
    "run.googleapis.com",
    "billingbudgets.googleapis.com",
    "monitoring.googleapis.com",
  ])
  project                    = var.seed_project
  service                    = each.key
  disable_on_destroy         = false
  disable_dependent_services = false
}

# Google keeps a log line for each call to a Cloud Run service, whoever makes it, and charges for
# storing it. The seed project stores none. What a service writes itself is kept.
resource "google_logging_project_exclusion" "requests" {
  project     = var.seed_project
  name        = "cloud-run-requests"
  description = "Calls to a service can't run up a bill for logs. ${local.description}"
  filter      = "log_id(\"run.googleapis.com/requests\")"
  depends_on  = [google_project_service.seed, google_organization_iam_member.stage]
}

# Workload Identity: GitHub's OIDC tokens. Roles are granted to one repository's GitHub
# environments (attribute.repo_env, attribute.approved), never to a key.
resource "google_iam_workload_identity_pool" "github" {
  project                   = var.seed_project
  workload_identity_pool_id = "github"
  display_name              = "GitHub Actions"
  description               = local.description
  depends_on                = [google_project_service.seed]
}

resource "google_iam_workload_identity_pool_provider" "tackler" {
  project                            = var.seed_project
  workload_identity_pool_id          = "github"
  workload_identity_pool_provider_id = "tackler"
  display_name                       = "tackler"
  description                        = local.description
  attribute_mapping = {
    "google.subject"        = "assertion.sub"
    "attribute.repository"  = "assertion.repository"
    "attribute.environment" = "assertion.environment"
    "attribute.ref"         = "assertion.ref"
    "attribute.repo_env"    = "assertion.repository + ':' + assertion.environment"
    # The approval (locals.tf, approved_mapping).
    "attribute.approved" = local.approved_mapping
  }
  # This repository only, pinned by ID too, so a repository made later under the same name, or the
  # repository moved to another owner, is not trusted. On main only, but for environment plan,
  # which any branch may use, so a pull request's files can be planned before the merge
  # (tackler#205). A tag or a pull request's merge ref (refs/pull/<n>/merge) is not a branch.
  attribute_condition = "assertion.repository == '${var.repo}' && assertion.repository_id == '${var.repo_id}' && assertion.repository_owner_id == '${var.owner_id}' && (assertion.ref == 'refs/heads/main' || (assertion.environment == 'plan' && assertion.ref.startsWith('refs/heads/')))"
  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }
  depends_on = [google_project_service.seed, google_iam_workload_identity_pool.github]
}

# Keys, the ring and the bucket are permanent: a plan that would destroy or replace one fails
# (prevent_destroy). Names that can never be deleted or changed are opaque (t49-<6>), given once and kept as
# inputs; what a key is for lives in its label tackler-role, which can change.
resource "google_kms_key_ring" "tackler" {
  project    = var.seed_project
  name       = local.key_ring_name
  location   = local.key_ring_location
  depends_on = [google_project_service.seed]
  lifecycle {
    prevent_destroy = true
  }
}

# A name kept for each stage's state key, made once: a key the inputs don't name (a stage added
# after the bootstrap run, whose key isn't on the ring yet) takes it. Opaque and random, as every
# key name (docs/fast.md).
resource "random_string" "state_key" {
  for_each = local.stages
  length   = 6
  upper    = false
  special  = false
}

# One state key per stage: a stage's service accounts can use only their own. A key the inputs
# name (found on the ring by its label) keeps that name.
resource "google_kms_crypto_key" "state" {
  for_each   = local.stages
  name       = lookup(var.state_keys, each.value, "t49-${random_string.state_key[each.key].result}")
  labels     = { tackler-role = "state-${each.value}" }
  key_ring   = var.kms_key_ring
  purpose    = "ENCRYPT_DECRYPT"
  depends_on = [google_project_service.seed, google_kms_key_ring.tackler]
  lifecycle {
    prevent_destroy = true
  }
}

# GitHub App keys: import-only, Cloud KMS signs with them (.github/actions/mint-app-token).
resource "google_kms_crypto_key" "app" {
  for_each                      = var.app_keys
  name                          = each.value
  labels                        = { tackler-role = "app-${each.key}" }
  key_ring                      = var.kms_key_ring
  purpose                       = "ASYMMETRIC_SIGN"
  import_only                   = true
  skip_initial_version_creation = true
  version_template {
    algorithm        = "RSA_SIGN_PKCS1_2048_SHA256"
    protection_level = "SOFTWARE"
  }
  depends_on = [google_project_service.seed, google_kms_key_ring.tackler]
  lifecycle {
    prevent_destroy = true
  }
}

# The old state bucket: every stage's state is in FAST's buckets now, and no one is granted
# anything here. It empties itself of the old states (tackler#311); the bucket goes later
# (tackler#176). FAST's buckets below must never get such rules: they hold the live states.
resource "google_storage_bucket" "state" {
  project                     = var.seed_project
  name                        = var.state_bucket
  location                    = upper(var.location)
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  labels                      = { tackler-role = "state" }
  versioning {
    enabled = true
  }
  # A file goes 7 days after it was written and stays as an older version, the kept copy, for 30
  # more; then it is gone for good.
  lifecycle_rule {
    action {
      type = "Delete"
    }
    condition {
      age        = 7
      with_state = "LIVE"
    }
  }
  lifecycle_rule {
    action {
      type = "Delete"
    }
    condition {
      days_since_noncurrent_time = 30
      with_state                 = "ARCHIVED"
    }
  }
  depends_on = [google_project_service.seed]
  lifecycle {
    prevent_destroy = true
  }
}

# FAST's three state buckets (FAST v61.0.0, iac-0's buckets): iac-org-state for stage 0's state,
# iac-stage-state for the later stages', iac-outputs for what the stages hand on. Set up as the
# state bucket; names opaque and random (docs/fast.md), kept in this state.
locals {
  fast_buckets = toset(["iac-org-state", "iac-stage-state", "iac-outputs"])
}

resource "random_string" "bucket" {
  for_each = local.fast_buckets
  length   = 6
  upper    = false
  special  = false
}

resource "google_storage_bucket" "fast" {
  for_each                    = local.fast_buckets
  project                     = var.seed_project
  name                        = "t49-${random_string.bucket[each.key].result}"
  location                    = upper(var.location)
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  labels                      = { tackler-role = each.key }
  versioning {
    enabled = true
  }
  depends_on = [google_project_service.seed]
  lifecycle {
    prevent_destroy = true
  }
}

# Later stages' state places in iac-stage-state: a managed folder per stage (FAST v61.0.0,
# iac-0's managed_folders), keyed by stage directory. 2-github is the GitHub and sign-in stage's
# name in FAST's pattern.
resource "google_storage_managed_folder" "stage" {
  for_each = toset(["2-project-factory", "2-github", "3-weave"])
  bucket   = google_storage_bucket.fast["iac-stage-state"].name
  name     = "${each.key}/"
}

resource "google_secret_manager_secret" "gandi" {
  for_each  = toset(["gandi-read", "gandi-write"])
  project   = var.seed_project
  secret_id = each.key
  replication {
    user_managed {
      replicas {
        location = var.location
      }
    }
  }
  depends_on = [google_project_service.seed]
}

# The sign-in App's client ID and secret (one JSON version, added by approved app-import runs).
# Stage code never declares a version, so no secret's value is in a plan or state.
resource "google_secret_manager_secret" "signin" {
  project   = var.seed_project
  secret_id = "github-app-signin"
  replication {
    user_managed {
      replicas {
        location = var.location
      }
    }
  }
  depends_on = [google_project_service.seed]
}

# Tackler's own key for Temporal Cloud, which stage 3-weave is applied with. The key is made
# in Temporal's console and added here by hand (docs/design.md, Stage 3).
resource "google_secret_manager_secret" "temporal" {
  project   = var.seed_project
  secret_id = "temporal-admin-key"
  replication {
    user_managed {
      replicas {
        location = var.location
      }
    }
  }
  depends_on = [google_project_service.seed]
}

# Tackler's own key for Grafana Cloud, made at Grafana and added here by hand (config/keys/).
resource "google_secret_manager_secret" "grafana" {
  project   = var.seed_project
  secret_id = "grafana-admin-key"
  replication {
    user_managed {
      replicas {
        location = var.location
      }
    }
  }
  depends_on = [google_project_service.seed]
}

# The key our Grafana starts a Claude thread with when an alert holds, made at Claude and added here by hand (config/keys/).
resource "google_secret_manager_secret" "claude" {
  project   = var.seed_project
  secret_id = "claude-thread-key"
  replication {
    user_managed {
      replicas {
        location = var.location
      }
    }
  }
  depends_on = [google_project_service.seed]
}

resource "google_service_account" "iac" {
  for_each     = local.iac_accounts
  project      = var.seed_project
  account_id   = each.key
  display_name = each.value.title
  description  = local.description
  depends_on   = [google_project_service.seed]
}

# Importing an App key takes two grants: import jobs live on the key ring, key versions on a
# key. The ring role can't touch a key; the key role is granted on the App keys only, so
# app-import can never add a version to a state key. Neither can sign, decrypt or destroy.
resource "google_project_iam_custom_role" "key_importer" {
  project     = var.seed_project
  role_id     = "tacklerKeyImporter"
  title       = "tackler key importer"
  description = "Add an imported version to a GitHub App key; cannot sign, decrypt or destroy"
  permissions = [
    "cloudkms.cryptoKeys.get", "cloudkms.cryptoKeyVersions.create", "cloudkms.cryptoKeyVersions.get",
    "cloudkms.cryptoKeyVersions.list",
  ]
  depends_on = [google_project_service.seed]
}

resource "google_project_iam_custom_role" "import_jobs" {
  project     = var.seed_project
  role_id     = "tacklerImportJobs"
  title       = "tackler import jobs"
  description = "Create and use KMS import jobs on the key ring; no access to any key"
  permissions = ["cloudkms.importJobs.create", "cloudkms.importJobs.get", "cloudkms.importJobs.useToImport"]
  depends_on  = [google_project_service.seed]
}

resource "google_project_iam_custom_role" "key_lister" {
  project     = var.seed_project
  role_id     = "tacklerKeyLister"
  title       = "tackler key lister"
  description = "List the keys of the key ring with their labels, and their versions' states; no key material, no use of a key"
  permissions = ["cloudkms.cryptoKeys.list", "cloudkms.cryptoKeyVersions.list"]
  depends_on  = [google_project_service.seed]
}

# Plan and Apply find a stage's state place by its bucket's tackler-role label (spec state-move):
# listing the seed project's buckets gives their names and labels, no object, setting or access.
resource "google_project_iam_custom_role" "bucket_lister" {
  project     = var.seed_project
  role_id     = "tacklerBucketLister"
  title       = "tackler bucket lister"
  description = "List the seed project's buckets with their names and labels; no object, setting or access"
  permissions = ["storage.buckets.list"]
  depends_on  = [google_project_service.seed]
}

# Deploying the sign-in service (stage 2, as iac-github-rw), in two roles (design.md Decision 1
# of signin-deploy-review-fixes): run_deployer acts on the existing service (read, changed and
# deleted) and is granted limited to the service tackler (access.tf); run_lister holds what
# Cloud Run checks on the project or location (listing, operations) or before the service
# exists (its create, with its invoker check off: run.services.setIamPolicy; change
# cloud-run-create-unconditioned: a create isn't allowed through the name condition), so it is
# granted without a condition. Nothing else of Cloud Run (no
# jobs, worker pools or domain mappings).
resource "google_project_iam_custom_role" "run_deployer" {
  project     = var.seed_project
  role_id     = "tacklerRunDeployer"
  title       = "tackler run deployer"
  description = "Read, update and delete the Cloud Run service; nothing else of Cloud Run"
  permissions = [
    "run.services.get", "run.services.update", "run.services.delete",
    "run.services.getIamPolicy",
    "run.revisions.get", "run.revisions.list", "run.configurations.get", "run.configurations.list",
    "run.routes.get", "run.routes.list",
  ]
  depends_on = [google_project_service.seed]
}

# Updating the seed project (its display name and labels, google_project.seed): stage 0's
# read-write identity didn't create it, so it isn't its owner as it is the logs project's.
resource "google_project_iam_custom_role" "project_updater" {
  project     = var.seed_project
  role_id     = "tacklerProjectUpdater"
  title       = "tackler project updater"
  description = "Update the seed project's display name and labels"
  permissions = ["resourcemanager.projects.update"]
  depends_on  = [google_project_service.seed]
}

resource "google_project_iam_custom_role" "run_lister" {
  project     = var.seed_project
  role_id     = "tacklerRunLister"
  title       = "tackler run lister"
  description = "List Cloud Run services and locations, read their operations, create a service with its invoker setting"
  permissions = [
    "run.services.list", "run.services.create", "run.services.setIamPolicy",
    "run.operations.get", "run.operations.list", "run.locations.list",
  ]
  depends_on = [google_project_service.seed]
}

# The sign-in service (openspec/specs/signin-service): its image repository and its own account,
# both here so they exist before stage 2 deploys it (Apply pushes the image before stage 2 is
# applied). Stage 2 names them from these fixed names. The repository (and so its grant,
# access.tf) waits for the seed project's configured grants: among them
# roles/artifactregistry.admin for iac-org-rw, who applies this stage and may get it
# in the same run (config/gcp/org-setup/).
resource "google_artifact_registry_repository" "tackler" {
  project       = var.seed_project
  location      = var.location
  repository_id = "tackler"
  format        = "DOCKER"
  mode          = "STANDARD_REPOSITORY"
  description   = local.description
  depends_on    = [google_project_service.seed, google_project_iam_member.stage]
}

resource "google_service_account" "web" {
  project      = var.seed_project
  account_id   = "tackler-web"
  display_name = "Tackler sign-in service"
  description  = local.description
  depends_on   = [google_project_service.seed]
}
