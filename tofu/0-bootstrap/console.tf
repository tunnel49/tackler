# The console (openspec/specs/console-sign-in; docs/design.md, The console): Tackler's own web
# page on Cloud Run, where the approver signs in with GitHub. Its image repository, its identity
# and the secret holding the sign-in App's client secret, without a value: the value comes from
# Setup · Import an App key and never enters stage code or state. The service runs the image by
# digest, once the stage command gives one (variables.tf, console_image). Its grants are in
# access.tf.

locals {
  # Cloud Run's deterministic address of the service: the sign-in App's callback is registered
  # for it (config/github/apps/signin.json).
  console_url = "https://console-${var.seed_project_number}.${var.location}.run.app"
  # The console's identity, built from what the resource is given (known at plan, unlike .email
  # and .name), so its grants plan with stand-in providers too.
  console_email = "${google_service_account.console.account_id}@${google_service_account.console.project}.iam.gserviceaccount.com"
}

resource "google_artifact_registry_repository" "console" {
  project       = var.seed_project
  location      = var.location
  repository_id = "tackler"
  description   = local.description
  format        = "DOCKER"
  mode          = "STANDARD_REPOSITORY"
  depends_on    = [google_project_service.seed]
}

resource "google_service_account" "console" {
  project      = var.seed_project
  account_id   = "tackler-console"
  display_name = "Tackler console"
  description  = local.description
  depends_on   = [google_project_service.seed]
}

resource "google_secret_manager_secret" "console" {
  project   = var.seed_project
  secret_id = "console-github-client-secret"
  replication {
    user_managed {
      replicas {
        location = var.location
      }
    }
  }
  depends_on = [google_project_service.seed]
}

resource "google_cloud_run_v2_service" "console" {
  count               = var.console_image == "" ? 0 : 1
  project             = var.seed_project
  location            = var.location
  name                = "console"
  description         = local.description
  ingress             = "INGRESS_TRAFFIC_ALL"
  deletion_protection = false # it holds no data

  template {
    service_account                  = local.console_email
    timeout                          = "30s"
    max_instance_request_concurrency = 20
    scaling {
      min_instance_count = 0
      max_instance_count = 1 # sessions live in the one instance's memory
    }
    containers {
      image = "${var.location}-docker.pkg.dev/${var.seed_project}/${google_artifact_registry_repository.console.repository_id}/console@${var.console_image}"
      resources {
        limits   = { cpu = "1", memory = "256Mi" }
        cpu_idle = true
      }
      env {
        name  = "CONSOLE_URL"
        value = local.console_url
      }
      env {
        name  = "APPROVER_GITHUB_ID"
        value = local.org.approver_github_id
      }
      env {
        name  = "GITHUB_ORG"
        value = split("/", var.repo)[0]
      }
      env {
        name  = "TACKLER_REPOSITORY"
        value = var.repo
      }
      env {
        name  = "CLIENT_SECRET"
        value = "projects/${google_secret_manager_secret.console.project}/secrets/${google_secret_manager_secret.console.secret_id}"
      }
    }
  }

  depends_on = [
    google_project_service.seed,
    google_service_account_iam_member.console_deployer,
    google_secret_manager_secret_iam_member.console_reader,
  ]
}
