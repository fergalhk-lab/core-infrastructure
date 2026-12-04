locals {
  build_time = formatdate("YYYYMMDDhhmmss", timestamp())
  image_name = format("capi-node-%s-%s", local.kubernetes_version, local.build_time)
}

source "hcloud" "base" {
  image        = "ubuntu-24.04"
  location     = "nbg1"
  server_type  = "cx23"
  ssh_username = "root"
  server_labels = {
    type       = "packer-build"
    build_time = local.build_time
  }
  snapshot_name        = local.image_name
  skip_create_snapshot = !var.save_snapshot
  snapshot_labels = {
    # CAPH finds the snapshot with this label.
    caph-image-name    = local.image_name
    instance           = "capi-node"
    base               = "ubuntu-24.04"
    kubernetes-version = local.kubernetes_version
    version            = local.build_time
  }
}
