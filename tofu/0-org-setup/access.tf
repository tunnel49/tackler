# Who may use what (docs/design.md, Access). Additive bindings (*_iam_member). Every grant
# resource here is one of design.md Decision 6's addresses: the stage tests read them by address.
# A grant names its members and objects by reference to the resources of stage 0 they are
# (tests/references.tftest.hcl); objects outside stage 0 and the pool's principals come from
# inputs.

# GitHub environments → service accounts: any plan run may act as every -ro; only the
# approver's own run of apply.yaml as every -rw.
resource "google_service_account_iam_member" "impersonate" {
  for_each           = local.iac_accounts
  service_account_id = google_service_account.iac[each.key].name
  role               = "roles/iam.serviceAccountTokenCreator"
  member             = each.value.mode == "ro" ? local.environment.plan : local.environment.apply
}

# GitHub App keys: approved Apply runs sign with every App's key, the read-only App's included.
resource "google_kms_crypto_key_iam_member" "app_sign" {
  for_each      = var.app_keys
  crypto_key_id = google_kms_crypto_key.app[each.key].id
  role          = "roles/cloudkms.signer"
  member        = local.environment.apply
}

# Approved apply and app-import runs find keys by label, so they may list the ring (names,
# labels and versions; no key material). The plan environment may only list the keys (below).
resource "google_kms_key_ring_iam_member" "find_keys" {
  for_each    = { for env in ["apply", "app-import"] : env => local.environment[env] }
  key_ring_id = google_kms_key_ring.tackler.id
  role        = "roles/cloudkms.viewer"
  member      = each.value
}

# Plan finds each stage's key by label, and sees whether each App key has an enabled version: the
# plan environment may list the ring's keys with their labels and their versions' states, and
# nothing more (no key material, no use of a key).
resource "google_kms_key_ring_iam_member" "list_keys" {
  key_ring_id = google_kms_key_ring.tackler.id
  role        = google_project_iam_custom_role.key_lister.name
  member      = local.environment.plan
}

# Plan and approved Apply runs list the seed project's buckets to find a state place by label.
resource "google_project_iam_member" "bucket_lister" {
  for_each = { for env in ["plan", "apply"] : env => local.environment[env] }
  project  = var.seed_project
  role     = google_project_iam_custom_role.bucket_lister.name
  member   = each.value
}

# app-import: import jobs on the ring, new versions on the App keys only (never a state key).
resource "google_kms_key_ring_iam_member" "app_import" {
  key_ring_id = google_kms_key_ring.tackler.id
  role        = google_project_iam_custom_role.import_jobs.name
  member      = local.environment["app-import"]
}

resource "google_kms_crypto_key_iam_member" "app_import" {
  for_each      = var.app_keys
  crypto_key_id = google_kms_crypto_key.app[each.key].id
  role          = google_project_iam_custom_role.key_importer.name
  member        = local.environment["app-import"]
}

# Both Gandi tokens, to approved Apply runs only. The keys are written out (seed.tf's), not read
# from the secrets: a for_each over a resource is unknown while it is in no state, which fails
# every `tofu import` into the stage.
resource "google_secret_manager_secret_iam_member" "gandi" {
  for_each  = toset(["gandi-read", "gandi-write"])
  project   = google_secret_manager_secret.gandi[each.key].project
  secret_id = google_secret_manager_secret.gandi[each.key].secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = local.environment.apply
}

# The sign-in App's secret: approved app-import runs add versions and read none.
resource "google_secret_manager_secret_iam_member" "signin" {
  project   = google_secret_manager_secret.signin.project
  secret_id = google_secret_manager_secret.signin.secret_id
  role      = "roles/secretmanager.secretVersionAdder"
  member    = local.environment["app-import"]
}

# Tackler's key for Temporal Cloud: approved Apply runs read it, and the members the configuration
# names (projects/core/iac-0.yaml, secrets:) may see the secret and add a version.
resource "google_secret_manager_secret_iam_member" "temporal" {
  project   = google_secret_manager_secret.temporal.project
  secret_id = google_secret_manager_secret.temporal.secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = local.environment.apply
}

resource "google_secret_manager_secret_iam_member" "temporal_config" {
  for_each = merge([
    for role, members in try(local.setup_data.seed_project.secrets["temporal-admin-key"].iam, {}) : {
      for m in members : "${role} ${m}" => { role = role, member = m }
    }
  ]...)
  project   = google_secret_manager_secret.temporal.project
  secret_id = google_secret_manager_secret.temporal.secret_id
  role      = each.value.role
  member    = each.value.member
}

# Plan and approved Apply runs look whether Tackler's own Temporal key is there and how old it is
# (config/keys/): they see the secret's versions. The role reads no value.
resource "google_secret_manager_secret_iam_member" "see_temporal" {
  for_each  = toset(["plan", "apply"])
  project   = google_secret_manager_secret.temporal.project
  secret_id = google_secret_manager_secret.temporal.secret_id
  role      = "roles/secretmanager.viewer"
  member    = local.environment[each.key]
}

# Tackler's key for Grafana Cloud: approved Apply runs read it, and the members the configuration
# names (projects/core/iac-0.yaml, secrets:) may see the secret and add a version.
resource "google_secret_manager_secret_iam_member" "grafana" {
  project   = google_secret_manager_secret.grafana.project
  secret_id = google_secret_manager_secret.grafana.secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = local.environment.apply
}

resource "google_secret_manager_secret_iam_member" "grafana_config" {
  for_each = merge([
    for role, members in try(local.setup_data.seed_project.secrets["grafana-admin-key"].iam, {}) : {
      for m in members : "${role} ${m}" => { role = role, member = m }
    }
  ]...)
  project   = google_secret_manager_secret.grafana.project
  secret_id = google_secret_manager_secret.grafana.secret_id
  role      = each.value.role
  member    = each.value.member
}

# Plan and approved Apply runs look whether Tackler's own Grafana key is there and how old it is
# (config/keys/): they see the secret's versions. The role reads no value.
resource "google_secret_manager_secret_iam_member" "see_grafana" {
  for_each  = toset(["plan", "apply"])
  project   = google_secret_manager_secret.grafana.project
  secret_id = google_secret_manager_secret.grafana.secret_id
  role      = "roles/secretmanager.viewer"
  member    = local.environment[each.key]
}

# The key our Grafana starts a Claude thread with: approved Apply runs read it, and the members the configuration
# names (projects/core/iac-0.yaml, secrets:) may see the secret and add a version.
resource "google_secret_manager_secret_iam_member" "claude" {
  project   = google_secret_manager_secret.claude.project
  secret_id = google_secret_manager_secret.claude.secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = local.environment.apply
}

resource "google_secret_manager_secret_iam_member" "claude_config" {
  for_each = merge([
    for role, members in try(local.setup_data.seed_project.secrets["claude-thread-key"].iam, {}) : {
      for m in members : "${role} ${m}" => { role = role, member = m }
    }
  ]...)
  project   = google_secret_manager_secret.claude.project
  secret_id = google_secret_manager_secret.claude.secret_id
  role      = each.value.role
  member    = each.value.member
}

# Plan and approved Apply runs look whether that key is there and how old it is
# (config/keys/): they see the secret's versions. The role reads no value.
resource "google_secret_manager_secret_iam_member" "see_claude" {
  for_each  = toset(["plan", "apply"])
  project   = google_secret_manager_secret.claude.project
  secret_id = google_secret_manager_secret.claude.secret_id
  role      = "roles/secretmanager.viewer"
  member    = local.environment[each.key]
}

# The sign-in service's account reads the sign-in App's secret, and lists the ring's keys and
# their versions' states to tell whether each App's key is imported (change app-key-readiness),
# and holds nothing else.
resource "google_secret_manager_secret_iam_member" "web" {
  project   = google_secret_manager_secret.signin.project
  secret_id = google_secret_manager_secret.signin.secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.web.email}"
}

resource "google_kms_key_ring_iam_member" "web_list_keys" {
  key_ring_id = google_kms_key_ring.tackler.id
  role        = google_project_iam_custom_role.key_lister.name
  member      = "serviceAccount:${google_service_account.web.email}"
}

# Stage 2's read-write identity, iac-github-rw, deploys the sign-in service: Apply pushes its image
# to the repository, and it acts as tackler-web and manages Cloud Run services in the seed project.
resource "google_artifact_registry_repository_iam_member" "iac_github_push" {
  project    = google_artifact_registry_repository.tackler.project
  location   = google_artifact_registry_repository.tackler.location
  repository = google_artifact_registry_repository.tackler.repository_id
  role       = "roles/artifactregistry.writer"
  member     = "serviceAccount:${google_service_account.iac["iac-github-rw"].email}"
}

# iac-org-rw, which applies stage 0, may update the seed project and the logs project: it owns
# neither. On the logs project it gets that project's own tacklerProjectUpdater
# (organization.tf).
resource "google_project_iam_member" "iac_org_seed_updater" {
  project = var.seed_project
  role    = google_project_iam_custom_role.project_updater.name
  member  = "serviceAccount:${google_service_account.iac["iac-org-rw"].email}"
}

resource "google_project_iam_member" "iac_org_logs_updater" {
  project = google_project.logs.project_id
  role    = google_project_iam_custom_role.logs_updater.name
  member  = "serviceAccount:${google_service_account.iac["iac-org-rw"].email}"
}

# iac-org-rw reads the logs project's roles: refreshing logs_updater needs iam.roles.get there,
# which its organization roles don't hold (Apply 50689285079 got 403; tackler#238).
resource "google_project_iam_member" "iac_org_logs_role_viewer" {
  project = google_project.logs.project_id
  role    = "roles/iam.roleViewer"
  member  = "serviceAccount:${google_service_account.iac["iac-org-rw"].email}"
}

# On the seed project without a condition (change cloud-run-roles-unconditioned): a condition on
# the service's name didn't match it on the first real Apply. The seed project holds no other
# Cloud Run object; stage code and Apply refuse any other Cloud Run type.
resource "google_project_iam_member" "iac_github_run_deployer" {
  project = var.seed_project
  role    = google_project_iam_custom_role.run_deployer.name
  member  = "serviceAccount:${google_service_account.iac["iac-github-rw"].email}"
}

resource "google_project_iam_member" "iac_github_run_lister" {
  project = var.seed_project
  role    = google_project_iam_custom_role.run_lister.name
  member  = "serviceAccount:${google_service_account.iac["iac-github-rw"].email}"
}

resource "google_service_account_iam_member" "iac_github_act_as_web" {
  service_account_id = google_service_account.web.name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${google_service_account.iac["iac-github-rw"].email}"
}

# Each stage's state key, to that stage's service accounts only: decrypt the state, encrypt the
# saved plan.
resource "google_kms_crypto_key_iam_member" "state" {
  for_each      = local.iac_accounts
  crypto_key_id = google_kms_crypto_key.state[each.value.stage].id
  role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
  member        = "serviceAccount:${google_service_account.iac[each.key].email}"
}

# FAST's state places (FAST v61.0.0, iac-0's buckets): stage 0's is the bucket iac-org-state,
# the project factory's and the GitHub stage's a managed folder each in iac-stage-state. Each
# stage's read-write IaC account holds objectUser on its place, its read-only one objectViewer: a state needs objects
# only, so not FAST's storage.admin, which would also manage the place's settings and access
# (docs/fast.md). On iac-outputs stage 0's accounts have the same (iac-org-rw writes what stage 0
# hands on, organization.tf), and the project factory, the stage that reads it, reads it.
locals {
  iac_role = {
    rw = "roles/storage.objectUser"
    ro = "roles/storage.objectViewer"
  }
  iac_places = {
    "iac-org-state" = { "iac-org-ro" = "ro", "iac-org-rw" = "rw" }
    "iac-outputs"   = { "iac-org-ro" = "ro", "iac-org-rw" = "rw", "iac-pf-ro" = "ro", "iac-pf-rw" = "ro" }
  }
}

resource "google_storage_bucket_iam_member" "iac" {
  for_each = merge([
    for bucket, ids in local.iac_places : { for id, access in ids : "${bucket} ${id}" => { bucket = bucket, id = id, access = access } }
  ]...)
  bucket = google_storage_bucket.fast[each.value.bucket].name
  role   = local.iac_role[each.value.access]
  member = "serviceAccount:${google_service_account.iac[each.value.id].email}"
}

resource "google_storage_managed_folder_iam_member" "iac" {
  for_each = {
    "iac-pf-ro"     = "2-project-factory"
    "iac-pf-rw"     = "2-project-factory"
    "iac-github-ro" = "2-github"
    "iac-github-rw" = "2-github"
    "iac-weave-ro"  = "3-weave"
    "iac-weave-rw"  = "3-weave"
  }
  bucket         = google_storage_managed_folder.stage[each.value].bucket
  managed_folder = google_storage_managed_folder.stage[each.value].name
  role           = local.iac_role[local.iac_accounts[each.key].mode]
  member         = "serviceAccount:${google_service_account.iac[each.key].email}"
}

# What each stage's read-write account may do beyond its state (config/gcp/org-setup/, stages:).
# checks.tf refuses an entry for a read-only or unknown identity before anything is planned.
locals {
  # scope -> { "<identity> <role>" = { identity, role } }
  configured = {
    for scope in ["seed_project", "organization", "units_folder", "billing_account"] : scope => merge([
      for identity, roles in try(local.org.stages[scope], {}) : { for r in roles : "${identity} ${r}" => { identity = identity, role = r } }
    ]...)
  }
}

resource "google_project_iam_member" "stage" {
  for_each   = local.configured.seed_project
  project    = var.seed_project
  role       = each.value.role
  member     = "serviceAccount:${google_service_account.iac[each.value.identity].email}"
  depends_on = [terraform_data.config]
}

resource "google_organization_iam_member" "stage" {
  for_each   = local.configured.organization
  org_id     = var.org_id
  role       = each.value.role
  member     = "serviceAccount:${google_service_account.iac[each.value.identity].email}"
  depends_on = [terraform_data.config]
}

resource "google_folder_iam_member" "stage" {
  for_each   = local.configured.units_folder
  folder     = google_folder.units.name
  role       = each.value.role
  member     = "serviceAccount:${google_service_account.iac[each.value.identity].email}"
  depends_on = [terraform_data.config]
}

resource "google_billing_account_iam_member" "stage" {
  for_each           = local.configured.billing_account
  billing_account_id = var.billing_account
  role               = each.value.role
  member             = "serviceAccount:${google_service_account.iac[each.value.identity].email}"
  depends_on         = [terraform_data.config]
}
