data "docker_registry_image" "pmm_client" {
  name = var.pmm_client_image
}

locals {
  pmm_client_repository = replace(data.docker_registry_image.pmm_client.name, "/(@sha256:[a-f0-9]+|:[^/]+)$/", "")
}

resource "docker_image" "pmm_client" {
  platform      = var.docker_platform
  name          = "${local.pmm_client_repository}@${data.docker_registry_image.pmm_client.sha256_digest}"
  pull_triggers = [data.docker_registry_image.pmm_client.sha256_digest]
  keep_locally  = true
}

# PMM Extensions run their tasks through the Nomad client in pmm-agent, which
# needs a few packages the stock PMM client image does not have.
module "pmm_client_nomad" {
  source           = "../pmm_client_nomad"
  count            = var.enable_pmm && var.enable_pmm_extensions ? 1 : 0
  docker_platform  = var.docker_platform
  image_name       = "${var.cluster_name}-pmm-client-nomad"
  pmm_client_image = docker_image.pmm_client.name
}

locals {
  pmm_client_image_id = length(module.pmm_client_nomad) > 0 ? module.pmm_client_nomad[0].image_id : docker_image.pmm_client.image_id
}
