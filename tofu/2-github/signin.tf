# The sign-in service (openspec/specs/signin-service): Cloud Run in the seed project, from the
# image Apply pushes to stage 0's repository, run as stage 0's account tackler-web. Stage 0's
# objects are named from their fixed names and the inputs; nothing is handed on for them.
locals {
  signin_manifest = jsondecode(file("${path.module}/../../config/github/apps/signin.json"))
  # Every other App's manifest, in the order of their file names, which the service's /setup
  # page offers to GitHub too, by its role (the file's name, <role>.json).
  app_by_role = {
    for f in sort(fileset("${path.module}/../../config/github/apps", "*.json")) :
    trimsuffix(f, ".json") => jsondecode(file("${path.module}/../../config/github/apps/${f}")) if f != "signin.json"
  }
  app_manifests     = [for role in sort(keys(local.app_by_role)) : local.app_by_role[role]]
  signin_url        = "https://tackler-${var.seed_project_number}.${var.location}.run.app"
  signin_callback   = "${local.signin_url}/callback"
  signin_repository = "${var.location}-docker.pkg.dev/${var.seed_project}/tackler"
  signin_account    = "tackler-web@${var.seed_project}.iam.gserviceaccount.com"
  # What the sign-in program reads (internal/signin): the approver from the repository's
  # config/gcp/org-setup/cicd.yaml, as stage 0 reads it; the service's own address, Cloud Run's
  # deterministic URL, so the App's callback is known before anything is deployed; the secret's
  # resource name, never its value; the sign-in App's manifest and the other Apps' (no secret
  # in them), which the service's /setup page offers to GitHub.
  # Whether each App's key is imported (change app-key-readiness): the key ring, each App's key
  # label (stage 0 labels an App's key tackler-role=app-<role>) and the page of the workflow that
  # imports a key. Stage 2 has no input with the repository's name; this code lives in tackler.
  signin_settings = {
    APPROVER_GITHUB_ID = yamldecode(file("${path.module}/../../config/gcp/org-setup/cicd.yaml")).approver_github_id
    GITHUB_ORG         = var.owner
    SERVICE_URL        = local.signin_url
    SIGNIN_SECRET      = "projects/${var.seed_project}/secrets/github-app-signin"
    SIGNIN_MANIFEST    = jsonencode(local.signin_manifest)
    APP_MANIFESTS      = jsonencode(local.app_manifests)
    KEYRING            = var.kms_key_ring
    APP_KEYS           = jsonencode({ for role, m in local.app_by_role : m.name => "app-${role}" })
    APP_IMPORT_URL     = "https://github.com/${var.owner}/tackler/actions/workflows/app-import.yaml"
  }
}

resource "google_cloud_run_v2_service" "tackler" {
  project  = var.seed_project
  location = var.location
  name     = "tackler"

  labels = {
    "managed-by"    = "tackler"
    "tackler-stage" = "2-github"
  }

  # Switched off: nobody uses the page. Google lets in no call from the internet, and asks every
  # other caller for a login with a right that nobody is granted. To switch it on again:
  # invoker_iam_disabled = true and INGRESS_TRAFFIC_ALL (the page checks who signs in itself).
  invoker_iam_disabled = false
  ingress              = "INGRESS_TRAFFIC_INTERNAL_ONLY"

  # One instance at most: sessions live in one instance's memory. The service's limit caps all
  # revisions together (while a new one rolls out); the template's caps each revision.
  scaling {
    max_instance_count = 1
  }

  # The App's callback is this service's own address (the manifest is created on GitHub from
  # it; a drift would break every sign-in).
  lifecycle {
    precondition {
      condition     = try(local.signin_manifest.callback_urls, null) == [local.signin_callback]
      error_message = "config/github/apps/signin.json names the callback ${jsonencode(try(local.signin_manifest.callback_urls, null))}, but the sign-in service's own is ${local.signin_callback}: they must be the same."
    }
  }

  template {
    service_account = local.signin_account
    scaling {
      max_instance_count = 1
    }
    containers {
      image = "${local.signin_repository}/signin@${var.signin_image}"
      # CPU kept between requests while the instance runs, so the service's own minute sweep
      # (which revokes idle sessions' tokens) runs; still none when no instance runs.
      # CPU kept between requests: the provider never sends cpu_idle false (an empty value),
      # so the limits make it send the resources, and with resources set Cloud Run idles the CPU
      # only when cpu_idle is true (change signin-cpu-kept-with-limits). Cloud Run's defaults, in
      # the form it reports them.
      resources {
        cpu_idle = false
        limits = {
          cpu    = "1000m"
          memory = "512Mi"
        }
      }
      dynamic "env" {
        for_each = local.signin_settings
        content {
          name  = env.key
          value = env.value
        }
      }
    }
  }
}
