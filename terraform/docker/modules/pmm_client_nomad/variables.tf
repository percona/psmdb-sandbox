variable "docker_platform" {
  type        = string
  default     = null
  description = "Optional platform for image pulls and builds; null uses Docker's native platform."
}

variable "image_name" {
  description = "Name of the local image to build"
  type        = string
}

variable "pmm_client_image" {
  description = "PMM client image to build on, preferably pinned by digest"
  type        = string
}

variable "builder_image" {
  description = "RHEL 9 compatible image with dnf, used to install the extra packages. Must match the PMM client image's major release"
  type        = string
  default     = "redhat/ubi9:latest"
}
