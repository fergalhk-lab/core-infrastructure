resource "hcloud_firewall" "cloudflare_ingress" {
  name = "cloudflare-ingress"

  # firewall-sync owns the rules. See compute/deployments/management/firewall-sync/values.yaml.
  lifecycle {
    ignore_changes = [rule]
  }
}
