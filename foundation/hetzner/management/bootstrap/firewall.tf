resource "hcloud_firewall" "cloudflare_ingress" {
  name = "cloudflare-ingress"

  # firewall-sync owns the rules. See deployments/management/charts/firewall-sync.yaml.
  lifecycle {
    ignore_changes = [rule]
  }
}
