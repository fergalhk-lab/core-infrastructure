locals {
  kubernetes_version              = "1.35.3"
  containerd_version              = "1.7.26"
  runc_version                    = "1.2.5"
  ecr_credential_provider_version = "v1.35.1"
  go_version                      = "1.24.2"
}

build {
  sources = ["source.hcloud.base"]
  provisioner "ansible" {
    playbook_file = "ansible/playbook.yml"
    extra_arguments = [
      "--extra-vars",
      join(" ", [
        "kubernetes_version=${local.kubernetes_version}",
        "containerd_version=${local.containerd_version}",
        "runc_version=${local.runc_version}",
        "ecr_credential_provider_version=${local.ecr_credential_provider_version}",
        "go_version=${local.go_version}",
      ])
    ]
  }
}
