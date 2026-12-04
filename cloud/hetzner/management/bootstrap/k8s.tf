locals {
  management_k8s = {
    name          = "management-k8s"
    image_version = "20260504182957"
    size          = "cx33" // 4vCPU / 8 GiB memory
    location      = "nbg1" // Nuremberg
    apiserver_endpoint = {
      zone      = "fergal.website"
      subdomain = "k8s.management"
    }
    anonymous_issuer_endpoint = {
      zone      = "fergal.website"
      subdomain = "issuer-k8s-management" // this needs to be a single level to get a cloudflare cert
    }
  }

  bootstrap_k3s_args = join(" ", [
    "${local.management_k8s.apiserver_endpoint.subdomain}.${local.management_k8s.apiserver_endpoint.zone}",
    "${local.management_k8s.anonymous_issuer_endpoint.subdomain}.${local.management_k8s.anonymous_issuer_endpoint.zone}",
    aws_iam_role.ecr_pull.arn,
  ])
}

resource "hcloud_server" "management_k8s" {
  name        = local.management_k8s.name
  image       = data.hcloud_image.management_k8s_snapshot.id
  server_type = local.management_k8s.size
  location    = local.management_k8s.location
  ssh_keys    = [for ssh_key in hcloud_ssh_key.management : ssh_key.id]
  user_data   = <<EOD
#cloud-config
runcmd:
  - /root/bootstrap-k3s.sh ${local.bootstrap_k3s_args}
EOD

  // Attach both in the same change. See docs/agents/components/firewall-sync.md.
  firewall_ids = [
    hcloud_firewall.cloudflare_ingress.id,
    hcloud_firewall.teleport_ingress.id,
  ]

  // Set ip and alias_ips to the values in the state. Without them, the provider shows a diff on each plan.
  network {
    network_id = hcloud_network.management.id
    ip         = "10.0.0.2"
    alias_ips  = []
  }

  depends_on = [hcloud_network_subnet.management]

  lifecycle {
    ignore_changes = [
      image,
    ]
  }
}

module "management_k8s_apiserver_dns" {
  source = "../../../../common/terraform-modules/cloudflare_record"

  zone_name = local.management_k8s.apiserver_endpoint.zone
  subdomain = local.management_k8s.apiserver_endpoint.subdomain
  content   = hcloud_server.management_k8s.ipv4_address
  proxied   = false // proxying breaks mTLS
}

// Teleport needs raw TLS. The Cloudflare proxy breaks kubectl through Teleport.
module "management_k8s_teleport_dns" {
  source = "../../../../common/terraform-modules/cloudflare_record"

  zone_name = "fergal.website"
  subdomain = "teleport"
  content   = hcloud_server.management_k8s.ipv4_address
  proxied   = false
}
