# Who may use what (docs/design.md, Access). Additive bindings (*_iam_member). Every grant
# resource here is one of design.md Decision 6's addresses: the stage tests read them by address.
# A grant names its members and objects by reference to the resources of stage 0 they are
# (tests/references.tftest.hcl); objects outside stage 0 and the pool's principals come from
# inputs.

# Every IaC account, the tackler-* ones and FAST's iac-* ones, by key: grants that go to both
# refer to them here.
locals {
  identities = merge(local.service_accounts, local.iac_accounts)
  accounts   = merge(google_service_account.tackler, google_service_account.iac)
}

# GitHub environments → service accounts: any plan run may act as every -ro; only the
# approver's own run of apply.yaml as every -rw.
resource "google_service_account_iam_member" "impersonate" {
  for_each           = local.identities
  service_account_id = local.accounts[each.key].name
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

# Stage 2's read-write identity deploys the sign-in service: Apply pushes its image to the
# repository, and it acts as tackler-web and manages Cloud Run services in the seed project.
resource "google_artifact_registry_repository_iam_member" "push" {
  project    = google_artifact_registry_repository.tackler.project
  location   = google_artifact_registry_repository.tackler.location
  repository = google_artifact_registry_repository.tackler.repository_id
  role       = "roles/artifactregistry.writer"
  member     = "serviceAccount:${google_service_account.tackler["workloads-rw"].email}"
}

# On the seed project without a condition (change cloud-run-roles-unconditioned): a condition on
# the service's name didn't match it on the first real Apply. The seed project holds no other
# Cloud Run object; stage code and Apply refuse any other Cloud Run type.
# tackler-bootstrap-rw may update the seed project (google_project.seed), which it doesn't own.
resource "google_project_iam_member" "project_updater" {
  project = var.seed_project
  role    = google_project_iam_custom_role.project_updater.name
  member  = "serviceAccount:${google_service_account.tackler["bootstrap-rw"].email}"
}

# iac-org-rw, which applies stage 0 once it moves to FAST's place (tackler#175), may update the
# seed project and the logs project. tackler-bootstrap-rw owns the logs project as its creator;
# iac-org-rw gets the logs project's own tacklerProjectUpdater (organization.tf).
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
# which tackler-bootstrap-rw has as the project's owner and iac-org-rw's organization roles don't
# hold (Apply 50689285079 got 403; tackler#238).
resource "google_project_iam_member" "iac_org_logs_role_viewer" {
  project = google_project.logs.project_id
  role    = "roles/iam.roleViewer"
  member  = "serviceAccount:${google_service_account.iac["iac-org-rw"].email}"
}

resource "google_project_iam_member" "run_deployer" {
  project = var.seed_project
  role    = google_project_iam_custom_role.run_deployer.name
  member  = "serviceAccount:${google_service_account.tackler["workloads-rw"].email}"
}

resource "google_project_iam_member" "run_lister" {
  project = var.seed_project
  role    = google_project_iam_custom_role.run_lister.name
  member  = "serviceAccount:${google_service_account.tackler["workloads-rw"].email}"
}

resource "google_service_account_iam_member" "act_as_web" {
  service_account_id = google_service_account.web.name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${google_service_account.tackler["workloads-rw"].email}"
}

# Each stage's state key, to that stage's service accounts only, FAST's iac-* ones included:
# decrypt the state, encrypt the saved plan.
resource "google_kms_crypto_key_iam_member" "state" {
  for_each      = local.identities
  crypto_key_id = google_kms_crypto_key.state[each.value.stage].id
  role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
  member        = "serviceAccount:${local.accounts[each.key].email}"
}

# State bucket: each stage's objects under its own prefix; -ro reads them, -rw reads, writes and
# deletes them (object user covers the lock object). Only -rw gets the bucket-level clause, which
# allows listing object names (the gcs backend may list at init; IAM conditions can't narrow a
# list by prefix): listing is checked against the bucket, so -ro can't list. The clause gives no
# access to the bucket's settings. resman-rw also writes the one object stage 1 hands on,
# outputs/1-resman.json, and nothing else under outputs/.
locals {
  bucket_object = "projects/_/buckets/${var.state_bucket}/objects/"
  bucket_access = {
    for k, sa in local.service_accounts : k => {
      role     = sa.mode == "ro" ? "roles/storage.objectViewer" : "roles/storage.objectUser"
      prefixes = ["${sa.prefix}/"]
      objects  = sa.stage == "resman" && sa.mode == "rw" ? ["outputs/1-resman.json"] : []
    }
  }
}

resource "google_storage_bucket_iam_member" "state" {
  for_each = local.bucket_access
  bucket   = google_storage_bucket.state.name
  role     = each.value.role
  member   = "serviceAccount:${google_service_account.tackler[each.key].email}"
  condition {
    title = "${local.service_accounts[each.key].prefix} only"
    expression = join(" || ", concat(
      # Listing the bucket's object names: OpenTofu's gcs backend lists them at init, so
      # read-only identities need it as well as read-write ones (no bucket setting comes with it).
      ["resource.type == \"storage.googleapis.com/Bucket\""],
      [for p in each.value.prefixes : "resource.name.startsWith(\"${local.bucket_object}${p}\")"],
      [for o in each.value.objects : "resource.name == \"${local.bucket_object}${o}\""],
    ))
  }
}

# outputs/ carries the values stage 1 hands on (resman-rw writes outputs/1-resman.json, above);
# stage 2-project-factory reads them, in Plan too. No other identity does. FAST's iac-pf-* read
# them as well, so the stage still finds them once its state has moved to their place
# (tackler#219); they move to iac-outputs when stage 1 folds into stage 0 (tackler#175).
resource "google_storage_bucket_iam_member" "outputs" {
  for_each = merge(
    { for k, sa in local.service_accounts : k => sa if sa.stage == "project-factory" },
    { for k, sa in local.iac_accounts : k => sa if sa.stage == "project-factory" },
  )
  bucket = google_storage_bucket.state.name
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${local.accounts[each.key].email}"
  condition {
    title      = "outputs only"
    expression = "resource.name.startsWith(\"${local.bucket_object}outputs/\")"
  }
}

# The object stage 0 hands on (organization.tf): stage 0's read-write identities, tackler's and
# FAST's iac-org-rw (which applies stage 0 from tackler#175 on), write it, and nothing else under
# outputs/; both of stage 1's identities read it.
resource "google_storage_bucket_iam_member" "handed_on" {
  for_each = {
    bootstrap-rw = "roles/storage.objectUser"
    iac-org-rw   = "roles/storage.objectUser"
    resman-ro    = "roles/storage.objectViewer"
    resman-rw    = "roles/storage.objectViewer"
  }
  bucket = google_storage_bucket.state.name
  role   = each.value
  member = "serviceAccount:${local.accounts[each.key].email}"
  condition {
    title      = "outputs/0-bootstrap.json only"
    expression = "resource.name == \"${local.bucket_object}${google_storage_bucket_object.handed_on.name}\""
  }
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
  }
  bucket         = google_storage_managed_folder.stage[each.value].bucket
  managed_folder = google_storage_managed_folder.stage[each.value].name
  role           = local.iac_role[local.iac_accounts[each.key].mode]
  member         = "serviceAccount:${google_service_account.iac[each.key].email}"
}

# What each stage's read-write service account may do beyond its state (config/gcp/org-setup/,
# stages:). checks.tf refuses an entry for a read-only or unknown identity before anything is
# planned. Each role goes as well to FAST's read-write IaC account that stands for the stage
# (tackler#172): the configuration keeps one list per stage, under the tackler-* keys, until
# the contract step (tackler#176). iac-org-rw stands for stage 0 and stage 1 (FAST's
# 0-org-setup).
locals {
  iac_read_write = {
    bootstrap-rw         = "iac-org-rw"
    resman-rw            = "iac-org-rw"
    "project-factory-rw" = "iac-pf-rw"
    workloads-rw         = "iac-github-rw"
  }
  # scope -> { "<identity> <role>" = { identity, role } }
  configured = {
    for scope in ["seed_project", "organization", "units_folder", "billing_account"] : scope => merge(flatten([
      for identity, roles in try(local.org.stages[scope], {}) : [
        for id in compact([identity, lookup(local.iac_read_write, identity, "")]) : { for r in roles : "${id} ${r}" => { identity = id, role = r } }
      ]
    ])...)
  }
}

resource "google_project_iam_member" "stage" {
  for_each   = local.configured.seed_project
  project    = var.seed_project
  role       = each.value.role
  member     = "serviceAccount:${local.accounts[each.value.identity].email}"
  depends_on = [terraform_data.config]
}

resource "google_organization_iam_member" "stage" {
  for_each   = local.configured.organization
  org_id     = var.org_id
  role       = each.value.role
  member     = "serviceAccount:${local.accounts[each.value.identity].email}"
  depends_on = [terraform_data.config]
}

resource "google_folder_iam_member" "stage" {
  for_each   = local.configured.units_folder
  folder     = google_folder.units.name
  role       = each.value.role
  member     = "serviceAccount:${local.accounts[each.value.identity].email}"
  depends_on = [terraform_data.config]
}

resource "google_billing_account_iam_member" "stage" {
  for_each           = local.configured.billing_account
  billing_account_id = var.billing_account
  role               = each.value.role
  member             = "serviceAccount:${local.accounts[each.value.identity].email}"
  depends_on         = [terraform_data.config]
}
