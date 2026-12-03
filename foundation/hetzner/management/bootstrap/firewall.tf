resource "hcloud_firewall" "cloudflare_ingress" {
  name = "cloudflare-ingress"

  # firewall-sync owns the rules. See deployments/management/charts/firewall-sync.yaml.
  lifecycle {
    ignore_changes = [rule]
  }
}

# Users connect directly to Teleport on this port.
# firewall-sync removes other rules from cloudflare-ingress, so this firewall holds the rule.
# Attach this firewall and cloudflare-ingress to the server in the same change.
resource "hcloud_firewall" "teleport_ingress" {
  name = "teleport-ingress"

  rule {
    direction  = "in"
    protocol   = "tcp"
    port       = "3080"
    source_ips = ["0.0.0.0/0", "::/0"]
  }
}
