# A helper module for namespace-without-project.tftest.hcl, not stage code: applied between two runs of the
# stage, it takes the project's ID out of the stage copy's config/weave/temporal.yaml (the working directory is the stage copy).
terraform {
  # The scenario file's stand-in providers need their sources named here too.
  required_providers {
    temporalcloud = {
      source = "temporalio/temporalcloud"
    }
    grafana = {
      source = "grafana/grafana"
    }
  }
}

resource "terraform_data" "project" {
  provisioner "local-exec" {
    command = "sed -i '/^project_id:/d' ../../config/weave/temporal.yaml"
  }
}
