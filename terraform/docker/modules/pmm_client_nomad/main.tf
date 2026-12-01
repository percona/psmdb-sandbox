terraform {
  required_providers {
    docker = {
      source  = "kreuzwerker/docker"
      version = ">= 3.6.2"
    }
  }
}

locals {
  image_dir = "${path.module}/image"
}

# percona/pmm-client with iproute and python3 added, so that pmm-agent can start
# its Nomad client and run PMM Extensions tasks in the container.
resource "docker_image" "pmm_client" {
  platform = var.docker_platform
  name     = var.image_name
  triggers = {
    build_args = jsonencode([var.pmm_client_image, var.builder_image])
    sources    = sha1(join("", [for f in fileset(local.image_dir, "*") : filesha1("${local.image_dir}/${f}")]))
  }
  build {
    platform = var.docker_platform
    context  = local.image_dir
    build_args = {
      PMM_CLIENT_IMAGE = var.pmm_client_image
      BUILDER_IMAGE    = var.builder_image
    }
  }
}
