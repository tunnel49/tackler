# A helper module for namespace-taken-out.tftest.hcl, not stage code: applied between two runs of the
# stage, it empties the stage copy's config/weave/temporal.yaml (the working directory is the stage copy).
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

resource "terraform_data" "namespaces" {
  provisioner "local-exec" {
    command = "echo 'namespaces: {}' > ../../config/weave/temporal.yaml"
  }
}
